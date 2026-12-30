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

package formulas

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestFormulaPricing(t *testing.T) {
	var f Formula
	require.NoError(t, yaml.Unmarshal([]byte(`
name: finance-pack
version: 1.0.0
seller: acme
pricing:
  monthly: 15
  currency: USD
groups:
  - name: ledger
    items: [tools/ledger_post]
    monthly: 5
`), &f))
	assert.True(t, f.Paid())
	assert.Equal(t, "$15 a month", f.Price())
	assert.Equal(t, "acme", f.Seller)
	require.Len(t, f.Groups, 1)
	assert.Equal(t, "$5 a month", f.Groups[0].Price())
	assert.Equal(t, []string{"tools/ledger_post"}, f.Groups[0].Items)
}

func TestFormulaPrice_OneTimeAndFree(t *testing.T) {
	once := Formula{Pricing: &Pricing{OneTime: 49.5}}
	assert.True(t, once.Paid())
	assert.Equal(t, "$49.5", once.Price())

	assert.False(t, Formula{}.Paid())
	assert.Empty(t, Formula{}.Price())
	assert.False(t, Formula{Pricing: &Pricing{Currency: "USD"}}.Paid())
}
