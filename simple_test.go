package main

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSimple(t *testing.T) {
	// Create FileHeader with Excel content
	content := []byte{0x50, 0x4B, 0x03, 0x04} // XLSX signature
	fh := CreateFileHeader("test.xlsx", content)

	// Test Open() works
	file, err := fh.Open()
	require.NoError(t, err)
	defer file.Close()

	data, err := io.ReadAll(file)
	require.NoError(t, err)
	assert.Equal(t, content, data)

	// Test with processor - no wrapper needed!
	processor := NewExcelProcessor()
	result, err := processor.ProcessFile(fh)
	require.NoError(t, err)
	assert.True(t, result.IsValid)
}