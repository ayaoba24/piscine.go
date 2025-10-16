package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	name := os.Args[0]

	// Find last '/' to extract basename
	lastSlash := -1
	for i, r := range name {
		if r == '/' {
			lastSlash = i
		}
	}

	// Slice name to after last slash
	if lastSlash != -1 {
		name = name[lastSlash+1:]
	}

	// Print each rune using PrintRune
	for _, r := range name {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
