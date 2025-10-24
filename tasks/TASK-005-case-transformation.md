# TASK-005: Case Transformation Stage

## Objective
Implement case transformations for (up), (low), (cap) and their numeric variants.

## Requirements
- `(up)` - Convert previous word to uppercase
- `(low)` - Convert previous word to lowercase  
- `(cap)` - Capitalize previous word
- `(up, N)` - Convert previous N words to uppercase
- `(low, N)` - Convert previous N words to lowercase
- `(cap, N)` - Capitalize previous N words

## Test Cases
```
Input: ["hello", "(up)"] → ["HELLO"]
Input: ["WORLD", "(low)"] → ["world"]
Input: ["hello", "(cap)"] → ["Hello"]
Input: ["hello", "world", "(up,", "2)"] → ["HELLO", "WORLD"]
```

## Acceptance Criteria
- [ ] Single word transformations work
- [ ] Numeric variants work correctly
- [ ] Annotations are removed after processing
- [ ] Edge cases handled (N > available words)