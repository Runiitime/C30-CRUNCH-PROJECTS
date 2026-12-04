package count

import (
	"strings"
	"testing"
)

func TestWordCount(t *testing.T) {
	cases := []struct {
		name string
		str  string
		want int
		topN int
	}{
		{name: "empty input", str: "", want: 0, topN: 0},
		{name: "single repeated word", str: "hello hello hello", want: 1, topN: 0},
		{name: "n larger than vocabulary", str: "Discover the most", want: 3, topN: 10},
		{name: "punctuation stripping", str: "hello, world!", want: 2, topN: 0},
		{name: "pure punctuation token skipped", str: "hello ..... world", want: 2, topN: 0},
		{name: "n equal 0", str: "on a mismatch and keeps running", want: 6, topN: 0},
	}

	for _, tt := range cases {
		r := strings.NewReader(tt.str)
		got := Wordfreq(tt.topN, r)

		if len(got) != tt.want {
			t.Errorf("%s: Wordfreq(%v) got %d, want %d", tt.name, tt.str, len(got), tt.want)
		}
	}
}
