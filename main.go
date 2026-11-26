package main

import (
	"fmt"
	"os"
	"sync"
	// "sync"
	// "io"
	// "bufio"
	// "strings"
	// "path/filepath"
)

func search(wg *sync.WaitGroup, mutex *sync.Mutex) {
	defer wg.Done()
}

func main() {
	path, pattern := cliParsing(os.Args)
	fmt.Println(path)
	fmt.Println(pattern)

	var wg sync.WaitGroup
	var mutex sync.Mutex

	// TODO: lancer les workers ici
	goroutines := 4

	for range goroutines {
		wg.Add(1)
		go search(&wg, &mutex)
	}

	// TODO: si dossier, filepath.WalkDir sauf si . devant

	wg.Wait()
}

/*
Choix d'architecture :

- Les workers ne sont lancés que si le fichier/dossier existe pour préserver la ressource
-
*/
