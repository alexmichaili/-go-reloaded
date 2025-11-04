# Go-Reloaded Usage Guide

## Quick Start

### Prerequisites
- Go 1.19 or later installed
- Terminal/Command line access

### Installation & Running

1. **Clone/Download the project**
```bash
git clone <repository-url>
cd go-reloaded
```

2. **Run the program**
```bash
go run main.go input.txt output.txt
```

### Usage Examples

**Basic usage:**
```bash
go run main.go sample.txt result.txt
```

**Test with provided examples:**
```bash
go run main.go testdata/sample1.txt output1.txt
go run main.go testdata/comprehensive.txt final_output.txt
```

### Input File Format
Create a text file with transformations:
```
it (cap) was the best of times, it was the worst of times (up)
Simply add 42 (hex) and 10 (bin) numbers
There is a apple on a table
Hello world ! How are you ?
He said ' I am great ' with pride
```

### Supported Transformations
- **(up)** - Convert to UPPERCASE
- **(low)** - Convert to lowercase  
- **(cap)** - Capitalize first letter
- **(hex)** - Convert hexadecimal to decimal
- **(bin)** - Convert binary to decimal
- **(oct)** - Convert octal to decimal
- **a/an** - Automatic article correction
- **Punctuation** - Fix spacing around punctuation
- **Quotes** - Remove internal spaces in quotes

### Testing
```bash
# Run all tests
go test ./...

# Run specific module tests
go test ./internal/transformers -v

# Run benchmarks
go test ./internal/processor -bench=.
```

### Build Executable
```bash
go build -o go-reloaded main.go
./go-reloaded input.txt output.txt
```