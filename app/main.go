package main

import (
	"fmt"
	"os"

	scanner "github.com/codecrafters-io/interpreter-starter-go/internal/scanner"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: ./your_program.sh tokenize <filename>")
		os.Exit(1)
	}

	command := os.Args[1]

	if command != "tokenize" {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}

	filename := os.Args[2]
	fileContents, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	scanner := scanner.NewScanner(string(fileContents))
	tokens, scannerErrs := scanner.Scan()

	if len(scannerErrs) > 0 {
		for _, err := range scannerErrs {
			fmt.Fprintln(os.Stderr, err.Error())
		}
	}

	for _, token := range tokens {
		fmt.Println(token.ToString())
	}
	if len(scannerErrs) > 0 {
		// 65 is the code for incorrect input / invalid data so if we see any scanner errors, it breaks the syntax of Lox
		os.Exit(65)
	}
}
