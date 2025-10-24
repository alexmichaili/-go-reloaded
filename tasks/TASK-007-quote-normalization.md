# TASK-007: Quote Normalization Stage

## Objective
Normalize single quote placement and spacing.

## Requirements
- Remove spaces inside quotes: `' word '` → `'word'`
- Ensure quotes are properly paired
- Handle multiple quoted sections
- Maintain quote balance

## Test Cases
```
Input: ["I", "said", "'", "hello", "'"] → ["I", "said", "'hello'"]
Input: ["'", "amazing", "'", "work"] → ["'amazing'", "work"]
Input: ["She", "said", "'", "hi", "there", "'"] → ["She", "said", "'hi there'"]
```

## Acceptance Criteria
- [ ] Spaces removed inside quotes
- [ ] Quote pairing works correctly
- [ ] Multiple words in quotes handled
- [ ] Unmatched quotes handled gracefully