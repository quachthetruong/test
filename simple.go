package main

import (
	"bytes"
	"mime/multipart"
)

// CreateFileHeader creates a multipart.FileHeader with content in memory
func CreateFileHeader(filename string, content []byte) *multipart.FileHeader {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", filename)
	part.Write(content)
	writer.Close()
	
	reader := multipart.NewReader(body, writer.Boundary())
	form, _ := reader.ReadForm(1 << 20) // 1MB limit
	defer form.RemoveAll()
	
	return form.File["file"][0]
}