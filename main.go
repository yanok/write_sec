package main

import (
	"debug/elf"
	"encoding/hex"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 || len(os.Args) > 4 {
		fmt.Fprintf(os.Stderr, "Usage: %s <elf-file> <section-name> [hex-value]\n", os.Args[0])
		os.Exit(1)
	}

	elfFile := os.Args[1]
	sectionName := os.Args[2]
	var hexValue string
	if len(os.Args) == 4 {
		hexValue = os.Args[3]
	}

	if err := writeSec(elfFile, sectionName, hexValue); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func writeSec(elfFile, sectionName, hexValue string) error {
	// Parse the ELF file to get section metadata
	ef, err := elf.Open(elfFile)
	if err != nil {
		return fmt.Errorf("failed to open ELF file: %w", err)
	}
	defer ef.Close()

	// Find the section by name
	section := ef.Section(sectionName)
	if section == nil {
		return fmt.Errorf("section '%s' not found in ELF file", sectionName)
	}

	// Get section offset and size
	offset := section.Offset
	size := section.Size

	// Prepare the data to write
	var data []byte
	if hexValue != "" {
		// Decode hex string
		data, err = hex.DecodeString(hexValue)
		if err != nil {
			return fmt.Errorf("failed to decode hex value: %w", err)
		}

		// Check if the value fits in the section
		if uint64(len(data)) > size {
			return fmt.Errorf("value size (%d bytes) exceeds section size (%d bytes)", len(data), size)
		}

		// Pad with zeros to fill the section
		if uint64(len(data)) < size {
			padding := make([]byte, size-uint64(len(data)))
			data = append(data, padding...)
		}
	} else {
		// No hex value provided, zero out the section
		data = make([]byte, size)
	}

	// Open the file for writing at the section offset
	file, err := os.OpenFile(elfFile, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("failed to open ELF file for writing: %w", err)
	}
	defer file.Close()

	// Seek to the section offset
	_, err = file.Seek(int64(offset), 0)
	if err != nil {
		return fmt.Errorf("failed to seek to section offset: %w", err)
	}

	// Write only the section data
	_, err = file.Write(data)
	if err != nil {
		return fmt.Errorf("failed to write section data: %w", err)
	}

	return nil
}
