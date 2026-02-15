package handlers

import (
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/models"
	"PranicServer/utilities"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jinzhu/gorm"
)

// DeleteMeditation ....
func DeleteMeditation(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "error: can not access database, please try again later"})
	}
	id := c.Params("id")
	var meditation models.Meditation
	err := db.Where("id = ?", id).First(&meditation).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	err = db.Unscoped().Delete(meditation).Error
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "SQL error,Failed to delete meditation as it has other related entries in other tables"})
	}
	return c.JSON(fiber.Map{"id #" + id: "deleted"})
}

// SaveMeditation ....
func SaveMeditation(c *fiber.Ctx) error {
	var err error
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var meditationID int
	var name, path, comment string
	var medType int = 0

	// Try multipart first
	form, err := c.MultipartForm()
	var formHasFile bool = false
	var meditationFile *multipart.FileHeader

	if err == nil {
		id := c.FormValue("id")
		if id == "" {
			id = "-1"
		}
		meditationID, _ = strconv.Atoi(id)
		name = c.FormValue("name")
		path = c.FormValue("path")
		comment = c.FormValue("comment")
		medTypeStr := c.FormValue("medType")
		if medTypeStr != "" {
			medType, _ = strconv.Atoi(medTypeStr)
		}

		files := form.File["files"]
		if len(files) > 0 {
			formHasFile = true
			meditationFile = files[0]
		}
	} else {
		// Fallback to JSON
		var jsonMed models.Meditation
		if err := c.BodyParser(&jsonMed); err == nil {
			meditationID = int(jsonMed.ID)
			name = jsonMed.Name
			path = jsonMed.Path
			comment = jsonMed.Comment
			medType = jsonMed.MedType
		}
	}

	var meditation models.Meditation = models.Meditation{ID: meditationID, Name: name, MedType: medType, Path: path, Comment: comment}
	parentDir := config.GetDataRoot() + utilities.GetPathSeparator() + "mediaFiles"
	var serverFullFileName string = ""

	if formHasFile {
		if meditationFile.Filename == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid meditation file name"})
		}

		serverFullFileName, err = utilities.GenerateNextUniqueFileName(parentDir, c)
		if err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Unable to generate unique file name "+parentDir)
			return nil
		}

		extension := filepath.Ext(meditationFile.Filename)
		serverFullFileName += extension
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error occurred while saving meditation information, transaction rolled back"})
		}
	}()

	if err := tx.Error; err != nil {
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error starting database transaction for storing Meditation information")
		return nil
	}

	if meditation.ID <= 0 || medType == 0 { // New or Link type
		switch medType {
		case 0: // LINK
			if err := saveLink(&meditation, c, tx); err != nil {
				tx.Rollback()
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
			}
		case 1: // FILE
			if !formHasFile {
				tx.Rollback()
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "No file received from client"})
			}

			meditation.Path = serverFullFileName
			if err := tx.Create(&meditation).Error; err != nil {
				tx.Rollback()
				logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to store Meditation Link information in Database")
				return nil
			}
			saveFile(meditationFile, serverFullFileName, c)
		default:
			tx.Rollback()
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "UnKnown meditation type"})
		}
	} else {
		// Update existing
		if err := tx.Save(&meditation).Error; err != nil {
			tx.Rollback()
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to update Meditation information in Database")
			return nil
		}
	}

	if err := tx.Commit().Error; err != nil {
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error saving meditation info in Database")
		tx.Rollback()
		return nil
	}

	return c.JSON(meditation)
}

// Saves the file to server OS file system
func saveFile(meditationFile *multipart.FileHeader, serverFullFileName string, c *fiber.Ctx) {
	if err := c.SaveFile(meditationFile, serverFullFileName); err != nil {
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error during storing files to server file system")
	}
}

func saveLink(meditation *models.Meditation, c *fiber.Ctx, tx *gorm.DB) error {
	if strings.TrimSpace(meditation.Path) == "" { // empty links are not allowed here
		return fmt.Errorf("Empty links are not allowed")
	}
	if meditation.ID > 0 { // exisitng so update/save it
		if err := tx.Save(&meditation).Error; err != nil {
			return err
		}
	} else { // new so create it
		if err := tx.Create(&meditation).Error; err != nil {
			return err
		}
	}
	return nil
}

// ServeMultimediaFiles .... . . .
func ServeMultimediaFiles(c *fiber.Ctx) error {
	path := c.Params("*")
	parentDir := config.GetDataRoot()
	pathSep := utilities.GetPathSeparator()
	var pathPrefix = parentDir + pathSep + "mediaFiles"
	if !strings.HasPrefix(path, pathPrefix) {
		path = pathPrefix + pathSep + path
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "File not found"})
	}

	return c.SendFile(path)
}

// GetMeditation ...
func GetMeditation(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "error: can not access database, please try again later"})
	}
	id := c.Params("id")
	var meditation models.Meditation
	if err := db.Where("id = ?", id).First(&meditation).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(meditation)
}

// GetAllMeditations collects all meditations in database
func GetAllMeditations(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not acess database, please try again later"})
	}
	var meditations []models.Meditation
	if err := db.Find(&meditations).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(meditations)
}
