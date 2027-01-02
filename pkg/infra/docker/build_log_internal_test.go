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

package docker

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildLog_StepsOnly(t *testing.T) {
	var out, tail strings.Builder
	l := &buildLog{out: &out}
	l.printTail(&tail)
	assert.Empty(t, tail.String())
	l.add("Step 1/2 : FROM alpine\n")
	l.add("Step 2/2 : RUN " + strings.Repeat("é", 200) + "\n")
	for i := range 40 {
		l.add(fmt.Sprintf("line %d\n\n", i))
	}
	assert.Equal(t, "  Step 1/2 : FROM alpine\n  Step 2/2 : RUN "+strings.Repeat("é", 85)+"...\n", out.String())
	l.printTail(&tail)
	assert.Len(t, strings.Split(strings.TrimSpace(tail.String()), "\n"), buildLogTail)
	assert.Contains(t, tail.String(), "line 39")
	assert.NotContains(t, tail.String(), "line 9\n")
}

func TestBuildLog_Verbose(t *testing.T) {
	var out strings.Builder
	l := &buildLog{out: &out, all: true}
	l.add("any line\n")
	assert.Equal(t, "any line\n", out.String())
}
