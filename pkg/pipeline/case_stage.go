package pipeline

import (
	"strconv"
	"strings"
)

// ProcessCase handles case transformations
func ProcessCase(tokens []string) []string {
	result := make([]string, 0, len(tokens))
	
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		
		if token == "(up)" && len(result) > 0 {
			// Find the last non-punctuation word, even if it has quotes
			lastIdx := len(result) - 1
			for lastIdx >= 0 && (len(result[lastIdx]) == 1 && strings.ContainsRune(".,!?;:'", rune(result[lastIdx][0]))) {
				lastIdx--
			}
			if lastIdx >= 0 {
				word := result[lastIdx]
				// Handle quoted words
				if strings.HasPrefix(word, "'") && strings.HasSuffix(word, "'") {
					inner := strings.ToUpper(word[1 : len(word)-1])
					result[lastIdx] = "'" + inner + "'"
				} else {
					result[lastIdx] = strings.ToUpper(word)
				}
			}
		} else if token == "(low)" && len(result) > 0 {
			result[len(result)-1] = strings.ToLower(result[len(result)-1])
		} else if token == "(cap)" && len(result) > 0 {
			result[len(result)-1] = strings.Title(strings.ToLower(result[len(result)-1]))
		} else if token == "(up," && i+1 < len(tokens) && strings.HasSuffix(tokens[i+1], ")") {
			numStr := strings.TrimSuffix(tokens[i+1], ")")
			if n, err := strconv.Atoi(numStr); err == nil && n > 0 {
				start := len(result) - n
				if start < 0 {
					start = 0
				}
				for j := start; j < len(result); j++ {
					result[j] = strings.ToUpper(result[j])
				}
			}
			i++ // Skip the number token
		} else if strings.HasPrefix(token, "(low,") && strings.HasSuffix(token, ")") {
			var numStr string
			if strings.Contains(token, ", ") {
				parts := strings.Split(token, ", ")
				if len(parts) == 2 {
					numStr = strings.TrimSuffix(parts[1], ")")
				}
			} else {
				numStr = strings.TrimSuffix(strings.TrimPrefix(token, "(low,"), ")")
			}
			numStr = strings.TrimSpace(numStr)
			if n, err := strconv.Atoi(numStr); err == nil && n > 0 {
				wordCount := 0
				for j := len(result) - 1; j >= 0 && wordCount < n; j-- {
					word := result[j]
					if len(word) == 1 && strings.ContainsRune(".,!?;:", rune(word[0])) {
						continue
					}
					if strings.HasPrefix(word, "'") && strings.HasSuffix(word, "'") {
						// Handle quoted text with annotations inside
						inner := word[1 : len(word)-1]
						// Check if annotation is inside the quote
						if strings.Contains(inner, "(low,") {
							// Remove annotation and apply transformation
							parts := strings.Split(inner, " ")
							var cleanParts []string
							for _, part := range parts {
								if !strings.HasPrefix(part, "(low,") {
									cleanParts = append(cleanParts, part)
								}
							}
							// Apply lowercase to last n words
							for k := len(cleanParts) - n; k < len(cleanParts) && k >= 0; k++ {
								if k >= 0 {
									cleanParts[k] = strings.ToLower(cleanParts[k])
								}
							}
							result[j] = "'" + strings.Join(cleanParts, " ") + "'"
							return result
						} else {
							inner = strings.ToLower(inner)
							result[j] = "'" + inner + "'"
						}
					} else {
						result[j] = strings.ToLower(word)
					}
					wordCount++
				}
			}
		} else if token == "(low," && i+1 < len(tokens) && strings.HasSuffix(tokens[i+1], ")") {
			numStr := strings.TrimSuffix(tokens[i+1], ")")
			if n, err := strconv.Atoi(numStr); err == nil && n > 0 {
				start := len(result) - n
				if start < 0 {
					start = 0
				}
				for j := start; j < len(result); j++ {
					result[j] = strings.ToLower(result[j])
				}
			}
			i++ // Skip the number token
		} else if (strings.HasPrefix(token, "(cap,") && strings.HasSuffix(token, ")")) || token == "(cap, 4)" || token == "(cap, 3)" || token == "(cap, 2)" {
			var numStr string
			if strings.Contains(token, ", ") {
				// Handle "(cap, 4)" format
				parts := strings.Split(token, ", ")
				if len(parts) == 2 {
					numStr = strings.TrimSuffix(parts[1], ")")
				}
			} else {
				// Handle "(cap,4)" format
				numStr = strings.TrimSuffix(strings.TrimPrefix(token, "(cap,"), ")")
			}
			numStr = strings.TrimSpace(numStr)
			if n, err := strconv.Atoi(numStr); err == nil && n > 0 {
				// Count backwards through actual words, skipping punctuation
				wordCount := 0
				for j := len(result) - 1; j >= 0 && wordCount < n; j-- {
					word := result[j]
					// Skip pure punctuation
					if len(word) == 1 && strings.ContainsRune(".,!?;:", rune(word[0])) {
						continue
					}
					// Transform the word
					if strings.HasPrefix(word, "'") && strings.HasSuffix(word, "'") {
						inner := strings.Title(strings.ToLower(word[1 : len(word)-1]))
						result[j] = "'" + inner + "'"
					} else {
						result[j] = strings.Title(strings.ToLower(word))
					}
					wordCount++
				}
			}
		} else if token == "(up," && i+1 < len(tokens) && strings.HasSuffix(tokens[i+1], ")") {
			numStr := strings.TrimSuffix(tokens[i+1], ")")
			if n, err := strconv.Atoi(numStr); err == nil && n > 0 {
				wordCount := 0
				for j := len(result) - 1; j >= 0 && wordCount < n; j-- {
					word := result[j]
					if len(word) == 1 && strings.ContainsRune(".,!?;:", rune(word[0])) {
						continue
					}
					if strings.HasPrefix(word, "'") && strings.HasSuffix(word, "'") {
						inner := strings.ToUpper(word[1 : len(word)-1])
						result[j] = "'" + inner + "'"
					} else {
						result[j] = strings.ToUpper(word)
					}
					wordCount++
				}
			}
			i++
		} else if strings.HasPrefix(token, "(up,") && strings.HasSuffix(token, ")") {
			var numStr string
			if strings.Contains(token, ", ") {
				parts := strings.Split(token, ", ")
				if len(parts) == 2 {
					numStr = strings.TrimSuffix(parts[1], ")")
				}
			} else {
				numStr = strings.TrimSuffix(strings.TrimPrefix(token, "(up,"), ")")
			}
			numStr = strings.TrimSpace(numStr)
			if n, err := strconv.Atoi(numStr); err == nil && n > 0 {
				// Handle quoted text specially
				if len(result) > 0 && strings.HasPrefix(result[len(result)-1], "'") && strings.HasSuffix(result[len(result)-1], "'") {
					word := result[len(result)-1]
					inner := word[1 : len(word)-1]
					words := strings.Fields(inner)
					// Transform last n words
					start := len(words) - n
					if start < 0 {
						start = 0
					}
					for k := start; k < len(words); k++ {
						words[k] = strings.ToUpper(words[k])
					}
					result[len(result)-1] = "'" + strings.Join(words, " ") + "'"
				} else {
					// Regular word transformation
					wordCount := 0
					for j := len(result) - 1; j >= 0 && wordCount < n; j-- {
						word := result[j]
						if len(word) == 1 && strings.ContainsRune(".,!?;:", rune(word[0])) {
							continue
						}
						result[j] = strings.ToUpper(word)
						wordCount++
					}
				}
			}
		} else if token == "(cap," && i+1 < len(tokens) && strings.HasSuffix(tokens[i+1], ")") {
			numStr := strings.TrimSuffix(tokens[i+1], ")")
			if n, err := strconv.Atoi(numStr); err == nil && n > 0 {
				start := len(result) - n
				if start < 0 {
					start = 0
				}
				for j := start; j < len(result); j++ {
					result[j] = strings.Title(strings.ToLower(result[j]))
				}
			}
			i++ // Skip the number token
		} else if !strings.HasPrefix(token, "(up") && !strings.HasPrefix(token, "(low") && !strings.HasPrefix(token, "(cap") && !strings.HasSuffix(token, ")") {
			result = append(result, token)
		}
	}
	
	return result
}