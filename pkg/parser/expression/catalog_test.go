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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The catalog has every function that an expression can call, one time, and
// no other name. A new function needs a line in functions.catalog.
func TestCatalog_HasEveryFunction(t *testing.T) {
	var names []string
	seen := map[string]bool{}
	for _, doc := range Catalog() {
		assert.False(t, seen[doc.Name], "%s is in functions.catalog two times", doc.Name)
		seen[doc.Name] = true
		names = append(names, doc.Name)
		assert.True(t, strings.HasPrefix(doc.Signature, doc.Name+"(") && strings.HasSuffix(doc.Signature, ")"),
			"signature of %s", doc.Name)
		assert.NotEmpty(t, doc.Summary, doc.Name)
		assert.False(t, strings.HasSuffix(doc.Summary, "."), "the summary of %s ends with a full stop", doc.Name)
		assert.Contains(t, doc.Example, doc.Name+"(", "the example of %s calls it", doc.Name)
		assert.NotEmpty(t, doc.Group, doc.Name)
	}
	assert.ElementsMatch(t, Functions(), names,
		"functions.catalog and the functions of an expression differ: add or remove a line in functions.catalog")
}

func TestParseCatalog(t *testing.T) {
	docs, err := parseCatalog("# note\n\n== Text\n" +
		"upper(text) :: Capital letters :: upper('a') => A :: uppercase\n" +
		"lines(text) :: The lines :: json(lines('a')) => [\\n  \"a\"\\n]\n" +
		"uuid() :: A new id :: uuid()\n" +
		"secret(name) :: A secret :: secret('X') => !\n")
	require.NoError(t, err)
	assert.Equal(t, []FunctionDoc{
		{Name: "upper", Signature: "upper(text)", Group: "Text", Summary: "Capital letters",
			Example: "upper('a')", Result: "A", Words: "uppercase"},
		{Name: "lines", Signature: "lines(text)", Group: "Text", Summary: "The lines",
			Example: "json(lines('a'))", Result: "[\n  \"a\"\n]"},
		{Name: "uuid", Signature: "uuid()", Group: "Text", Summary: "A new id", Example: "uuid()"},
		{Name: "secret", Signature: "secret(name)", Group: "Text", Summary: "A secret",
			Example: "secret('X')", NeedsRun: true},
	}, docs)

	for _, text := range []string{
		"upper(text) :: no group :: upper('a')",
		"== Text\nupper(text) :: no example",
		"== Text\nupper :: no brackets :: upper('a')",
		"== Text\nupper(text) :: a :: b :: c :: d",
	} {
		_, err = parseCatalog(text)
		require.ErrorContains(t, err, "functions.catalog:", text)
	}
}
