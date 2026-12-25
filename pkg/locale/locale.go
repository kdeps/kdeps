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

// Package locale has the month and day names of many languages, and how each
// one writes a date and a number. The files in languages/ are made from the
// Unicode CLDR data (https://cldr.unicode.org, Unicode License V3), with the
// Gregorian calendar and the digits 0 to 9.
package locale

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed languages/*.json
var languages embed.FS

// Locale is how one language writes dates and numbers. Each list of days
// starts with Sunday.
type Locale struct {
	// Long and Short are date formats, such as D MMMM YYYY and DD/MM/YYYY.
	Long  string `json:"long"`
	Short string `json:"short"`
	// Months are the names next to a day of the month (25 grudnia).
	Months []string `json:"months"`
	// MonthsAlone are the names without a day (grudzień), where they differ.
	MonthsAlone []string `json:"monthsAlone"`
	MonthsShort []string `json:"monthsShort"`
	Days        []string `json:"days"`
	DaysShort   []string `json:"daysShort"`
	// DayHalves are the words for AM and PM.
	DayHalves []string `json:"dayHalves"`
	// Group is the sign between thousands, and Decimal the one before the fraction.
	Group   string `json:"group"`
	Decimal string `json:"decimal"`
	// Pairs puts a sign after each two digits above a thousand (12,34,567).
	Pairs bool `json:"pairs"`
	// GroupFrom is the fewest digits that get a sign: 5 writes 1234 and 12.345.
	GroupFrom int `json:"groupFrom"`
}

// aliases are the codes of languages that have their file under another one.
func aliases(code string) string {
	switch code {
	case "no", "nn":
		return "nb"
	case "iw":
		return "he"
	case "tl":
		return "fil"
	case "zh-hant", "zh-hk", "zh-mo":
		return "zh-TW"
	default:
		return code
	}
}

// IsCode reports whether text looks like the code of a language, such as fr or
// pt-BR. A time zone such as Asia/Tokyo or UTC does not.
func IsCode(text string) bool {
	const shortest, longest = 2, 3
	base, _, _ := strings.Cut(strings.ReplaceAll(text, "_", "-"), "-")
	return len(base) >= shortest && len(base) <= longest && strings.Trim(base, "abcdefghijklmnopqrstuvwxyz") == ""
}

// Find returns the locale for a language code. A region that has no file of
// its own takes the language: fr-BE is fr.
func Find(code string) (*Locale, error) {
	name := aliases(strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), "_", "-")))
	for name != "" && IsCode(name) {
		if data, err := languages.ReadFile("languages/" + fileName(name) + ".json"); err == nil {
			found := &Locale{}
			if err = json.Unmarshal(data, found); err != nil {
				return nil, fmt.Errorf("language %q: %w", code, err)
			}
			if len(found.MonthsAlone) == 0 {
				found.MonthsAlone = found.Months
			}
			return found, nil
		}
		cut := strings.LastIndexByte(name, '-')
		if cut < 0 {
			break
		}
		name = aliases(name[:cut])
	}
	return nil, fmt.Errorf("unknown language %q: write a code such as fr, de-CH or ja", code)
}

// fileName writes the region of a code in capitals, as the files do.
func fileName(code string) string {
	base, region, _ := strings.Cut(code, "-")
	if region == "" {
		return base
	}
	return base + "-" + strings.ToUpper(region)
}

// Number writes digits, a plain number such as -1234567.5, as the language does.
func (l *Locale) Number(digits string) string {
	whole, fraction, hasFraction := strings.Cut(digits, ".")
	sign := ""
	if rest, negative := strings.CutPrefix(whole, "-"); negative {
		sign, whole = "-", rest
	}
	if len(whole) >= l.GroupFrom {
		whole = l.grouped(whole)
	}
	if hasFraction {
		fraction = l.Decimal + fraction
	}
	return sign + whole + fraction
}

func (l *Locale) grouped(whole string) string {
	const thousand, pair = 3, 2
	size, out := thousand, ""
	for len(whole) > size {
		out = l.Group + whole[len(whole)-size:] + out
		whole = whole[:len(whole)-size]
		if l.Pairs {
			size = pair
		}
	}
	return whole + out
}
