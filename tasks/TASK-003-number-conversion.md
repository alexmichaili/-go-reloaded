# TASK-003: Number Conversion Stage

## Objective
Implement hex and binary to decimal conversion stage.

## Requirements
- Convert hexadecimal numbers followed by `(hex)` to decimal
- Convert binary numbers followed by `(bin)` to decimal
- Remove conversion annotations after processing
- Handle invalid numbers gracefully

## Test Cases
```
Input: ["1E", "(hex)"] → ["30"]
Input: ["101", "(bin)"] → ["5"]
Input: ["FF", "(hex)"] → ["255"]
Input: ["invalid", "(hex)"] → ["invalid"] (skip conversion)
```

## Acceptance Criteria
- [ ] Hex conversion works correctly
- [ ] Binary conversion works correctly
- [ ] Invalid numbers are handled gracefully
- [ ] Annotations are removed after conversion