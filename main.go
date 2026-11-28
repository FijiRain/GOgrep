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

func search(wg *sync.WaitGroup, mutex *sync.Mutex) {
	defer wg.Done()
}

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
	root, _ := cliParsing(os.Args) // ne pas oublier de rajouter le pattern

	var wg sync.WaitGroup
	var mutex sync.Mutex

	jobs := make(chan string)
	go feedJobs(root, jobs)

	for filePath := range jobs { // écrire "for range jobs" consomme la première valeur
		fmt.Printf("%v\n", filePath)
	}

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
