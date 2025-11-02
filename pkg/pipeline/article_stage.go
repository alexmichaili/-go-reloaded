package pipeline

import (
	"strings"
)

// ProcessArticles corrects 'a' to 'an' before vowel sounds
func ProcessArticles(tokens []string) []string {
	for i := 0; i < len(tokens)-1; i++ {
		if strings.ToLower(tokens[i]) == "a" {
			next := strings.ToLower(tokens[i+1])
			if len(next) > 0 {
				firstChar := rune(next[0])
				// Check for vowel sounds (including silent h), but exclude 'u' words that sound like 'you'
				if (strings.ContainsRune("aeiou", firstChar) && !(firstChar == 'u' && (next == "university" || next == "uniform" || next == "unique"))) || 
				   (firstChar == 'h' && (next == "honest" || next == "hour" || next == "honor")) {
					if tokens[i] == "A" {
						tokens[i] = "An"
					} else {
						tokens[i] = "an"
					}
				}
			}
		}
	}
	return tokens
}