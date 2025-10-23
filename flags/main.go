package main

import (
	"fmt"
	"os"
)

func Index(s string, toFind string) int {
	if len(toFind) == 0 {
		return 0
	}
	if len(s) == 0 {
		return -1
	}
	for i := 0; i < len(s); i++ {
		if s[i] == toFind[0] {
			if len(toFind) == 1 {
				return i
			}
			if len(s[i:]) >= len(toFind) {
				if s[i:i+len(toFind)] == toFind {
					return i
				}
			}
		}
	}
	return -1
}

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}

func main() {
	args := os.Args[1:]

	// Check for help flag or no arguments
	if len(args) == 0 {
		printHelp()
		return
	}

	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			printHelp()
			return
		}
	}

	var insertValue string
	var order bool
	var mainString string

	// Parse flags and extract values
	for _, arg := range args {
		if Index(arg, "--insert=") == 0 {
			insertValue = arg[9:] // Skip "--insert="
		} else if Index(arg, "-i=") == 0 {
			insertValue = arg[3:] // Skip "-i="
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else if len(arg) > 0 && arg[0] != '-' {
			mainString = arg
		}
	}

	// Combine main string with insert value
	result := mainString + insertValue

	// Sort if order flag is present
	if order {
		runes := []rune(result)
		// Bubble sort
		for i := 0; i < len(runes)-1; i++ {
			for j := i + 1; j < len(runes); j++ {
				if runes[i] > runes[j] {
					runes[i], runes[j] = runes[j], runes[i]
				}
			}
		}
		result = string(runes)
	}

	fmt.Println(result)
}
