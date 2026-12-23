package count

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
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

var fileName string = "wordf"

type Word struct {
	word  string
	count int
}

type WordJson struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
	Rank  int    `json:"rank"`
}

func Wordfreq(count int, minCount int, stopWords []string, reader io.Reader) []Word {
	var wordsMap = make(map[string]int)

	if names := findFile(); len(names) > 0 {
		for _, name := range names {
			readFromFile(name, wordsMap)
		}

		return countWords(count, minCount, stopWords, wordsMap)
	}

	if reader != nil {
		collectAllWords(reader, wordsMap)
	}

	if reader == nil {
		collectAllWords(os.Stdin, wordsMap)
	}

	return countWords(count, minCount, stopWords, wordsMap)
}

func collectAllWords(file io.Reader, wordsMap map[string]int) {
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.Trim(strings.ToLower(line), ".,!?;:\"'()[]{}")
		if trimmed != "" {
			wordsMap[trimmed]++
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

func countWords(count int, minCount int, stopWords []string, wordsMap map[string]int) []Word {
	items := make([]Word, 0, len(wordsMap))
	for v, k := range wordsMap {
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

func readFromFile(name string, wordsMap map[string]int) {
	var file *os.File

	log.Println("read from file:", name)
	file, err := os.Open(name)

	if err != nil {
		log.Fatal(fs.ErrNotExist)
	}

	defer closeFile(file)

	collectAllWords(file, wordsMap)
}

func findFile() []string {
	var names []string

	for _, arg := range os.Args {
		if strings.Contains(arg, ".txt") {
			names = append(names, arg)
		}
	}

	return names
}

func closeFile(f *os.File) {
	if err := f.Close(); err != nil {
		log.Fatal(fs.ErrClosed)
	}
}

func WordsFreqOutputFormat(words []Word, format string) {
	if format == "table" {
		printWordsFreqTable(words)
		return
	}

	file, err := createFile(format)
	if err != nil {
		log.Fatal(err)
	}

	if format == "json" {
		generateJSON(words, file)
	}

	if format == "csv" {
		generateCSV(words, file)
	}

	defer closeFile(file)
}

// Print a GitHub-flavoured Markdown table
func printWordsFreqTable(items []Word) {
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

func generateJSON(items []Word, file *os.File) {
	data := make([]WordJson, len(items))
	for i, item := range items {
		data[i] = WordJson{Rank: i + 1, Word: item.word, Count: item.count}
	}

	b, err := json.Marshal(data)

	if err != nil {
		log.Fatal(err)
	}

	if _, err = file.Write(b); err != nil {
		log.Fatal(err)
	}
}

func generateCSV(items []Word, file *os.File) {
	w := csv.NewWriter(file)

	rows := make([][]string, len(items)+1)
	rows[0] = []string{"Rank", "Word", "Count"}

	for i, item := range items {
		rows[i+1] = []string{fmt.Sprint(i + 1), item.word, strconv.Itoa(item.count)}
	}

	if err := w.WriteAll(rows); err != nil {
		log.Fatal(err)
	}
}

func createFile(format string) (*os.File, error) {
	name := fileName + "." + format
	file, err := os.Create(name)
	if err != nil {
		return nil, err
	}

	log.Println("created file:", name)
	return file, nil
}

func printData(data string) {
	if _, err := fmt.Println(data); err != nil {
		log.Fatal(err)
	}
}
