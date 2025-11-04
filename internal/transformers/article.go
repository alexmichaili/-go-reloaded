package transformers

import (
	"go-reloaded/internal/pipeline"
	"strings"
	"unicode"
)

// ProcessArticleCorrection corrects "a" to "an" before vowels and "h"
func ProcessArticleCorrection(tokens []pipeline.Token) []pipeline.Token {
	result := make([]pipeline.Token, len(tokens))
	copy(result, tokens)

	for i := 0; i < len(result)-2; i++ {
		// Look for pattern: "a" + space + word
		if IsArticle(result[i].Value) && 
		   result[i+1].Type == pipeline.SPACE && 
		   result[i+2].Type == pipeline.WORD {
			
			nextWord := result[i+2].Value
			if StartsWithVowelOrH(nextWord) {
				// Preserve case: "A" -> "An", "a" -> "an"
				if unicode.IsUpper(rune(result[i].Value[0])) {
					result[i].Value = "An"
				} else {
					result[i].Value = "an"
				}
			}
		}
	}

	return result
}

// StartsWithVowelOrH checks if a word starts with a vowel or "h"
func StartsWithVowelOrH(word string) bool {
	if len(word) == 0 {
		return false
	}

	firstChar := unicode.ToLower(rune(word[0]))
	vowels := "aeiou"
	
	// Check for vowels
	for _, vowel := range vowels {
		if firstChar == vowel {
			return true
		}
	}
	
	// Check for "h"
	return firstChar == 'h'
}

// IsArticle checks if a word is the article "a"
func IsArticle(word string) bool {
	return strings.ToLower(word) == "a"
}