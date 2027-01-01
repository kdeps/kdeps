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

package runs

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	bolt "go.etcd.io/bbolt"
)

func TestOpen_PlacesThatCannotHoldTheStore(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(file, []byte("this is no database, only some text"), 0o600))
	for _, path := range []string{filepath.Join(file, "x.db"), dir, file} {
		_, err := Open(path, time.Hour)
		require.ErrorContains(t, err, "runs: ", path)
	}
}

func TestOpen_DropsWhatIsNoRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runs.db")
	store, err := Open(path, time.Hour)
	require.NoError(t, err)
	require.NoError(t, store.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucket).Put([]byte("broken"), []byte("{"))
	}))
	require.NoError(t, store.Close())
	store, err = Open(path, time.Hour)
	require.NoError(t, err)
	defer store.Close()
	require.NoError(t, store.db.View(func(tx *bolt.Tx) error {
		require.Nil(t, tx.Bucket(bucket).Get([]byte("broken")))
		return nil
	}))
}
