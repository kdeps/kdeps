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

package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
	"github.com/kdeps/kdeps/v3/pkg/registry/sign"
)

// RequireSignedEnv set to 1 or true refuses formulas without a trusted
// signature, as require_signed: true in ~/.kdeps/config.yaml does.
const RequireSignedEnv = "KDEPS_REQUIRE_SIGNED"

// signatureConfig reads registry_keys and require_signed (test-replaceable).
//
//nolint:gochecknoglobals // test hook
var signatureConfig = config.LoadStruct

// signatureOut receives signature notes and warnings (test-replaceable).
//
//nolint:gochecknoglobals // test hook
var signatureOut io.Writer = os.Stderr

// checkFormulaSignature checks f's SSH signature against the keys
// registry_keys trusts for its registry, before kdeps installs it:
//   - a signature that does not match, or a key the registry does not trust,
//     stops the install;
//   - an unsigned formula stops it under require_signed, and is a warning
//     when the registry has trusted keys;
//   - with no keys and no requirement there is nothing to check against.
func checkFormulaSignature(f formulas.Formula) error {
	keys, require, err := signaturePolicy(f.Registry)
	if err != nil {
		return err
	}
	sig, signed, err := f.Signature()
	if err != nil {
		return fmt.Errorf("read the signature of %s: %w", f.Name, err)
	}
	if !signed {
		switch {
		case require:
			return fmt.Errorf("%s (%s) is not signed, and signatures are required (%s)",
				f.Name, f.Registry, requireSource())
		case len(keys) > 0:
			fmt.Fprintf(signatureOut, "warning: %s is not signed, though registry_keys lists keys for %s\n",
				f.Name, f.Registry)
		}
		return nil
	}
	msg, err := os.ReadFile(f.File)
	if err != nil {
		return err
	}
	pub, err := sign.Verify(msg, sig, keys)
	switch {
	case err == nil:
		fmt.Fprintf(signatureOut, "✓ %s is signed by a trusted key (%s)\n", f.Name, sign.Fingerprint(pub))
		return nil
	case errors.Is(err, sign.ErrUntrusted) && len(keys) == 0 && !require:
		fmt.Fprintf(signatureOut, "note: %s is signed by %s; add that key under registry_keys: %s to check it\n",
			f.Name, sign.Fingerprint(pub), f.Registry)
		return nil
	case errors.Is(err, sign.ErrUntrusted):
		return fmt.Errorf("%s is signed by %s, which registry_keys does not trust for %s",
			f.Name, sign.Fingerprint(pub), f.Registry)
	default:
		return fmt.Errorf("%s (%s) has a bad signature: %w", f.Name, f.Registry, err)
	}
}

// formulaSignatureStatus describes f's signature for kdeps info.
func formulaSignatureStatus(f formulas.Formula) string {
	sig, signed, err := f.Signature()
	switch {
	case err != nil:
		return "unreadable: " + err.Error()
	case !signed:
		return "none"
	}
	keys, _, err := signaturePolicy(f.Registry)
	if err != nil {
		return err.Error()
	}
	msg, err := os.ReadFile(f.File)
	if err != nil {
		return "unreadable: " + err.Error()
	}
	pub, err := sign.Verify(msg, sig, keys)
	switch {
	case err == nil:
		return "trusted, " + sign.Fingerprint(pub)
	case errors.Is(err, sign.ErrUntrusted) && len(keys) == 0:
		return sign.Fingerprint(pub) + " (no registry_keys for " + f.Registry + " to check it against)"
	case errors.Is(err, sign.ErrUntrusted):
		return sign.Fingerprint(pub) + ", NOT trusted for " + f.Registry + "; kdeps install refuses it"
	default:
		return "BAD (" + err.Error() + "); kdeps install refuses it"
	}
}

// signaturePolicy is the keys trusted for registry and whether a trusted
// signature is required.
func signaturePolicy(registry string) ([]ssh.PublicKey, bool, error) {
	require := truthy(os.Getenv(RequireSignedEnv))
	var lines []string
	if cfg, err := signatureConfig(); err == nil && cfg != nil {
		lines = cfg.RegistryKeys[registry]
		require = require || cfg.RequireSigned
	}
	keys, err := sign.ParseKeys(lines)
	if err != nil {
		return nil, false, fmt.Errorf("registry_keys: %s: %w", registry, err)
	}
	return keys, require, nil
}

func requireSource() string {
	if truthy(os.Getenv(RequireSignedEnv)) {
		return RequireSignedEnv
	}
	return "require_signed in ~/.kdeps/config.yaml"
}

func truthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
