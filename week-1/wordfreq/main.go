package main

import (
	"flag"

	"github.com/Runiitime/C30-CRUNCH-PROJECTS/wordfreq/internal/count"
)

func main() {
	top := flag.String("top", "", "top count")

	flag.Parse()

	file := count.ReadFile()
	items := count.Wordfreq(file)
	count.PrintWordsFreqTable(items, *top)
}
