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
	root, pattern := cliParsing(os.Args) // ne pas oublier de rajouter le pattern

	var wg sync.WaitGroup

	jobs := make(chan string)
	go feedJobs(root, jobs)

	// for filePath := range jobs { // écrire "for range jobs" consomme la première valeur
	// 	fmt.Printf("%v\n", filePath)
	// }
	results := make(chan Match)
	goroutines := 4
	for range goroutines {
		wg.Add(1)
		go search(&wg, jobs, results, pattern)
	}
	for match := range results{
		fmt.Printf(match)
	}
	wg.Wait()
	close(results)
}

// func main(){
// 	var wg sync.WaitGroup

//     // 1. Channels avec buffer pour ne pas bloquer sans goroutine
//     jobs := make(chan string, 1)
//     results := make(chan Match, 10) // >= au nombre de matchs attendus dans le fichier de test

//     // 2. On remplit jobs et on le FERME tout de suite pour que `for range jobs` s'arrête
//     jobs <- "./test_rep/file.txt"
//     close(jobs)

//     // 3. On prévient le WaitGroup et on appelle search normalement (sans `go`)
//     wg.Add(1)
//     search(&wg, jobs, results, "tout")

//     // 4. search est fini : on ferme results et on affiche ce qu'il a mis dedans
//     close(results)
//     for match := range results {
//         fmt.Printf("%+v\n", match)
//     }
// }
