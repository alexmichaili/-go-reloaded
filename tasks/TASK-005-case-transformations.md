# TASK-005: Case Transformations (up, low, cap)

## Functionality
Implement case transformation system for uppercase, lowercase, and capitalization with single and multi-word support.

## Test-Driven Development (TDD) Approach
1. **Write Tests First**: Create tests for all case transformation scenarios
2. **Implement**: Build case transformation functions with count support
3. **Validate**: All transformations work correctly including multi-word cases

## Implementation Goal
- Transform single words with (up), (low), (cap)
- Handle multi-word transformations with count: (up, 2), (low, 3), (cap, 4)
- Preserve punctuation and spacing
- Integrate with pipeline token system

## Test Cases to Implement
```go
func TestSingleWordUppercase(t *testing.T)
func TestSingleWordLowercase(t *testing.T)
func TestSingleWordCapitalize(t *testing.T)
func TestMultiWordTransformations(t *testing.T)
func TestInvalidCount(t *testing.T)
func TestEdgeCases(t *testing.T)
```

## Functions to Create
- `ProcessCaseTransformations(tokens []Token) []Token`
- `ApplyUppercase(word string) string`
- `ApplyLowercase(word string) string`
- `ApplyCapitalize(word string) string`
- `ParseTransformationCount(modifier string) (string, int, error)`

## Test Examples
- `"go (up)!"` → `"GO!"`
- `"SHOUTING (low)"` → `"shouting"`
- `"bridge (cap)"` → `"Bridge"`
- `"this is exciting (up, 2)"` → `"this IS EXCITING"`
- `"welcome to the bridge (cap, 4)"` → `"Welcome To The Bridge"`

## Acceptance Criteria
- [ ] Single word transformations work correctly
- [ ] Multi-word transformations with counts work
- [ ] Handles invalid counts gracefully
- [ ] Preserves punctuation and spacing
- [ ] Integrates with token pipeline system

## Validation Steps
1. Test all single transformation examples
2. Test multi-word transformations with various counts
3. Test with invalid or missing counts
4. Verify punctuation preservation
5. Test edge cases (empty words, special characters)