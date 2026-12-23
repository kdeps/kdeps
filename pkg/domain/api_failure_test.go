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

package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestNewAPIFailure(t *testing.T) {
	type m = map[string]interface{}
	for name, tc := range map[string]struct {
		data    interface{}
		status  int
		code    domain.AppErrorCode
		message string
	}{
		"code and message": {m{"error": m{"code": "BUSY", "message": "later"}}, 409, "BUSY", "later"},
		"error text":       {m{"error": "gone"}, 410, domain.ErrCodeResourceFailed, "gone"},
		"message text":     {m{"message": "no"}, 0, domain.ErrCodeResourceFailed, "no"},
		"plain text":       {"broken", 0, domain.ErrCodeResourceFailed, "broken"},
		"nothing":          {nil, 0, domain.ErrCodeResourceFailed, domain.APIFailureMessage},
	} {
		t.Run(name, func(t *testing.T) {
			got := domain.NewAPIFailure(tc.data, tc.status)
			assert.Equal(t, tc.code, got.Code)
			assert.Equal(t, tc.message, got.Message)
			if tc.status != 0 {
				assert.Equal(t, tc.status, got.StatusCode)
			}
		})
	}
}
