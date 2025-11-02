package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func findWord(word string, words []string) int {
	result := 0
	for _, w := range words {
		if w == word {
			result++
		}
	}
	return result
}

func main() {
	fmt.Println("Please input string:")

	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		text := scanner.Text()
		fmt.Printf("You entered text:%s\n", text)

		words := strings.Split(text, " ")
		fmt.Println(words)

		mapWords := make(map[string]int)
		for _, w := range words {
			mapWords[w] = findWord(w, words)
		}
		fmt.Println(mapWords)
	}
}
