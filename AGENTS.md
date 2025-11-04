# AI Agent Development Guidelines

## Overview

This project is designed to be developed using AI agents following Test-Driven Development (TDD) principles. This document provides guidelines for effective collaboration between developers and AI assistants.

## AI Agent Usage Principles

### 1. Task-Driven Development
- Use the numbered tasks in `/tasks/` directory as your development roadmap
- Each task is designed for incremental progress with AI assistance
- Follow the TDD approach: Test → Implement → Validate

### 2. Effective Prompting
- **Be Specific**: Reference exact task numbers and requirements
- **Provide Context**: Include relevant documentation and test cases
- **Request Tests First**: Always ask for tests before implementation
- **Validate Output**: Review and test all AI-generated code

### 3. Quality Assurance
- **Test Coverage**: Ensure all functions have corresponding tests
- **Code Review**: Manually review AI-generated code for logic and style
- **Integration Testing**: Verify components work together correctly
- **Performance**: Check that solutions meet performance requirements

## Recommended AI Agent Workflow

### Phase 1: Analysis & Planning
```
1. Review task requirements in /tasks/TASK-XXX-*.md
2. Examine related documentation in /docs/
3. Understand acceptance criteria and validation steps
4. Plan implementation approach with AI agent
```

### Phase 2: Test-First Development
```
1. Ask AI agent to write comprehensive tests first
2. Review test cases for completeness and correctness
3. Run tests to ensure they fail appropriately
4. Proceed to implementation only after tests are validated
```

### Phase 3: Implementation
```
1. Request minimal implementation to pass tests
2. Review code for Go best practices and clarity
3. Ensure error handling is appropriate
4. Verify integration with existing components
```

### Phase 4: Validation
```
1. Run all tests and ensure they pass
2. Test with golden test cases from /docs/test-cases.md
3. Verify acceptance criteria are met
4. Check performance and edge cases
```

## AI Agent Prompting Templates

### For Test Creation
```
"Create comprehensive tests for [TASK-XXX] following the test cases specified in the task document. Include edge cases and error scenarios. Use Go testing best practices."
```

### For Implementation
```
"Implement the minimal code needed to pass the tests for [TASK-XXX]. Follow Go conventions and ensure proper error handling. The implementation should integrate with the existing pipeline system."
```

### For Integration
```
"Help me integrate [component] with the existing pipeline. Ensure all tests pass and the integration follows the architecture described in /docs/analysis.md."
```

## Code Quality Standards

### Go Best Practices
- Follow standard Go naming conventions
- Use proper error handling with meaningful messages
- Write clear, self-documenting code
- Minimize dependencies and complexity

### Testing Standards
- Achieve >90% test coverage
- Include unit tests for all functions
- Add integration tests for pipeline components
- Use table-driven tests where appropriate

### Documentation Requirements
- Document all public functions and types
- Include usage examples in comments
- Update README.md with any architectural changes
- Maintain task completion status

## Common AI Agent Pitfalls to Avoid

1. **Over-Engineering**: Request minimal implementations that pass tests
2. **Missing Edge Cases**: Always ask for comprehensive test coverage
3. **Poor Error Handling**: Ensure all error paths are tested and handled
4. **Integration Issues**: Test components together, not just in isolation
5. **Performance Neglect**: Consider performance implications of AI suggestions

## Validation Checklist

Before completing each task:
- [ ] All tests pass (`go test ./...`)
- [ ] Code follows Go conventions
- [ ] Error handling is comprehensive
- [ ] Integration with pipeline works
- [ ] Performance is acceptable
- [ ] Documentation is updated
- [ ] Acceptance criteria are met

## Getting Help

When working with AI agents:
1. **Reference Documentation**: Always point to relevant docs and tasks
2. **Provide Examples**: Use golden test cases as examples
3. **Iterate Incrementally**: Make small changes and validate frequently
4. **Ask for Explanations**: Request explanations of complex implementations
5. **Validate Assumptions**: Double-check AI agent understanding of requirements

## Success Metrics

- All 10 tasks completed successfully
- 100% of golden test cases pass
- Code coverage >90%
- Performance benchmarks met
- Clean, maintainable codebase
- Comprehensive documentation