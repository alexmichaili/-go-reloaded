package main

import (
	"fmt"
	"go-reloaded/internal/pipeline"
)

func main() {
	text := "' Help me !'"
	tokens := pipeline.Tokenize(text)
	
	fmt.Printf("Text: %q\n", text)
	for i, token := range tokens {
		fmt.Printf("%d: Type=%d, Value=%q\n", i, token.Type, token.Value)
	}
}