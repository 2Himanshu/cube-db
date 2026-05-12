package store

import (
	"bufio"
	"os"
	"sync"
)

type AOF struct {
	file   *os.File
	writer *bufio.Writer
	mu     sync.Mutex
}

func NewAOF(path string) (*AOF, error) {

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)

	if err != nil {
		return nil, err
	}

	return &AOF{
		file:   f,
		writer: bufio.NewWriter(f),
	}, nil

}

func (a *AOF) Write(command string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	_, err := a.writer.WriteString(command + "\n")

	if err != nil {
		return err
	}

	if err := a.writer.Flush(); err != nil {
		return err
	}

	return a.file.Sync()

}

func Readlines(path string) ([]string, error) {

	f, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, nil

}

func (a *AOF) Close() error {

	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.writer.Flush(); err != nil {
		return err
	}

	return a.file.Close()

}
