# TASK-006: Punctuation Normalization Stage

## Objective
Normalize spacing around punctuation marks.

## Requirements
- Remove spaces before: `,` `.` `!` `?` `;` `:`
- Add single space after punctuation (if not at end)
- Handle multiple punctuation marks (`...`, `!!`, `!?`)
- Normalize ellipses (`...`)

## Test Cases
```
Input: ["Hello", ",", "world", "!"] → ["Hello,", "world!"]
Input: ["What", "?", "Really", "!"] → ["What?", "Really!"]
Input: ["Wait", ".", ".", "."] → ["Wait..."]
Input: ["Amazing", "!", "!"] → ["Amazing!!"]
```

## Acceptance Criteria
- [ ] Spaces removed before punctuation
- [ ] Proper spacing after punctuation
- [ ] Multiple punctuation handled correctly
- [ ] Ellipses normalized properly