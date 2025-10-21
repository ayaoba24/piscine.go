package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printError(err error) {
	msg := "ERROR: " + err.Error()
	for _, c := range msg {
		z01.PrintRune(c)
	}
	z01.PrintRune('\n')
}

func printContent(content []byte) {
	for _, b := range content {
		z01.PrintRune(rune(b))
	}
}

func main() {
	if len(os.Args) == 1 {
		// No arguments: read from stdin
		content, err := io.ReadAll(os.Stdin)
		if err != nil {
			printError(err)
			os.Exit(1)
		}
		printContent(content)
	} else {
		// Read files in order
		for _, filename := range os.Args[1:] {
			content, err := os.ReadFile(filename)
			if err != nil {
				printError(err)
				os.Exit(1)
			}
			printContent(content)
		}
	}
}
