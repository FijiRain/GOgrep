package main

import (
	"fmt"
	"os"
)

func doExist(arg string) string {
	_, err := os.Stat(arg)
	if os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "ERROR - <path> doesn't exist.")
		os.Exit(1)
	}
	return arg
}

func cliParsing(args []string) (string, string) {
	if len(args) != 3 {
		fmt.Fprintln(os.Stderr, "ERROR - Usage: ./gogrep <pattern> <path>.")
		os.Exit(1)
	}
	pattern := args[1]
	path := doExist(args[2])

	return path, pattern
}
