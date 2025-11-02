package main

import (
	"fmt"
	"strings"
	"testing"
)

// func TestMapWords(t *testing.T) { calls main.functions
// for a valid return value.
func TestMapWords(t *testing.T) {
	text := "Almaty New-York Sidney Almaty Moscow Almaty Moscow"

	words := strings.Split(text, " ")
	fmt.Println(words)
	if len(words) != 7 {
		t.Errorf(`Init words = %d, %d, want match for %#q`, len(words), 7, words)
	}

	mapWords := make(map[string]int)
	for _, w := range words {
		mapWords[w] = findWord(w, words)
	}
	fmt.Println(mapWords)

	if len(mapWords) != 4 {
		t.Errorf(`Map words = %d, %d, want match for %#q`, len(mapWords), 4, mapWords)
	}

	if mapWords["Almaty"] != 3 {
		t.Errorf(`Almaty words = %d, %d`, mapWords["Almaty"], 3)
	}

	if mapWords["New-York"] != 1 {
		t.Errorf(`New-York words = %d, %d`, mapWords["New-York"], 1)
	}

	if mapWords["Sidney"] != 1 {
		t.Errorf(`Sidney words = %d, %d`, mapWords["Sidney"], 1)
	}

	if mapWords["Moscow"] != 2 {
		t.Errorf(`Moscow words = %d, %d`, mapWords["Moscow"], 2)
	}

}
