package main

import (
	"fmt"
	"io/fs"
	"os"
	"sync"

	// "io"
	// "bufio"
	"path/filepath"
	"strings"
)

func feedJobs(root string, jobs chan<- string) {
	defer close(jobs)
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error { // Closure pour éviter de fonctionner avec "jobs" en global ou passer par une struct
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR - %s: %v\n", path, err)
			return nil
		}
		if path != root && d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
		}
		if d.IsDir() { // Car on ne souhaite que des fichiers dans jobs !
			return nil
		}
		jobs <- path
		return nil
	})
}

func main() {
	root, pattern := cliParsing(os.Args)

	var wg sync.WaitGroup

	jobs := make(chan string)
	go feedJobs(root, jobs)

	results := make(chan Match)
	goroutines := 4
	for range goroutines {
		wg.Add(1)
		go search(&wg, jobs, results, pattern)
	}
	for match := range results{
		// formater la sortie avec l'interface Stringer
	}
	wg.Wait()
	close(results)
}
