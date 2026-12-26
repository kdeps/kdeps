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

// Package filelock locks a file between processes. The system drops the lock when
// its holder ends, so a killed process never leaves one.
package filelock

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// ErrBusy says that another process kept the lock for too long.
var ErrBusy = errors.New("another process holds the lock")

// Take waits for the lock of the file at path, which it makes when needed, at
// most limit. It looks again after each poll. The returned func gives it back.
func Take(path string, limit, poll time.Duration) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(limit)
	for {
		locked, lockErr := try(f)
		if locked {
			return func() {
				unlock(f)
				_ = f.Close()
			}, nil
		}
		if lockErr == nil && time.Now().After(deadline) {
			lockErr = ErrBusy
		}
		if lockErr != nil {
			_ = f.Close()
			return nil, fmt.Errorf("cannot lock %s: %w", path, lockErr)
		}
		time.Sleep(poll)
	}
}
