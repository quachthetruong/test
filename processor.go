package main

import (
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
)

type ExcelProcessor struct{}

type ProcessResult struct {
	Filename string
	Size     int64
	IsValid  bool
	Error    string
	Content  []byte
}

func NewExcelProcessor() *ExcelProcessor {
	return &ExcelProcessor{}
}

// ProcessFile works directly with multipart.FileHeader - no wrapper needed
func (p *ExcelProcessor) ProcessFile(fileHeader *multipart.FileHeader) (*ProcessResult, error) {
	result := &ProcessResult{
		Filename: fileHeader.Filename,
		Size:     fileHeader.Size,
	}

	// Validate file extension
	ext := filepath.Ext(fileHeader.Filename)
	if ext != ".xlsx" && ext != ".xls" {
		result.Error = "Invalid file extension. Only .xlsx and .xls files are supported"
		return result, fmt.Errorf("invalid file extension: %s", ext)
	}

	// Open the file
	file, err := fileHeader.Open()
	if err != nil {
		result.Error = fmt.Sprintf("Failed to open file: %v", err)
		return result, err
	}
	defer file.Close()

	// Read file content
	content, err := io.ReadAll(file)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to read file content: %v", err)
		return result, err
	}

	// Validate Excel file signature
	if !p.isValidExcelFile(content) {
		result.Error = "File does not appear to be a valid Excel file"
		return result, fmt.Errorf("invalid Excel file format")
	}

	result.IsValid = true
	result.Content = content
	
	return result, nil
}

func (p *ExcelProcessor) isValidExcelFile(content []byte) bool {
	if len(content) < 4 {
		return false
	}

	// Check for ZIP signature (XLSX files are ZIP archives)
	zipSignature := []byte{0x50, 0x4B, 0x03, 0x04}
	if len(content) >= 4 && string(content[:4]) == string(zipSignature) {
		return true
	}

	// Check for older Excel format (XLS) - starts with specific signature
	xlsSignature := []byte{0xD0, 0xCF, 0x11, 0xE0}
	if len(content) >= 4 && string(content[:4]) == string(xlsSignature) {
		return true
	}

	return false
}