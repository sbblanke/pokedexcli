package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	trimmed := strings.TrimSpace(text)
	words := strings.Fields(trimmed)
	cleaned := make([]string, 0, len(words))
	for _, word := range words {
		cleaned = append(cleaned, strings.ToLower(strings.TrimSpace(word)))
	}
	return cleaned
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// implement break condition
		fmt.Print("Pokedex > ")
		scanner.Scan()
		if scanner.Err() != nil {
			fmt.Println("Error reading input:", scanner.Err())
			break
		}
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		fmt.Printf("Your command was: %v\n", cleanedInput[0])
	}
}
