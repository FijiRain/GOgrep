package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

type Match struct {
	path string
	line int
	text string
}

// a revoir pour compréhension
func (m Match) String() string {
	return fmt.Sprintf("%s:%d:%s", m.path, m.line, m.text)
}

func extraction(path string, pattern string) ([]Match, error) {
	var found []Match

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// To exclude ./gogrep and all binary files
	firstBytes := make([]byte, 512)
	n, readErr := f.Read(firstBytes)
	if readErr != nil && readErr != io.EOF {
		return nil, readErr
	}
	if bytes.IndexByte(firstBytes[:n], 0) != -1 {
		return nil, nil
	}

	_, seekErr := f.Seek(0, io.SeekStart) // put the cursor at the beginning of the file
	if seekErr != nil {
		return nil, seekErr
	}
	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)
	counter := 1
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, pattern) {
			found = append(found, Match{path, counter, line})
		}
		counter++
	}
	scanErr := scanner.Err()
	if scanErr != nil {
		return nil, scanErr
	}

	return found, nil
}

func search(wg *sync.WaitGroup, jobs <-chan string, results chan<- Match, pattern string) {
	defer wg.Done()
	for path := range jobs {
		allMatches, err := extraction(path, pattern)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR - %s: %v\n", path, err)
			continue
		}
		for _, match := range allMatches {
			results <- match
		}
	}
}
