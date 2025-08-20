package models

import (
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/utilities"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Document is the database table
type Document struct {
	// gorm.Model
	ID        uint32    `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	FileName  string    `json:"fileName" gorm:"column:file_name"`
	PersonID  uint32    `json:"personID" gorm:"column:person_id;required;Not Null"`
	Path      string    `json:"path"` // file relative path on server
	CreatedOn time.Time `json:"createdOn,string" gorm:"column:created_on;DEFAULT:current_timestamp"`
}

// DeleteDocument ....
func DeleteDocument(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	id := c.Params("id")
	var document Document
	if err := db.Where("id = ?", id).First(&document).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	filePath := document.Path
	db.Where("id = ?", id).Delete(&document)
	if err := os.Remove(filePath); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("Error occured: File %s was not found in server \r\n %s", document.FileName, err.Error())})
	}
	return c.JSON(fiber.Map{"id #" + id: "deleted"})
}

// UploadDocuments uploads files to server, each file is stored under
// ./uploadedFiles/YEAR/MONTH/DAY/DocumentID
func UploadDocuments(c *fiber.Ctx) error {
	db := database.GetConnection()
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
	parentDir := config.GetDataRoot() + utilities.GetPathSeparator() + "uploadedFiles"

	for _, file := range files {
		if file.Filename == "" {
			continue
		}
		filename := filepath.Base(file.Filename)

		serverFullFileName, err := utilities.GenerateNextUniqueFileName(parentDir, c)
		if err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Unable to generate unique file name "+parentDir)
			return nil
		}

		doc := Document{FileName: filename, Path: serverFullFileName, PersonID: uint32(personID)}

		if err := db.Save(&doc).Error; err != nil {
			log.Println(err)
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
func GetDocument(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	id := c.Params("id")
	var document Document
	if err := db.Where("id = ?", id).First(&document).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	document.Path = utilities.GetPathWithoutLeadingDots(document.Path)
	return c.JSON(document)
}

// GetDocumentsByPersonID Gets all Documents for a specific user .....
func GetDocumentsByPersonID(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	personID := c.Params("personID")
	var documents []Document
	if err := db.Where("person_id = ?", personID).Find(&documents).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	} else {
		removePathLeadingDots(documents)
		return c.JSON(documents)
	}
}

// GetDocuments Gets All Documents .....
func GetDocuments(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var documents []Document
	if err := db.Find(&documents).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	} else {
		removePathLeadingDots(documents)
		return c.JSON(documents)
	}
}

// removePathLeadingDots cleans up the path by removing leading dots, remove Leading Dots From Docs Paths
func removePathLeadingDots(docs []Document) {
	for i := 0; i < len(docs); i++ {
		docs[i].Path = utilities.GetPathWithoutLeadingDots(docs[i].Path)
	}
}
