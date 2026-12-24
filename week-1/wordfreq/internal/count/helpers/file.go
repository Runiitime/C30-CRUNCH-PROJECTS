package helpers

import (
	"io/fs"
	"log"
	"os"
)

func OpenFile(name string) (*os.File, error) {
	var file *os.File

	log.Println("open file:", name)
	file, err := os.Open(name)

	if err != nil {
		return nil, err
	}
	return file, nil
}

func CloseFile(f *os.File) {
	if err := f.Close(); err != nil {
		log.Fatal(fs.ErrClosed)
	}
}

func CreateFile(name, format string) (*os.File, error) {
	fileName := name + "." + format
	file, err := os.Create(fileName)
	if err != nil {
		return nil, err
	}

	log.Println("created file:", fileName)
	return file, nil
}
