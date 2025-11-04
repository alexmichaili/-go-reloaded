# TASK-007: Quote Handling & Formatting

## Functionality
Implement single quote formatting to properly wrap words without internal spaces.

## Test-Driven Development (TDD) Approach
1. **Write Tests First**: Create tests for quote formatting with various scenarios
2. **Implement**: Build quote detection and formatting system
3. **Validate**: All quote handling works correctly including nested cases

## Implementation Goal
- Detect quote pairs in text: `' content '`
- Remove internal spaces within quotes
- Handle single words and multiple words within quotes
- Preserve quote positioning relative to surrounding text

## Test Cases to Implement
```go
func TestSingleWordQuotes(t *testing.T)
func TestMultiWordQuotes(t *testing.T)
func TestMultipleQuotePairs(t *testing.T)
func TestUnmatchedQuotes(t *testing.T)
func TestQuotesWithPunctuation(t *testing.T)
```

## Functions to Create
- `ProcessQuoteFormatting(tokens []Token) []Token`
- `FindQuotePairs(tokens []Token) []QuotePair`
- `FormatQuoteContent(tokens []Token, start, end int) []Token`
- `QuotePair` struct with start and end positions

## Test Examples
- `"I am ' awesome '"` → `"I am 'awesome'"`
- `"He said ' Hello world '"` → `"He said 'Hello world'"`
- `"The ' quick brown fox '"` → `"The 'quick brown fox'"`
- `"' Help me !' he shouted"` → `"'Help me!' he shouted"`

## Quote Rules
1. **Find quote pairs**: Match opening and closing single quotes
2. **Remove internal spaces**: Eliminate spaces inside quotes
3. **Preserve content**: Keep all words within quotes
4. **Handle multiple pairs**: Process multiple quote pairs in same text

## Acceptance Criteria
- [ ] Correctly identifies quote pairs
- [ ] Removes internal spaces within quotes
- [ ] Handles single and multiple words
- [ ] Processes multiple quote pairs
- [ ] Handles unmatched quotes gracefully

## Validation Steps
1. Test single word quote formatting
2. Test multiple word quote formatting
3. Test multiple quote pairs in same text
4. Test quotes with internal punctuation
5. Test error handling for unmatched quotes