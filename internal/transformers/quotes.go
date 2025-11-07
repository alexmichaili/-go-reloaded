package transformers

import (
	"go-reloaded/internal/pipeline"
)

// QuotePair represents a pair of matching quotes
type QuotePair struct {
	Start int
	End   int
}

// ProcessQuoteFormatting formats single quotes by removing internal spaces
func ProcessQuoteFormatting(tokens []pipeline.Token) []pipeline.Token {
	if len(tokens) == 0 {
		return tokens
	}

	// Find all quote pairs
	pairs := FindQuotePairs(tokens)
	
	if len(pairs) == 0 {
		return tokens // No quote pairs found, return unchanged
	}

	result := []pipeline.Token{}
	lastProcessed := -1

	for _, pair := range pairs {
		// Add tokens before this quote pair
		for i := lastProcessed + 1; i < pair.Start; i++ {
			result = append(result, tokens[i])
		}

		// Process the quote pair
		formatted := FormatQuoteContent(tokens, pair.Start, pair.End)
		result = append(result, formatted...)

		lastProcessed = pair.End
	}

	// Add remaining tokens after the last quote pair
	for i := lastProcessed + 1; i < len(tokens); i++ {
		result = append(result, tokens[i])
	}

	return result
}

// FindQuotePairs finds matching pairs of quotes (both single and double)
func FindQuotePairs(tokens []pipeline.Token) []QuotePair {
	var pairs []QuotePair
	var openQuote int = -1

	for i, token := range tokens {
		if token.Type == pipeline.PUNCTUATION {
			// Check if token contains a quote (single or double)
			if token.Value == "'" || token.Value == "\"" {
				if openQuote == -1 {
					// Found opening quote
					openQuote = i
				} else {
					// Found closing quote
					pairs = append(pairs, QuotePair{Start: openQuote, End: i})
					openQuote = -1
				}
			} else if len(token.Value) > 1 && (token.Value[len(token.Value)-1] == '\'' || token.Value[len(token.Value)-1] == '"') {
				// Quote at end of punctuation (like "!'" or "!\"")
				if openQuote != -1 {
					pairs = append(pairs, QuotePair{Start: openQuote, End: i})
					openQuote = -1
				}
			} else if len(token.Value) > 1 && (token.Value[0] == '\'' || token.Value[0] == '"') {
				// Quote at start of punctuation (like "'!" or "\"!")
				if openQuote == -1 {
					openQuote = i
				}
			}
		}
	}

	return pairs
}

// FormatQuoteContent formats the content between quotes by removing leading/trailing spaces
func FormatQuoteContent(tokens []pipeline.Token, start, end int) []pipeline.Token {
	if start >= end || start < 0 || end >= len(tokens) {
		return []pipeline.Token{}
	}

	result := []pipeline.Token{}
	
	// Handle opening quote (might be part of punctuation)
	startToken := tokens[start]
	if startToken.Value == "'" || startToken.Value == "\"" {
		result = append(result, startToken)
	} else if len(startToken.Value) > 1 && (startToken.Value[0] == '\'' || startToken.Value[0] == '"') {
		// Quote at start of punctuation, add just the quote
		quoteChar := string(startToken.Value[0])
		result = append(result, pipeline.Token{Type: pipeline.PUNCTUATION, Value: quoteChar})
	}

	// Collect content between quotes, trimming leading/trailing spaces
	content := []pipeline.Token{}
	for i := start + 1; i < end; i++ {
		content = append(content, tokens[i])
	}

	// Remove leading spaces
	for len(content) > 0 && content[0].Type == pipeline.SPACE {
		content = content[1:]
	}

	// Remove trailing spaces and spaces before punctuation
	for len(content) > 0 {
		lastToken := content[len(content)-1]
		if lastToken.Type == pipeline.SPACE {
			content = content[:len(content)-1]
		} else {
			break
		}
	}
	
	// Also remove spaces before punctuation within the content
	for i := len(content) - 2; i >= 0; i-- {
		if content[i].Type == pipeline.SPACE && content[i+1].Type == pipeline.PUNCTUATION {
			// Remove space before punctuation
			content = append(content[:i], content[i+1:]...)
		}
	}

	// Add the trimmed content
	result = append(result, content...)

	// Handle closing quote (might be part of punctuation)
	endToken := tokens[end]
	if endToken.Value == "'" || endToken.Value == "\"" {
		result = append(result, endToken)
	} else if len(endToken.Value) > 1 && (endToken.Value[len(endToken.Value)-1] == '\'' || endToken.Value[len(endToken.Value)-1] == '"') {
		// Quote at end of punctuation, add punctuation without quote then quote
		quoteChar := string(endToken.Value[len(endToken.Value)-1])
		punctOnly := endToken.Value[:len(endToken.Value)-1]
		result = append(result, pipeline.Token{Type: pipeline.PUNCTUATION, Value: punctOnly})
		result = append(result, pipeline.Token{Type: pipeline.PUNCTUATION, Value: quoteChar})
	}

	return result
}