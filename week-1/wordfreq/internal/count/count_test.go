package count

import (
	_ "embed"
	"slices"
	"strings"
	"testing"
)

func TestWordCount(t *testing.T) {
	cases := []struct {
		name      string
		str       string
		want      int
		topN      int
		minCount  int
		stopWords []string
	}{
		{name: "empty input", str: "", want: 0, topN: 0, minCount: 0, stopWords: []string{}},
		{name: "single repeated word", str: "hello hello hello", want: 1, topN: 0, minCount: 0, stopWords: []string{}},
		{name: "n larger than vocabulary", str: "Discover the most", want: 3, topN: 10, minCount: 0, stopWords: []string{}},
		{name: "punctuation stripping", str: "hello, world!", want: 2, topN: 0, minCount: 0, stopWords: []string{}},
		{name: "pure punctuation token skipped", str: "hello ..... world", want: 2, topN: 0, minCount: 0, stopWords: []string{}},
		{name: "n equal 0", str: "on a mismatch and keeps running", want: 6, topN: 0, minCount: 0, stopWords: []string{}},
		{name: "exclude stop words", str: "on a mismatch and keeps running", want: 3, topN: 0, minCount: 0, stopWords: []string{"a", "on", "and"}},
		{name: "exclude less than min-count flag", str: "on a mismatch and keeps running, hello hello hello", want: 1, topN: 0, minCount: 3, stopWords: []string{}},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.str)
			got := Wordfreq(tt.topN, tt.minCount, tt.stopWords, r)

			if len(got) != tt.want {
				t.Errorf("%s: Wordfreq(%v) got %d, want %d", tt.name, tt.str, len(got), tt.want)
			}
		})
	}
}

func TestWordCount_SortAlphabetically(t *testing.T) {
	cases := []struct {
		name string
		str  string
		want []Word
	}{
		{name: "sort alphabetically", str: "on a mismatch and keeps running", want: []Word{
			{count: 1, word: "a"},
			{count: 1, word: "and"},
			{count: 1, word: "keeps"},
			{count: 1, word: "mismatch"},
			{count: 1, word: "on"},
			{count: 1, word: "running"},
		}},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.str)
			got := Wordfreq(0, 0, nil, r)

			if !slices.Equal(got, tt.want) {
				t.Errorf("%s: Wordfreq(%v) got %v, want %v", tt.name, tt.str, got, tt.want)
			}
		})
	}
}
