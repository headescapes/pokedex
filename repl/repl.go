package repl

import "strings"

func cleanInput(text string) []string {
    words := strings.Fields(text)
    for i := range words {
        words[i] = strings.ToLower(words[i])
    }
    return words
}

func CleanInput(text string) []string {
    return cleanInput(text)
}
