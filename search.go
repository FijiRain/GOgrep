package main

import (
	"bufio"
	"fmt"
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

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)
	counter := 1
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, pattern) {
			found = append(found, Match{path, counter, line})
		}
		counter++
	}
	scan_err := scanner.Err()
	if scan_err != nil {
		return nil, scan_err
	}

	return found, err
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
			// print ici ?
		}
	}
}
