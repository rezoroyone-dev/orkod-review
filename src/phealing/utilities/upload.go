package utilities

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// UploadConfig defines the validation rules for a file upload category.
type UploadConfig struct {
	MaxSize        int64
	AllowedExts    map[string]bool
	AllowedMimes   map[string]bool
	ContentCheck   bool // whether to run magic-byte detection
}

// DetectMimeTypeFromContent reads the first 512 bytes of a file to detect
// MIME type using magic bytes. Moved here from handlers/document.go so it is
// reusable across upload handlers without a circular import.
func DetectMimeTypeFromContent(fileHeader *multipart.FileHeader) (string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", err
	}
	buffer = buffer[:n]

	return http.DetectContentType(buffer), nil
}

// ValidateUpload checks a single multipart file header against the supplied
// UploadConfig. It returns an error describing the first violation found.
//
// The checks are ordered from cheapest to most expensive: size, extension,
// declared MIME, then (optionally) magic-byte content detection.
func ValidateUpload(file *multipart.FileHeader, cfg UploadConfig) error {
	if file == nil {
		return fmt.Errorf("no file provided")
	}
	if file.Size <= 0 {
		return fmt.Errorf("file %q is empty", file.Filename)
	}
	if file.Size > cfg.MaxSize {
		return fmt.Errorf("file %q exceeds maximum size of %d bytes", file.Filename, cfg.MaxSize)
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		return fmt.Errorf("file %q has no extension", file.Filename)
	}
	if !cfg.AllowedExts[ext] {
		return fmt.Errorf("file type %s is not allowed", ext)
	}

	if len(cfg.AllowedMimes) > 0 {
		declared := strings.ToLower(file.Header.Get("Content-Type"))
		if declared != "" && !cfg.AllowedMimes[declared] {
			return fmt.Errorf("declared MIME type %s not allowed", declared)
		}
	}

	if cfg.ContentCheck {
		detected, err := DetectMimeTypeFromContent(file)
		if err != nil {
			return fmt.Errorf("failed to detect file type for %q: %v", file.Filename, err)
		}
		if detected != "" && !cfg.AllowedMimes[detected] {
			return fmt.Errorf("file content type %s not allowed for %q", detected, file.Filename)
		}
	}

	// Reject filenames that could escape the destination directory.
	name := filepath.Base(file.Filename)
	if name == "." || name == ".." || strings.Contains(name, string(os.PathSeparator)) {
		return fmt.Errorf("invalid filename: %q", file.Filename)
	}
	if strings.ContainsRune(name, 0) || strings.ContainsAny(name, "\x00-\x1f\x7f") {
		return fmt.Errorf("invalid filename: %q", file.Filename)
	}
	return nil
}

// SanitizeFilename strips directory components and control characters so the
// stored name is safe to concatenate with a server-controlled directory.
func SanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	if name == "" || name == "." || name == ".." {
		name = "upload"
	}
	return name
}