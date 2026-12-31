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

package transcript

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The size of one subtitle, as most guides for subtitles give it.
const (
	DefaultWidth = 42
	DefaultLines = 2
	longestCue   = 7.0 // seconds
	longPause    = 1.5 // seconds
	maxSentence  = 400 // characters, for a speaker who never stops
	enough       = 160 // characters, to end at the end of a part
)

// Sentences joins words with their times into sentences.
func Sentences(words []Segment) []Segment {
	var out []Segment
	for _, sentence := range splitSentences(words) {
		whole := joined(sentence)
		whole.words = sentence
		out = append(out, whole)
	}
	return out
}

// Whole gives the parts that a service made as sentences: a Whisper model
// ends a part in the middle of a sentence. The time between two words of a
// part comes from their length.
func Whole(segments []Segment) []Segment {
	var words []Segment
	for _, one := range segments {
		words = append(words, wordsOf(one)...)
		words[len(words)-1].last = true
	}
	return append([]Segment{}, Sentences(words)...)
}

func splitSentences(words []Segment) [][]Segment {
	var out [][]Segment
	var now []Segment
	size := 0
	for i, word := range words {
		if strings.TrimSpace(word.Text) == "" {
			continue
		}
		now = append(now, word)
		size += utf8.RuneCountInString(word.Text)
		if i+1 == len(words) || size >= maxSentence || word.last && size >= enough || endsSentence(word, words[i+1]) {
			out, now, size = append(out, now), nil, 0
		}
	}
	if len(now) > 0 {
		out = append(out, now)
	}
	return out
}

// endsSentence reports whether a sentence ends between two words.
func endsSentence(word, next Segment) bool {
	if word.Speaker != next.Speaker || next.Start-word.End >= longPause {
		return true
	}
	text := strings.TrimRight(word.Text, " \"'”’»)")
	last, _ := utf8.DecodeLastRuneInString(text)
	if strings.ContainsRune("。！？", last) {
		return true
	}
	if !strings.ContainsRune(".?!…", last) || !strings.HasPrefix(next.Text, " ") {
		return false
	}
	first, _ := utf8.DecodeRuneInString(strings.TrimLeft(next.Text, " \"'“‘«("))
	return !unicode.IsLower(first)
}

func joined(words []Segment) Segment {
	var text strings.Builder
	for _, word := range words {
		text.WriteString(word.Text)
	}
	return Segment{
		Start: rounded(words[0].Start), End: rounded(words[len(words)-1].End), Speaker: words[0].Speaker,
		Text: strings.TrimSpace(spaces.ReplaceAllString(text.String(), " ")),
	}
}

// Cues cuts segments into parts that fit on a screen: the lines of the style
// and 7 seconds. It cuts after a sentence, else after a comma, else between
// two words. Without the times of the words, each part gets its share of the time.
func Cues(segments []Segment, style Style) []Segment {
	return cues(segments, style.or(), 0)
}

// cues is Cues with room for a name before the text.
func cues(segments []Segment, style Style, name int) []Segment {
	fits := func(one Segment) bool {
		text := strings.Repeat("x", name) + one.Text
		return one.End-one.Start <= longestCue && len(fill(piecesOf(text), style.Width, style.Width)) <= style.Lines
	}
	out := []Segment{}
	for _, one := range segments {
		if fits(one) {
			out = append(out, one)
			continue
		}
		for _, sentence := range splitSentences(wordsOf(one)) {
			for _, part := range halves(sentence, fits) {
				out = append(out, joined(part))
			}
		}
	}
	return out
}

// piecesOf cuts a text between its words, with the space before each.
func piecesOf(text string) []string {
	var pieces []string
	for _, word := range strings.Fields(text) {
		word = spaceBefore(word) + word
		if width(word) <= DefaultWidth {
			pieces = append(pieces, word)
			continue
		}
		for _, sign := range word { // a language without spaces, or a long address
			pieces = append(pieces, string(sign))
		}
	}
	return pieces
}

// spaceBefore is the space before a word: none before a comma, and none in
// Chinese and Japanese.
func spaceBefore(word string) string {
	first, _ := utf8.DecodeRuneInString(word)
	if strings.ContainsRune(",.;:!?%)]}…。，、！？", first) ||
		unicode.In(first, unicode.Han, unicode.Hiragana, unicode.Katakana) {
		return ""
	}
	return " "
}

// wordsOf gives the words of a segment with their times, or with an equal
// share of the time for each character.
func wordsOf(one Segment) []Segment {
	if len(one.words) > 0 {
		return one.words
	}
	pieces := piecesOf(one.Text)
	all := 0
	for _, piece := range pieces {
		all += width(piece)
	}
	out := make([]Segment, len(pieces))
	at, long := one.Start, one.End-one.Start
	for i, piece := range pieces {
		end := at + long*float64(width(piece))/float64(all)
		out[i] = Segment{Start: at, End: end, Speaker: one.Speaker, Text: piece}
		at = end
	}
	return out
}

// halves cuts words in two near the middle until each part fits.
func halves(words []Segment, fits func(Segment) bool) [][]Segment {
	whole := joined(words)
	if len(words) == 1 || fits(whole) {
		return [][]Segment{words}
	}
	const middle, pauseBonus = 0.5, 0.25 // shares of the text: a comma may be this far from the middle
	all, before := 0, 0
	for _, word := range words {
		all += width(word.Text)
	}
	best, cut := math.Inf(1), 1
	for i, word := range words[:len(words)-1] {
		before += width(word.Text)
		away := math.Abs(float64(before)/float64(all) - middle)
		if strings.ContainsAny(word.Text[len(word.Text)-1:], ",;:") || strings.HasSuffix(word.Text, "、") {
			away -= pauseBonus
		}
		if away < best {
			best, cut = away, i+1
		}
	}
	return append(halves(words[:cut], fits), halves(words[cut:], fits)...)
}

// width counts the places that a text takes on a line. A Chinese, Japanese or
// Korean sign takes two.
func width(text string) int {
	const wide = 2
	n := 0
	for _, sign := range text {
		if unicode.In(sign, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			n += wide
			continue
		}
		n++
	}
	return n
}

// wrap puts a text on lines of at most most places, about as long as each other.
func wrap(text string, most int) string {
	lines := (width(text) + most - 1) / most
	if lines <= 1 {
		return text
	}
	words := piecesOf(text)
	for goal := width(text)/lines + 1; ; goal++ {
		if out := fill(words, goal, most); len(out) <= lines || goal >= most {
			return strings.Join(out, "\n")
		}
	}
}

// fill starts a new line when a line has reached goal, and never passes most.
func fill(words []string, goal, most int) []string {
	var out []string
	line := ""
	for _, word := range words {
		if line != "" && (width(line) >= goal || width(strings.TrimSpace(line+word)) > most) {
			out, line = append(out, strings.TrimSpace(line)), ""
		}
		line += word
	}
	return append(out, strings.TrimSpace(line))
}

// Wrap breaks a text into the lines of a subtitle.
func Wrap(text string) string { return wrap(text, Style{}.or().Width) }
