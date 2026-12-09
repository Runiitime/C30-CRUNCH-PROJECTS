package main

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
	flag.Parse()

	var stopWords []string
	if *ignoreStopWords {
		if err := json.Unmarshal(fileEnStopWords, &stopWords); err != nil {
			log.Fatal(err)
		}
	}

	words := count.Wordfreq(*top, *minCount, stopWords, nil)
	count.PrintWordsFreqTable(words)
}
