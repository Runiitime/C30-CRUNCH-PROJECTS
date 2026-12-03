package count

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Word struct {
	word  string
	count int
}

func ReadFile() io.Reader {
	input := io.Reader(os.Stdin)
	fmt.Println(os.Args)
	if len(os.Args) >= 2 {
		arg := os.Args[1]
		if strings.Contains(arg, ".txt") {
			file, err := os.Open(arg)

			if err != nil {
				println(os.Stderr, fs.ErrNotExist)
				os.Exit(1)
			}

			defer closeFile(file)
			input = file
		}
	}
	return input
}

func closeFile(f *os.File) {
	if err := f.Close(); err != nil {
		println(os.Stderr, fs.ErrClosed)
		os.Exit(1)
	}
}

func Wordfreq(file io.Reader) []Word {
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

	return items
}

func PrintWordsFreqTable(items []Word, count string) {
	val, err := strconv.Atoi(count)

	if err != nil && len(count) > 0 {
		fmt.Println(val, err)
		println(os.Stderr, "top must be a number")
		os.Exit(1)
	}

	if val < 0 {
		println(os.Stderr, "top must not be negative")
		os.Exit(1)
	}

	if len(items) == 0 {
		fmt.Println("table is empty")
		return
	}

	if val > len(items) {
		val = len(items)
	}

	printData("| rank | word | count |")
	printData("|-----:|:-----|------:|")

	for i := 0; i < val; i++ {
		item := items[i]
		text := fmt.Sprintf("|    %d |%v |  %d |\n", i+1, item.word, item.count)
		printData(text)
	}
}

func printData(data string) {
	if _, err := fmt.Fprintln(os.Stdout, data); err != nil {
		println(os.Stderr, err)
		os.Exit(1)
	}
}
