# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`write_sec` is a command-line tool written in Go for modifying sections within ELF (Executable and Linkable Format) binary files. The tool loads an ELF file, locates a specified section by name, and either zeroes it out or writes a provided hexadecimal value to it.

## Specification

The full specification is in `spec/write_spec.md`. Key requirements:

- **Arguments**: ELF file path, section name, optional hex value (as hex string)
- **Behavior**:
  - Verify the specified section exists in the ELF file
  - If hex value provided: write to section start, zero-fill remainder
  - If no hex value: zero out entire section
  - Fail if provided value exceeds section size
- **Output**: Modified ELF file written in-place

## Build Commands

```bash
# Build the binary
go build -o write_sec

# Run tests
go test ./...

# Run a specific test
go test -run TestFunctionName

# Run with verbose output
go test -v ./...
```

## Implementation Architecture

### Go Standard Library Usage
- Use `debug/elf` package for parsing ELF files
- Note: `debug/elf` is read-only, so manual binary manipulation is required for writing

### Core Implementation Strategy
1. **Parse**: Use `elf.Open()` to read and validate the ELF file
2. **Locate Section**: Use `file.Section(name)` to find the target section
3. **Modify**: Read original file, modify bytes at section offset, write back
4. **Key Challenge**: Must manually calculate section offset in file and modify raw bytes

### Section Modification Approach
- Read the entire ELF file into memory as `[]byte`
- Parse with `debug/elf` to get section metadata (offset, size)
- Modify the byte slice at the section's file offset
- Write modified bytes back to disk

### Hex String Parsing
- Use `encoding/hex.DecodeString()` to convert hex string to bytes
- Validate length against section size before writing
