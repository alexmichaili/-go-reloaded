# TASK-002: Tokenizer Implementation

## Objective
Implement the tokenizer that splits input text into processable tokens.

## Requirements
- Split text into words, punctuation, and annotations
- Handle annotations like `(hex)`, `(bin)`, `(up)`, `(cap, 3)`
- Separate punctuation from words
- Maintain token order

## Test Cases
```
Input: "Hello, world (up)!"
Expected: ["Hello", ",", "world", "(up)", "!"]

Input: "1E (hex) files"
Expected: ["1E", "(hex)", "files"]
```

## Acceptance Criteria
- [ ] Tokenizer splits text correctly
- [ ] Annotations are preserved as separate tokens
- [ ] Punctuation is separated from words
- [ ] All test cases pass