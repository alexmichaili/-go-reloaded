# Architecture Documentation

## Pipeline Logic vs FSM Logic

This document explains two distinct architectures for implementing text transformations: **Pipeline Logic** and **Finite State Machine (FSM) Logic**.

## Pipeline Logic

Pipeline logic splits processing into a sequence of independent stages (functions). Each stage receives text (or tokens), applies one transformation, and passes the result to the next stage.

### Stage Order
1. **Tokenizer** - Splits text into tokens
2. **Hex/Bin Conversion** - Converts hex/bin → decimal
3. **Article Correction** - Fixes 'a' → 'an' when appropriate
4. **Case Transform** - Applies (up), (low), (cap), and numeric variants
5. **Punctuation Normalizer** - Fixes spaces and punctuation placement
6. **Quotes Normalizer** - Normalizes single quotes

### Advantages
- High modularity (easy to test individual stages)
- Simple to understand and debug
- Easy to add/remove stages

### Disadvantages
- Multiple passes over data (O(n × stages))
- Higher memory usage for large files

## FSM Logic

An FSM processes tokens in a single pass while maintaining state representing the current parsing/transform context.

### Advantages
- Single pass processing (O(n))
- Lower memory overhead
- More efficient for large files

### Disadvantages
- More complex state management
- Harder to test and debug
- Less modular design

## Performance Comparison

| Property | Pipeline | FSM |
|---|---|---|
| Passes over text | Multiple | Single |
| Simplicity | High | Lower |
| Contextual transforms | Harder | Natural |
| Testability | Easy | Harder |
| Memory usage | Higher | Lower |
| Large file performance | Slower | Faster |