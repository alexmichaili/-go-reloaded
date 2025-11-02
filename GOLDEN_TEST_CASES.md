# Golden Test Set - Success Test Cases

## Test 1: Hex Number Conversion
**Input**: `I have 10E (hex) files in my folder`
**Expected**: `I have 270 files in my folder`
**Actual**: `I have 270 files in my folder`
**Status**: PASS

## Test 2: Binary Number Conversion
**Input**: `It has been 1010 (bin) years`
**Expected**: `It has been 10 years`
**Actual**: `It has been 10 years`
**Status**: PASS

## Test 3: Article Correction
**Input**: `A elephant walked by a university`
**Expected**: `An elephant walked by a university`
**Actual**: `An elephant walked by a university`
**Status**: PASS

## Test 4: Single Word Uppercase
**Input**: `This is so exciting (up)`
**Expected**: `This is so EXCITING`
**Actual**: `This is so EXCITING`
**Status**: PASS

## Test 5: Single Word Lowercase
**Input**: `If I make you ANGRY (low) you might leave`
**Expected**: `If I make you angry you might leave`
**Actual**: `If I make you angry you might leave`
**Status**: PASS

## Test 6: Single Word Capitalize
**Input**: `I thought I was foolish (cap) but I was not`
**Expected**: `I thought I was Foolish but I was not`
**Actual**: `I thought I was Foolish but I was not`
**Status**: PASS

## Test 7: Multiple Words Capitalize
**Input**: `this is a example (cap, 2) of transformation`
**Expected**: `this is An Example of transformation`
**Actual**: `this is An Example of transformation`
**Status**: PASS

## Test 8: Quote Normalization with Transformation
**Input**: `She said: ' That is so exciting (up) ! '`
**Expected**: `She said: 'That is so EXCITING!'`
**Actual**: `She said: 'That is so EXCITING!'`
**Status**: PASS

## Test 9: Punctuation Normalization
**Input**: `I was thinking ... You were right .`
**Expected**: `I was thinking... You were right.`
**Actual**: `I was thinking... You were right.`
**Status**: PASS

## Test 10: Complex Multi-Rule Transformation
**Input**: `It was 1E (hex) files , a amazing moment (cap, 4) , when she shouted ' hello ' (up) and punctuation tests are ... kinda boring ,what do you think ?`
**Expected**: `It was 30 Files, An Amazing Moment, when she shouted 'HELLO' and punctuation tests are... kinda boring, what do you think?`
**Actual**: `It was 30 Files, An Amazing Moment, when she shouted 'HELLO' and punctuation tests are... kinda boring, what do you think?`
**Note**: `(cap, 4)` capitalizes 4 words: `files`, `an`, `amazing`, `moment` → `Files`, `An`, `Amazing`, `Moment`
**Status**: PASS

## Test 11: Quote Spacing Normalization
**Input**: `' awesome '.`
**Expected**: `'awesome'.`
**Actual**: `'awesome'.`
**Status**: PASS