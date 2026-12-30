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

package locale

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFind_EveryFileIsWhole(t *testing.T) {
	files, err := fs.Glob(languages, "languages/*.json")
	require.NoError(t, err)
	assert.Greater(t, len(files), 70)
	for _, file := range files {
		code := strings.TrimSuffix(strings.TrimPrefix(file, "languages/"), ".json")
		t.Run(code, func(t *testing.T) {
			l, findErr := Find(code)
			require.NoError(t, findErr)
			for _, months := range [][]string{l.Months, l.MonthsAlone, l.MonthsShort} {
				assert.Len(t, months, 12)
				assert.NotContains(t, months, "")
			}
			for _, days := range [][]string{l.Days, l.DaysShort} {
				assert.Len(t, days, 7)
				assert.NotContains(t, days, "")
			}
			assert.Len(t, l.DayHalves, 2)
			assert.NotEmpty(t, l.Group)
			assert.NotEmpty(t, l.Decimal)
			assert.NotEqual(t, l.Group, l.Decimal)
			assert.Contains(t, l.Money, "#")
			assert.Contains(t, l.Money, "$")
			assert.Contains(t, l.Percent, "%")
			assert.Len(t, l.Compact, 12)
			assert.NotEmpty(t, l.Relative.Now)
			for _, unit := range []string{"year", "month", "week", "day", "hour", "minute", "second"} {
				assert.Contains(t, l.Relative.Past[unit]["other"], "{0}", unit)
				assert.Contains(t, l.Relative.Future[unit]["other"], "{0}", unit)
				for _, width := range []string{"long", "short", "narrow"} {
					assert.Contains(t, l.Durations[width][unit]["other"], "{0}", unit)
				}
			}
			assert.Contains(t, l.Durations["long"]["millisecond"]["other"], "{0}")
			for _, format := range []string{l.Long, l.Short} {
				assert.Contains(t, format, "YYYY")
				assert.Contains(t, format, "D")
				assert.Contains(t, format, "M")
			}
		})
	}
}

func TestFind_Codes(t *testing.T) {
	tests := map[string]string{
		"fr": "décembre", "FR": "décembre", "fr-BE": "décembre", "fr_FR": "décembre", "pt-br": "dezembro",
		"no": "desember", "zh-Hant-HK": "12月", "de-ch": "Dezember", "en-US": "December",
	}
	for code, december := range tests {
		l, err := Find(code)
		require.NoError(t, err, code)
		assert.Equal(t, december, l.Months[11], code)
	}
	for _, code := range []string{"", "xx", "french", "../fr", "Europe/Paris"} {
		_, err := Find(code)
		assert.ErrorContains(t, err, "unknown language", code)
	}
}

func TestIsCode(t *testing.T) {
	for _, code := range []string{"fr", "pt-BR", "zh_TW", "fil", "xx"} {
		assert.True(t, IsCode(code), code)
	}
	for _, zone := range []string{"UTC", "CET", "Asia/Tokyo", "Local", "", "zulu"} {
		assert.False(t, IsCode(zone), zone)
	}
}

func TestLocale_Number(t *testing.T) {
	tests := []struct{ code, in, want string }{
		{"en", "1234567.5", "1,234,567.5"},
		{"de", "-1234567.50", "-1.234.567,50"},
		{"de-CH", "1234567.5", "1'234'567.5"},
		{"fr", "1234567.5", "1\u202f234\u202f567,5"},
		{"hi", "1234567.5", "12,34,567.5"},
		{"hi", "123456789", "12,34,56,789"},
		{"es", "1234", "1234"},
		{"es", "12345", "12.345"},
		{"en", "999", "999"},
	}
	for _, tt := range tests {
		l, err := Find(tt.code)
		require.NoError(t, err)
		assert.Equal(t, tt.want, l.Number(tt.in), "%s %s", tt.code, tt.in)
	}
}

func TestPluralForms(t *testing.T) {
	for _, c := range []struct {
		code  string
		count float64
		want  string
	}{
		{"en", 1, "one"}, {"en", 0, "other"}, {"en", 2, "other"}, {"en", 1.5, "other"}, {"en", -1, "one"},
		{"fr", 0, "one"}, {"fr", 1.5, "one"}, {"fr", 2, "other"},
		{"pl", 1, "one"}, {"pl", 3, "few"}, {"pl", 5, "many"}, {"pl", 22, "few"}, {"pl", 1.5, "other"},
		{"ru", 21, "one"}, {"ru", 11, "many"}, {"ar", 0, "zero"}, {"ar", 2, "two"}, {"ar", 11, "many"},
		{"ja", 1, "other"},
	} {
		l, err := Find(c.code)
		require.NoError(t, err)
		assert.Equal(t, c.want, l.PluralForm(c.count), "%s %v", c.code, c.count)
	}
	pl, err := Find("pl")
	require.NoError(t, err)
	hours := pl.Durations["long"]["hour"]
	assert.Equal(t, "1 godzina", pl.Counted(hours, 1, "1"))
	assert.Equal(t, "3 godziny", pl.Counted(hours, 3, "3"))
	assert.Equal(t, "5 godzin", pl.Counted(hours, 5, "5"))
	assert.Equal(t, "7 x", pl.Counted(Forms{"other": "{0} x"}, 3, "7"), "a form that is not there is other")
}
