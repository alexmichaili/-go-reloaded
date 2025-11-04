# TASK-008: Article Correction (a/an)

## Functionality
Implement automatic correction of articles from "a" to "an" before words starting with vowels or "h".

## Test-Driven Development (TDD) Approach
1. **Write Tests First**: Create tests for article correction with all vowel cases
2. **Implement**: Build article detection and correction system
3. **Validate**: All article corrections work correctly including edge cases

## Implementation Goal
- Detect "a" followed by words starting with vowels (a, e, i, o, u) or "h"
- Replace "a" with "an" in these cases
- Handle case sensitivity properly
- Preserve original text structure

## Test Cases to Implement
```go
func TestVowelCorrection(t *testing.T)
func TestHCorrection(t *testing.T)
func TestCaseSensitivity(t *testing.T)
func TestNoCorrection(t *testing.T)
func TestMultipleArticles(t *testing.T)
```

## Functions to Create
- `ProcessArticleCorrection(tokens []Token) []Token`
- `StartsWithVowelOrH(word string) bool`
- `IsArticle(word string) bool`
- `CorrectArticle(tokens []Token, index int) []Token`

## Test Examples
- `"a amazing"` → `"an amazing"`
- `"a elephant"` → `"an elephant"`
- `"a honest"` → `"an honest"`
- `"a house"` → `"an house"`
- `"a university"` → `"an university"`
- `"a cat"` → `"a cat"` (no change)

## Article Rules
1. **Detect "a"**: Find article "a" (case insensitive)
2. **Check next word**: Examine first letter of following word
3. **Vowel check**: Replace if starts with a, e, i, o, u, or h
4. **Preserve case**: Maintain original capitalization pattern

## Acceptance Criteria
- [ ] Corrects "a" to "an" before vowels
- [ ] Corrects "a" to "an" before "h"
- [ ] Preserves case sensitivity
- [ ] Handles multiple articles in text
- [ ] Leaves correct articles unchanged

## Validation Steps
1. Test correction with all vowels (a, e, i, o, u)
2. Test correction with "h" words
3. Test case preservation (A → An, a → an)
4. Test words that should not be corrected
5. Test multiple articles in same sentence