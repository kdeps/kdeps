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

package expression

import (
	"errors"
	"strings"
)

// ValueError is an expression that compiled and then failed on a value: a
// request field that is missing, or text where it needs a number. The
// expression itself is right.
type ValueError struct{ Err error }

func (e *ValueError) Error() string { return e.Err.Error() }

// Unwrap returns the error of expr-lang.
func (e *ValueError) Unwrap() error { return e.Err }

// IsValueError reports whether err comes from a value that is missing or has
// the wrong type, not from the expression or from a function it calls.
func IsValueError(err error) bool {
	var v *ValueError
	return errors.As(err, &v)
}

// runError wraps err in a ValueError when its text says that an operator or a
// function got a value it can't use.
func runError(cause string, err error) error {
	for _, sign := range []string{
		"<nil>", "is nil", zeroValue, "invalid operation", "invalid argument for", "cannot fetch", "interface conversion",
	} {
		if strings.Contains(cause, sign) {
			return &ValueError{Err: err}
		}
	}
	return err
}
