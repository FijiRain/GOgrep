package main

import (
	"fmt"
	"os"
)

func doExist(arg string) string {
	_, err := os.Stat(arg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR - Verify %s exists or you have the correct access rights\n.", arg)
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
