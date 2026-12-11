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

func Wordfreq(count int, minCount int, stopWords []string, reader io.Reader) []Word {
	if reader != nil {
		return countWords(reader, count, minCount, stopWords)
	}

	if name := findFile(); name != "" {
		return readFromFile(name, count, minCount, stopWords)
	}

	return countWords(os.Stdin, count, minCount, stopWords)
}

func readFromFile(name string, count int, minCount int, stopWords []string) []Word {
	var file *os.File

	log.Println("read from file:", name)
	file, err := os.Open(name)

	if err != nil {
		log.Fatal(fs.ErrNotExist)
	}

	defer closeFile(file)

	words := countWords(file, count, minCount, stopWords)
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

func countWords(file io.Reader, count int, minCount int, stopWords []string) []Word {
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
		if !slices.Contains(stopWords, v) {
			items = append(items, Word{word: v, count: k})
		}
	}

	if minCount != 0 {
		items = filerByMinCount(&items, minCount)
	}

	sortWords(&items)

	if len(items) > 2 && items[0].count == items[len(items)-1].count {
		sortAlphabetically(&items)
	}

	topNWords := getTopNWords(items, count)

	return topNWords
}

// Сортировка по частоте повторения
func sortWords(words *[]Word) {
	slices.SortFunc(*words, func(a, b Word) int {
		if a.count > b.count {
			return -1
		}

		if a.count == b.count {
			return 0
		}

		return 1
	})
}

func sortAlphabetically(words *[]Word) {
	slices.SortFunc(*words, func(a, b Word) int {
		if a.word < b.word {
			return -1
		}

		if a.word == b.word {
			return 0
		}

		return 1
	})
}

// Фильтрация по флагу min-count
func filerByMinCount(words *[]Word, minCount int) []Word {
	return slices.DeleteFunc(*words, func(a Word) bool { return a.count < minCount })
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
