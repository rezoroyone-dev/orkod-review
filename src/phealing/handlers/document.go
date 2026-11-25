package handlers

import (
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"

	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/models"
	"PranicServer/utilities"
)

// DeleteDocument ....
func DeleteDocument(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	id := c.Params("id")
	var document models.Document
	if err := db.Where("id = ?", id).First(&document).Error; err != nil {
		utilities.RespondDBError(c, err, fiber.StatusNotFound)
		return nil
	}

	filePath := document.Path
	// Try to remove the file, but don't fail hard if it's already gone
	if _, err := os.Stat(filePath); err != nil && os.IsNotExist(err) {
		// Try fallback to config.GetDataRoot() + filePath if filePath is relative
		root, err := config.GetDataRoot()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get data root: " + err.Error()})
		}
		fallbackPath := filepath.Join(root, filePath)
		if _, err := os.Stat(fallbackPath); err == nil {
			filePath = fallbackPath
		}
	}

	if _, err := os.Stat(filePath); err == nil {
		if err := os.Remove(filePath); err != nil {
			log.Debugf("Error removing file %s: %v", filePath, err)
		}
	} else {
		log.Debugf("File %s does not exist (absolute or relative), proceeding to delete DB record", filePath)
	}

	if err := db.Where("id = ?", id).Delete(&document).Error; err != nil {
		utilities.RespondDBError(c, err, fiber.StatusInternalServerError)
		return nil
	}

	return c.JSON(fiber.Map{"id #" + id: "deleted"})
}

// UploadDocuments uploads files to server, each file is stored under
// ./uploadedFiles/YEAR/MONTH/DAY/DocumentID
func UploadDocuments(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}

	formPersonID := c.FormValue("personID")
	if formPersonID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Client Error: Invalid personId value"})
	}
	var personID int
	var err error

	if personID, err = strconv.Atoi(formPersonID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Client Error: Invalid personID value %s", err)})
	}

	// Multipart form
	form, err := c.MultipartForm()
	if err != nil {
		logger.CatchJSONError(fiber.StatusBadRequest, c, err, "Error in populating MultipartForm")
		return nil
	}

	files := form.File["files"]
	root, err := config.GetDataRoot()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get data root: " + err.Error()})
	}
	parentDir := root + utilities.GetPathSeparator() + "uploadedFiles"

	// Validate file uploads
	const maxFileSize = 50 * 1024 * 1024 // 50 MB per file
	allowedExtensions := map[string]bool{
		".pdf": true, ".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
		".doc": true, ".docx": true, ".xls": true, ".xlsx": true, ".txt": true,
		".csv": true, ".bmp": true, ".tiff": true, ".webp": true,
	}
	// MIME type mapping for extension validation (defense in depth)
	allowedMimeTypes := map[string]bool{
		"application/pdf": true,
		"image/jpeg":      true, "image/png": true, "image/gif": true,
		"image/bmp": true, "image/tiff": true, "image/webp": true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/vnd.ms-excel": true,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
		"text/plain": true, "text/csv": true,
	}

	for _, file := range files {
		if file.Size > maxFileSize {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("File %s exceeds maximum size of 50MB", file.Filename)})
		}
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if !allowedExtensions[ext] {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("File type %s is not allowed", ext)})
		}
		// Verify MIME type matches extension (defense in depth)
		mimeType := mime.TypeByExtension(ext)
		if mimeType != "" && !allowedMimeTypes[mimeType] {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("MIME type %s not allowed for extension %s", mimeType, ext)})
		}
		// Content-based MIME type detection using magic bytes (defense in depth)
		detectedMimeType, err := utilities.DetectMimeTypeFromContent(file)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Failed to detect file type for %s: %v", file.Filename, err)})
		}
		if !allowedMimeTypes[detectedMimeType] {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("File content type %s not allowed for %s", detectedMimeType, file.Filename)})
		}
	}

	for _, file := range files {
		if file.Filename == "" {
			continue
		}
		// Sanitize filename: prevent path traversal
		filename := filepath.Base(file.Filename)
		if filename == "." || filename == ".." || strings.Contains(filename, string(os.PathSeparator)) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Invalid filename: %s", file.Filename)})
		}
		// Additional safety: reject filenames with null bytes or control characters
		if strings.ContainsRune(filename, 0) || strings.ContainsAny(filename, "\x00-\x1f\x7f") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Invalid filename: %s", file.Filename)})
		}

		serverFullFileName, err := utilities.GenerateNextUniqueFileName(parentDir, c)
		if err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Unable to generate unique file name "+parentDir)
			return nil
		}

		doc := models.Document{FileName: filename, Path: serverFullFileName, PersonID: uint32(personID)}

		if err := db.Save(&doc).Error; err != nil {
			log.Debug(err)
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to store Document information in Database")
			return nil
		}
		if err := c.SaveFile(file, serverFullFileName); err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error during storing files to server file system")
			return nil
		}
	}
	if len(files) > 0 {
		return c.JSON(fiber.Map{"message": fmt.Sprintf("Uploaded successfully %d files with PersonID=%d", len(files), personID)})
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Client Error: Nothing was uploaded!!!"})
	}
}

// GetDocument ....
func GetDocument(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	id := c.Params("id")
	var document models.Document
	if err := db.Where("id = ?", id).First(&document).Error; err != nil {
		utilities.RespondDBError(c, err, fiber.StatusNotFound)
		return nil
	}

	document.Path = utilities.GetPathWithoutLeadingDots(document.Path)
	return c.JSON(document)
}

// GetDocumentsByPersonID Gets all Documents for a specific user .....
func GetDocumentsByPersonID(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	personID := c.Params("personID")
	var documents []models.Document
	if err := db.Where("person_id = ?", personID).Find(&documents).Error; err != nil {
		utilities.RespondDBError(c, err, fiber.StatusNotFound)
		return nil
	} else {
		removePathLeadingDots(documents)
		return c.JSON(documents)
	}
}

// GetDocuments Gets All Documents .....
func GetDocuments(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var documents []models.Document
	if err := db.Find(&documents).Error; err != nil {
		utilities.RespondDBError(c, err, fiber.StatusInternalServerError)
		return nil
	} else {
		removePathLeadingDots(documents)
		return c.JSON(documents)
	}
}

// removePathLeadingDots cleans up the path by removing leading dots, remove Leading Dots From Docs Paths
func removePathLeadingDots(docs []models.Document) {
	for i := 0; i < len(docs); i++ {
		docs[i].Path = utilities.GetPathWithoutLeadingDots(docs[i].Path)
	}
}
