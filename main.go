package main

import (
	"fmt"
	"io/fs"
	"os"
	"sync"

	// "io"
	// "bufio"
	"strings"
	"path/filepath"
)

func search(wg *sync.WaitGroup, mutex *sync.Mutex) {
	defer wg.Done()
}

func main() {
	path, pattern := cliParsing(os.Args)
	// fmt.Println(path)
	// fmt.Println(pattern)

	var wg sync.WaitGroup
	var mutex sync.Mutex

	jobs := make(chan string)
	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error { // Pour éviter de fonctionner avec "jobs" en global ou passer par une struct
		if strings.HasPrefix(path, "."){
			return filepath.SkipDir
		}
		if err != nil{
			return err
		}
		jobs<-path
		return nil
	})
	if err != nil{
		fmt.Fprintln(os.Stderr, "ERROR - %s: %v\n", path, err)
	}
	close(jobs)

	// TODO: lancer les workers ici
	goroutines := 4

	for range goroutines {
		wg.Add(1)
		go search(&wg, &mutex)
	}

	wg.Wait()
}

/*
Choix d'architecture :

- Les workers ne sont lancés que si le fichier/dossier existe pour préserver la ressource
-
*/
