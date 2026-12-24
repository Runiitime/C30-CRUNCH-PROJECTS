package stopWords

import (
	"encoding/json"
	"os"
	"strings"
)

func LoadStopWords(ignoreStopWords bool, stopWordsFileName string, file []byte) ([]string, error) {
	var stopWords []string

	if !ignoreStopWords {
		return stopWords, nil
	}

	if strings.Contains(stopWordsFileName, ".json") {
		return loadStopWordsFromFile(stopWordsFileName)
	}

	if err := json.Unmarshal(file, &stopWords); err != nil {
		return nil, err
	}

	return stopWords, nil
}

func loadStopWordsFromFile(fileName string) ([]string, error) {
	data, err := os.ReadFile(fileName)

	if err != nil {
		return nil, err
	}

	var stopWords []string
	if err := json.Unmarshal(data, &stopWords); err != nil {
		return nil, err
	}

	return stopWords, nil
}
