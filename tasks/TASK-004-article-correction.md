# TASK-004: Article Correction Stage

## Objective
Implement article correction that changes "a" to "an" before vowels and 'h'.

## Requirements
- Replace "a" with "an" before words starting with vowels (a, e, i, o, u)
- Replace "a" with "an" before words starting with 'h'
- Handle both lowercase and uppercase articles
- Preserve original case when possible

## Test Cases
```
Input: ["a", "apple"] → ["an", "apple"]
Input: ["A", "honest"] → ["An", "honest"]
Input: ["a", "cat"] → ["a", "cat"] (no change)
Input: ["a", "university"] → ["a", "university"] (u sounds like 'you')
```

## Acceptance Criteria
- [ ] "a" → "an" conversion before vowels
- [ ] "a" → "an" conversion before 'h'
- [ ] Case preservation works
- [ ] No conversion for consonant sounds