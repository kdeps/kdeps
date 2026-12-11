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

package llm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A model with no local server to point at is an error: kdeps run reports it
// and the first chat request tries again.
func TestWarmModel_NoServer(t *testing.T) {
	t.Setenv("KDEPS_LLM_BASE_URL", "http://127.0.0.1:9/v1")
	require.EqualError(t, WarmModel(t.Context(), "x.llamafile"), "the local model server did not start")
}
