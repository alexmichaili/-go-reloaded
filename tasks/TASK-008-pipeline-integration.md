# TASK-008: Pipeline Integration

## Objective
Integrate all stages into a complete pipeline and add end-to-end testing.

## Requirements
- Create pipeline orchestrator
- Chain all stages in correct order
- Implement file I/O integration
- Add comprehensive integration tests

## Pipeline Order
1. Tokenizer
2. Number Conversion (hex/bin)
3. Article Correction (a/an)
4. Case Transformation
5. Punctuation Normalization
6. Quote Normalization

## Integration Test
```
Input: "It was 1E (hex) files , a amazing moment (cap, 4) , when she shouted ' hello ' (up)"
Expected: "It was 30 files, An Amazing Moment, when she shouted 'HELLO'"
```

## Acceptance Criteria
- [ ] All stages integrated correctly
- [ ] Pipeline processes text end-to-end
- [ ] File I/O works properly
- [ ] Integration test passes