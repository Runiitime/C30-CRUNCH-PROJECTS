package main

// wordfreq - CLI-утилита для подсчёта частоты слов в тексте.
// Copyright (C) 2026 Runiitime
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

import (
	_ "embed"
	"encoding/json"
	"flag"
	"log"

	"github.com/Runiitime/C30-CRUNCH-PROJECTS/wordfreq/internal/count"
)

//go:embed stop_words.json
var fileEnStopWords []byte

func main() {
	top := flag.Int("top", 20, "top count")
	minCount := flag.Int("min-count", 0, "min count")
	ignoreStopWords := flag.Bool("ignore-stopwords", false, "ignore en stop words")
	format := flag.String("format", "table", "output format")
	flag.Parse()

	var stopWords []string
	if *ignoreStopWords {
		if err := json.Unmarshal(fileEnStopWords, &stopWords); err != nil {
			log.Fatal(err)
		}
	}

	words := count.Wordfreq(*top, *minCount, stopWords, nil)
	count.WordsFreqOutputFormat(words, *format)
}
