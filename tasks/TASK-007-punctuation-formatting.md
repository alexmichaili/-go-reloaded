# TASK-007: Punctuation Formatting & Spacing

## Functionality
Implement punctuation formatting rules for proper spacing and grouping of punctuation marks.

## Test-Driven Development (TDD) Approach
1. **Write Tests First**: Create tests for punctuation spacing and grouping scenarios
2. **Implement**: Build punctuation formatter with grouping logic
3. **Validate**: All punctuation rules work correctly including edge cases

## Implementation Goal
- Fix spacing around punctuation: `. , ! ? : ;`
- Handle punctuation groups: `...` `!?` `!!` etc.
- Ensure punctuation is adjacent to previous word with space after
- Preserve intentional punctuation groupings

## Test Cases to Implement
```go
func TestBasicPunctuationSpacing(t *testing.T)
func TestPunctuationGroups(t *testing.T)
func TestMultiplePunctuation(t *testing.T)
func TestSentenceEnding(t *testing.T)
func TestMixedPunctuation(t *testing.T)
```

## Functions to Create
- `ProcessPunctuationFormatting(tokens []Token) []Token`
- `IsPunctuation(char rune) bool`
- `IsPunctuationGroup(tokens []Token, index int) (bool, int)`
- `FormatPunctuationSpacing(tokens []Token) []Token`

## Test Examples
- `"Hello , world"` → `"Hello, world"`
- `"What ?Really"` → `"What? Really"`
- `"I was thinking ... maybe"` → `"I was thinking... maybe"`
- `"Really !?That's crazy"` → `"Really!? That's crazy"`
- `"there ,and then BAMM !!"` → `"there, and then BAMM!!"`

## Punctuation Rules
1. **Basic punctuation** (. , ! ? : ;) should be adjacent to previous word
2. **Space after** punctuation (except at end of text)
3. **Punctuation groups** (... !? !!) should have no internal spaces
4. **No space before** punctuation

## Acceptance Criteria
- [ ] Fixes spacing around basic punctuation
- [ ] Handles punctuation groups correctly
- [ ] Preserves sentence structure
- [ ] Works with multiple consecutive punctuation
- [ ] Integrates with token pipeline system

## Validation Steps
1. Test all basic punctuation spacing examples
2. Test punctuation group handling
3. Test multiple punctuation scenarios
4. Verify sentence ending punctuation
5. Test complex mixed punctuation cases