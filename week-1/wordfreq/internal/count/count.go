package count

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"slices"
	"strings"
)

type Word struct {
	word  string
	count int
}

func Wordfreq(count int, reader io.Reader) []Word {
	if reader != nil {
		return countWords(reader, count)
	}

	if name := findFile(); name != "" {
		return readFromFile(name, count)
	}

	return countWords(os.Stdin, count)
}

func readFromFile(name string, count int) []Word {
	var file *os.File

	log.Println("read from file:", name)
	file, err := os.Open(name)

	if err != nil {
		log.Fatal(fs.ErrNotExist)
	}

	defer closeFile(file)

	words := countWords(file, count)
	return words
}

func findFile() string {
	var fileName string

	for _, arg := range os.Args {
		if strings.Contains(arg, ".txt") {
			fileName = arg
		}
	}

	return fileName
}

func closeFile(f *os.File) {
	if err := f.Close(); err != nil {
		log.Fatal(fs.ErrClosed)
	}
}

func countWords(file io.Reader, count int) []Word {
	wMap := make(map[string]int)

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.Trim(strings.ToLower(line), ".,!?;:\"'()[]{}")
		if trimmed != "" {
			wMap[trimmed]++
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	items := make([]Word, 0, len(wMap))
	for v, k := range wMap {
		items = append(items, Word{word: v, count: k})
	}

	slices.SortFunc(items, func(a, b Word) int {
		if a.count > b.count {
			return -1
		}

		if a.count == b.count {
			return 0
		}

		return 1
	})

	topNWords := getTopNWords(items, count)

	return topNWords
}

func getTopNWords(data []Word, count int) []Word {
	if count < 0 {
		log.Fatal("top must not be negative")
	}

	if count > len(data) || count == 0 {
		count = len(data)
	}

	return data[:count]
}

func PrintWordsFreqTable(items []Word) {
	l := len(items)
	if l == 0 {
		log.Fatal("table is empty")
	}

	log.Printf("start to print top %d frequency words\n", l)
	printData("| rank | word | count |")
	printData("| ---: | :--- | ----: |")

	for i := 0; i < l; i++ {
		item := items[i]
		text := fmt.Sprintf("| %d | %v | %d |", i+1, item.word, item.count)
		printData(text)
	}

	log.Println("end to print top frequency words")
}

func printData(data string) {
	if _, err := fmt.Println(data); err != nil {
		log.Fatal(err)
	}
}
