package main
import (
    "fmt"
    "go-reloaded/internal/pipeline"
)
func main() {
    text := "Test (includingtax) and (ran dom) text"
    tokens := pipeline.Tokenize(text)
    for i, token := range tokens {
        fmt.Printf("%d: Type=%d Value=\"%s\"\n", i, int(token.Type), token.Value)
    }
}
