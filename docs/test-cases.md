# Golden Test Set

## Basic Functional Test Cases (from Audit Examples)

### Test Case 1: Case Transformations
**Input**: `"it (cap) was the best of times, it was the worst of times (up)"`
**Expected Output**: `"It was the best of times, it was the worst of TIMES"`
**Rules Tested**: Single word capitalization, single word uppercase

### Test Case 2: Multi-word Case Transformation  
**Input**: `"it was the age of foolishness (cap, 6)"`
**Expected Output**: `"It Was The Age Of Foolishness"`
**Rules Tested**: Multi-word capitalization with count

### Test Case 3: Multi-word Lowercase
**Input**: `"IT WAS THE (low, 3) winter of despair"`
**Expected Output**: `"it was the winter of despair"`
**Rules Tested**: Multi-word lowercase transformation

### Test Case 4: Number Base Conversions
**Input**: `"Simply add 42 (hex) and 10 (bin) and you will see the result is 68"`
**Expected Output**: `"Simply add 66 and 2 and you will see the result is 68"`
**Rules Tested**: Hexadecimal and binary to decimal conversion

### Test Case 5: Article Correction
**Input**: `"There is no greater agony than bearing a untold story inside you"`
**Expected Output**: `"There is no greater agony than bearing an untold story inside you"`
**Rules Tested**: A to an conversion before vowels

### Test Case 6: Punctuation Formatting
**Input**: `"Punctuation tests are ... kinda boring ,what do you think ?"`
**Expected Output**: `"Punctuation tests are... kinda boring, what do you think?"`
**Rules Tested**: Punctuation spacing and ellipsis grouping

## Advanced Test Cases (Tricky Scenarios)

### Test Case 7: Modifiers Attached to Words Without Spaces
**Input**: `"after rapping out its messages(cap, 3), as the spirits"`
**Expected Output**: `"after rapping Out Its Messages, as the spirits"`
**Rules Tested**: Case transformations work when modifier is directly attached to word without space
**Note**: The `(cap, 3)` attached to "messages" should capitalize the 3 preceding words: "out its messages"

### Test Case 8: Quote Handling with Multiple Words
**Input**: `"As he said: ' I am the most well-known person in the world '"`
**Expected Output**: `"As he said: 'I am the most well-known person in the world'"`
**Rules Tested**: Quote formatting with multiple words inside

### Test Case 9: Mixed Transformations with Punctuation
**Input**: `"The number A (hex) is great (up) ! Don't you think ?"`
**Expected Output**: `"The number 10 is GREAT! Don't you think?"`
**Rules Tested**: Hex conversion, uppercase, punctuation spacing

### Test Case 10: Complex Case Transformation Chain
**Input**: `"this SENTENCE has (low, 2) mixed CASE problems (cap, 2)"`
**Expected Output**: `"this sentence has mixed Case Problems"`
**Rules Tested**: Multiple case transformations in sequence

### Test Case 11: Article Correction with Various Vowels
**Input**: `"I need a apple, a elephant, a igloo, a orange, and a umbrella"`
**Expected Output**: `"I need an apple, an elephant, an igloo, an orange, and an umbrella"`
**Rules Tested**: Article correction with all vowels

### Test Case 12: Nested Punctuation and Quotes
**Input**: `"He shouted ' Help me !' and then ran ..."`
**Expected Output**: `"He shouted 'Help me!' and then ran..."`
**Rules Tested**: Quote handling with internal punctuation, ellipsis formatting

### Test Case 13: Modifiers at Start of Text (Orphaned Modifiers)
**Input**: `"(up)it was the best of times"`
**Expected Output**: `"it was the best of times"`
**Rules Tested**: Modifiers at start with no preceding words are removed entirely
**Note**: The `(up)` has no words to transform, so it should be deleted completely

### Test Case 14: Number Conversions Without Spaces
**Input**: `"The value A(hex) and 1010(bin) are equal"`
**Expected Output**: `"The value 10 and 10 are equal"`
**Rules Tested**: Number conversion modifiers work when directly attached to numbers
**Note**: Both `A(hex)` and `1010(bin)` should convert to `10`

### Test Case 15: Mixed Orphaned Modifiers
**Input**: `"(hex)hello (bin)world A(hex) works"`
**Expected Output**: `"hello world 10 works"`
**Rules Tested**: Orphaned modifiers are removed, valid conversions work
**Note**: `(hex)` and `(bin)` at start are removed, `A(hex)` converts to `10`

### Test Case 16: Article Correction with Case Matching
**Input**: `"I am a optimist but a optimist(up, 2) who believes"`
**Expected Output**: `"I am an optimist but AN OPTIMIST who believes"`
**Rules Tested**: Article correction matches the case style of the following word
**Note**: `a optimist` → `an optimist` (lowercase), `a optimist(up, 2)` → `AN OPTIMIST` (uppercase article matches uppercase words)

### Test Case 17: Multiple Space Normalization
**Input**: `"wisdom     ,     it was good    !    ' quote '           and"`
**Expected Output**: `"wisdom, it was good! 'quote' and"`
**Rules Tested**: Multiple spaces around punctuation and after quotes are normalized to single spaces
**Note**: Preserves text structure while cleaning up excessive spacing

### Test Case 18: Case Transformations Skip Numbers
**Input**: `"There were A (hex) kings (up, 3)"`
**Expected Output**: `"THERE WERE 10 KINGS"`
**Rules Tested**: Case transformations count only words, not numbers
**Note**: `A (hex)` → `10`, then `(up, 3)` transforms 3 words: "kings", "were", "There" (skipping the number "10")

### Test Case 19: Invalid Number Modifiers Removed
**Input**: `"The code XYZ (hex) and 999 (bin) are invalid formats"`
**Expected Output**: `"The code XYZ and 999 are invalid formats"`
**Rules Tested**: Invalid number format modifiers are removed entirely with proper spacing
**Note**: `XYZ (hex)` → `XYZ` (invalid hex removed), `999 (bin)` → `999` (invalid binary removed). Spaces are properly normalized.

## Comprehensive Test Case (Large Paragraph)

### Test Case 20: Complete Integration Test
**Input**: 
```
it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair. There were A (hex) kings with large jaws and a queen with a plain face, on the throne of England ; there were a king with a large jaw and a queen with a fair face, on the throne of France. In both countries it was clearer than crystal to the lords of the State preserves of loaves and fishes, that things in general were settled for ever. It was the year of Our Lord one thousand seven hundred and seventy-five (cap, 10) . Spiritual revelations were conceded to England at that favoured period, as at this. Mrs. Southcott had recently attained her five-and-twentieth year, and Joanna Southcott had likewise attained hers ; and the Cock-lane ghost had been laid only a round dozen of years, after rapping out its messages, as the spirits of this very year last past (cap, 5) have rapped out theirs unto a admiring world. The message was simple : ' We are here ! We are watching ! ' and the people believed ...
```

**Expected Output**:
```
It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair. There were 10 kings with large jaws and an queen with an plain face, on the throne of England; there were an king with an large jaw and an queen with an fair face, on the throne of France. In both countries it was clearer than crystal to the lords of the State preserves of loaves and fishes, that things in general were settled for ever. It Was The Year Of Our Lord One Thousand Seven Hundred And Seventy-five. Spiritual revelations were conceded to England at that favoured period, as at this. Mrs. Southcott had recently attained her five-and-twentieth year, and Joanna Southcott had likewise attained hers; and the Cock-lane ghost had been laid only an round dozen of years, after rapping out its messages, as The Spirits Of This Very Year last past have rapped out theirs unto an admiring world. The message was simple: 'We are here! We are watching!' and the people believed...
```

**Rules Tested**: All transformation rules in combination - case transformations (single and multi-word), number conversions, punctuation formatting, quote handling, and article corrections.

## Test Validation Criteria

Each test case should verify:
1. **Correctness**: Output matches expected result exactly
2. **Completeness**: All applicable rules are applied
3. **Order**: Rules are applied in correct sequence
4. **Edge Cases**: Boundary conditions are handled properly
5. **Performance**: Processing completes in reasonable time