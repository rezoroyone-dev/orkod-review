package utilities

import (
	"errors"
	"mime/multipart"
	"testing"
)

// Sentinel errors used by the tests.
var (
	errSQL          = errors.New("pq: relation super_users does not exist")
	errDuplicateKey = errors.New("duplicate key value violates unique constraint")
	errNotFound     = errors.New("record not found")
	errConnection   = errors.New("connection refused")
)

// TestIsNotFound checks that IsNotFound correctly identifies record-not-found
// errors.
func TestIsNotFound(t *testing.T) {
	if !IsNotFound(errNotFound) {
		t.Error("expected IsNotFound to return true for errNotFound")
	}
	if IsNotFound(errSQL) {
		t.Error("expected IsNotFound to return false for errSQL")
	}
	if IsNotFound(nil) {
		t.Error("expected IsNotFound to return false for nil")
	}
}

// TestSanitizeFilename checks that SanitizeFilename strips directory
// components and control characters.
func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"normal.txt", "normal.txt"},
		{"../../../etc/passwd", "passwd"},
		{"file\x00name.txt", "filename.txt"},
		{"", "upload"},
		{".", "upload"},
		{"..", "upload"},
	}
	for _, tt := range tests {
		got := SanitizeFilename(tt.input)
		if got != tt.expected {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

// TestValidateUpload checks that ValidateUpload rejects invalid files.
func TestValidateUpload(t *testing.T) {
	cfg := UploadConfig{
		MaxSize: 1024,
		AllowedExts: map[string]bool{
			".txt": true,
		},
		AllowedMimes: map[string]bool{
			"text/plain": true,
		},
		ContentCheck: false,
	}

	// nil file
	if err := ValidateUpload(nil, cfg); err == nil {
		t.Error("expected error for nil file")
	}

	// empty file
	emptyFile := &multipart.FileHeader{Filename: "test.txt", Size: 0}
	if err := ValidateUpload(emptyFile, cfg); err == nil {
		t.Error("expected error for empty file")
	}

	// oversized file
	bigFile := &multipart.FileHeader{Filename: "test.txt", Size: 2048}
	if err := ValidateUpload(bigFile, cfg); err == nil {
		t.Error("expected error for oversized file")
	}

	// disallowed extension
	badExt := &multipart.FileHeader{Filename: "test.exe", Size: 100}
	if err := ValidateUpload(badExt, cfg); err == nil {
		t.Error("expected error for disallowed extension")
	}

	// valid file
	validFile := &multipart.FileHeader{
		Filename: "test.txt",
		Size:     100,
		Header:   make(map[string][]string),
	}
	validFile.Header["Content-Type"] = []string{"text/plain"}
	if err := ValidateUpload(validFile, cfg); err != nil {
		t.Errorf("expected no error for valid file, got %v", err)
	}
}