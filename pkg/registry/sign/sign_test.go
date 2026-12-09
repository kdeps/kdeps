// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package sign_test

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"

	"github.com/kdeps/kdeps/v3/pkg/registry/sign"
)

func signers(t *testing.T) map[string]ssh.Signer {
	t.Helper()
	_, edKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	out := map[string]ssh.Signer{}
	for name, k := range map[string]any{"ed25519": edKey, "ecdsa": ecKey, "rsa": rsaKey} {
		s, sErr := ssh.NewSignerFromKey(k)
		require.NoError(t, sErr)
		out[name] = s
	}
	return out
}

func TestSignVerify(t *testing.T) {
	msg := []byte("name: x\nversion: 1.0.0\n")
	all := signers(t)
	for name, s := range all {
		t.Run(name, func(t *testing.T) {
			sig, err := sign.Sign(msg, s)
			require.NoError(t, err)
			pub, err := sign.Verify(msg, sig, []ssh.PublicKey{s.PublicKey()})
			require.NoError(t, err)
			assert.Equal(t, sign.Fingerprint(s.PublicKey()), sign.Fingerprint(pub))

			_, err = sign.Verify(append(msg, '!'), sig, []ssh.PublicKey{s.PublicKey()})
			require.ErrorContains(t, err, "does not match")

			other := all["ed25519"]
			if name == "ed25519" {
				other = all["rsa"]
			}
			_, err = sign.Verify(msg, sig, []ssh.PublicKey{other.PublicKey()})
			require.ErrorIs(t, err, sign.ErrUntrusted)
			_, err = sign.Verify(msg, sig, nil)
			require.ErrorIs(t, err, sign.ErrUntrusted)
		})
	}
}

func TestVerify_Malformed(t *testing.T) {
	_, err := sign.Verify(nil, []byte("junk"), nil)
	require.ErrorContains(t, err, "not an SSH signature")
	bad := pem.EncodeToMemory(&pem.Block{Type: "SSH SIGNATURE", Bytes: []byte("short")})
	_, err = sign.Verify(nil, bad, nil)
	require.ErrorContains(t, err, "read signature")
	wrongMagic := pem.EncodeToMemory(&pem.Block{Type: "SSH SIGNATURE", Bytes: ssh.Marshal(struct {
		Magic     [6]byte
		Version   uint32
		PublicKey []byte
		NS, R, H  string
		Sig       []byte
	}{Version: 1})})
	_, err = sign.Verify(nil, wrongMagic, nil)
	require.ErrorContains(t, err, "SSHSIG version 1")
}

func TestParseKeys(t *testing.T) {
	s := signers(t)["ed25519"]
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(s.PublicKey()))) + " alice"
	keys, err := sign.ParseKeys([]string{"", "# comment", line})
	require.NoError(t, err)
	require.Len(t, keys, 1)
	_, err = sign.ParseKeys([]string{"ssh-ed25519 not-base64-at-all-and-quite-long-indeed"})
	require.ErrorContains(t, err, "trusted key")
}

// kdeps reads what ssh-keygen -Y sign writes, and ssh-keygen reads what
// kdeps writes.
func TestInteropWithSSHKeygen(t *testing.T) {
	keygen, err := exec.LookPath("ssh-keygen")
	if err != nil {
		t.Skip("ssh-keygen not installed")
	}
	dir := t.TempDir()
	key := filepath.Join(dir, "id")
	require.NoError(t, exec.Command(keygen, "-q", "-t", "ed25519", "-N", "", "-C", "alice", "-f", key).Run())
	pubLine, err := os.ReadFile(key + ".pub")
	require.NoError(t, err)
	keys, err := sign.ParseKeys([]string{string(pubLine)})
	require.NoError(t, err)

	formula := filepath.Join(dir, "x.yaml")
	msg := []byte("name: x\nversion: 1.0.0\n")
	require.NoError(t, os.WriteFile(formula, msg, 0o600))
	out, err := exec.Command(keygen, "-Y", "sign", "-n", sign.Namespace, "-f", key, formula).CombinedOutput()
	require.NoError(t, err, string(out))
	sig, err := os.ReadFile(formula + ".sig")
	require.NoError(t, err)
	_, err = sign.Verify(msg, sig, keys)
	require.NoError(t, err)

	// The other way: ssh-keygen -Y verify accepts a kdeps signature.
	raw, err := os.ReadFile(key)
	require.NoError(t, err)
	signer, err := ssh.ParsePrivateKey(raw)
	require.NoError(t, err)
	ours, err := sign.Sign(msg, signer)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(formula+".sig", ours, 0o600))
	allowed := filepath.Join(dir, "allowed")
	require.NoError(t, os.WriteFile(allowed, []byte("alice "+string(pubLine)), 0o600))
	cmd := exec.Command(keygen, "-Y", "verify", "-f", allowed, "-I", "alice",
		"-n", sign.Namespace, "-s", formula+".sig")
	cmd.Stdin = strings.NewReader(string(msg))
	out, err = cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

type rawSig struct {
	Magic         [6]byte
	Version       uint32
	PublicKey     []byte
	Namespace     string
	Reserved      string
	HashAlgorithm string
	Signature     []byte
}

func armor(s rawSig) []byte {
	copy(s.Magic[:], "SSHSIG")
	return pem.EncodeToMemory(&pem.Block{Type: "SSH SIGNATURE", Bytes: ssh.Marshal(s)})
}

func TestVerify_BadFields(t *testing.T) {
	s := signers(t)["ed25519"]
	pub := s.PublicKey().Marshal()
	msg := []byte("m")
	good, err := sign.Sign(msg, s)
	require.NoError(t, err)
	block, _ := pem.Decode(good)
	var base rawSig
	require.NoError(t, ssh.Unmarshal(block.Bytes, &base))

	cases := map[string]struct {
		mutate func(*rawSig)
		want   string
	}{
		"version":   {func(r *rawSig) { r.Version = 2 }, "SSHSIG version 1"},
		"namespace": {func(r *rawSig) { r.Namespace = "git" }, `not "kdeps-formula"`},
		"key":       {func(r *rawSig) { r.PublicKey = []byte("junk") }, "read signing key"},
		"sig bytes": {func(r *rawSig) { r.Signature = []byte("junk") }, "read signature"},
		"hash":      {func(r *rawSig) { r.HashAlgorithm = "md5" }, "unsupported signature hash"},
		"sha256":    {func(r *rawSig) { r.HashAlgorithm = "sha256" }, "does not match"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := base
			r.PublicKey = pub
			c.mutate(&r)
			_, verifyErr := sign.Verify(msg, armor(r), nil)
			require.ErrorContains(t, verifyErr, c.want)
		})
	}
}

// failingSigner cannot sign.
type failingSigner struct{ ssh.Signer }

func (failingSigner) Sign(io.Reader, []byte) (*ssh.Signature, error) { return nil, assert.AnError }

func TestSign_Error(t *testing.T) {
	_, err := sign.Sign([]byte("m"), failingSigner{signers(t)["ed25519"]})
	require.ErrorIs(t, err, assert.AnError)
}

func TestFingerprint(t *testing.T) {
	assert.True(t, strings.HasPrefix(sign.Fingerprint(signers(t)["ed25519"].PublicKey()), "SHA256:"))
}

func TestParseKeys_LongBadLine(t *testing.T) {
	_, err := sign.ParseKeys([]string{"x"})
	require.ErrorContains(t, err, `"x"`)
}
