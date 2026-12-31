package main

import "strings"

func cleanInput(text string) []string {
	trimmed := strings.TrimSpace(text)
	words := strings.Fields(trimmed)
	cleaned := make([]string, 0, len(words))
	for _, word := range words {
		cleaned = append(cleaned, strings.ToLower(strings.TrimSpace(word)))
	}
	return cleaned
}
