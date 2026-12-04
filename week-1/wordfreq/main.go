package main

import (
	"flag"

	"github.com/Runiitime/C30-CRUNCH-PROJECTS/wordfreq/internal/count"
)

func main() {
	top := flag.Int("top", 20, "top count")
	flag.Parse()

	words := count.Wordfreq(*top, nil)
	count.PrintWordsFreqTable(words)
}
