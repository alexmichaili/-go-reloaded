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
				// Check if following word is all caps to match case style
				if len(nextWord) > 0 && strings.ToUpper(nextWord) == nextWord {
					// Following word is all caps, make article all caps
					result[i].Value = "AN"
				} else if unicode.IsUpper(rune(result[i].Value[0])) {
					// Original article was uppercase, make "An"
					result[i].Value = "An"
				} else {
					// Original article was lowercase, make "an"
					result[i].Value = "an"
				}
			}
		}
	}

	return result
}

// StartsWithVowelOrH checks if a word starts with a vowel sound or silent "h"
func StartsWithVowelOrH(word string) bool {
	if len(word) == 0 {
		return false
	}

	lowerWord := strings.ToLower(word)
	firstChar := rune(lowerWord[0])
	
	// Words starting with "u" that sound like consonants ("you" sound)
	uConsonantWords := []string{"unicorn", "university", "uniform", "unique", "unit", "united", "universe", "usual", "user", "utility"}
	for _, cWord := range uConsonantWords {
		if strings.HasPrefix(lowerWord, cWord) {
			return false
		}
	}
	
	// Check for clear vowel sounds (a, e, i, o)
	if firstChar == 'a' || firstChar == 'e' || firstChar == 'i' || firstChar == 'o' {
		return true
	}
	
	// "u" words that sound like vowels (umbrella, under, etc.)
	if firstChar == 'u' {
		return true
	}
	
	// Check for silent "h"
	return firstChar == 'h'
}

// IsArticle checks if a word is the article "a"
func IsArticle(word string) bool {
	return strings.ToLower(word) == "a"
}