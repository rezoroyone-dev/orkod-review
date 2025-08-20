package models

import (
	"PranicServer/auth"
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/utilities"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jinzhu/gorm"
)

var parentDir string
var pathSep string = utilities.GetPathSeparator()

// Meditation is the database table
type Meditation struct {
	//gorm.Model
	ID        int        `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	Name      string     `json:"name" gorm:"column:name;unique_index:uq_meditation_name;not null"`
	Path      string     `json:"path" gorm:"column:path;unique_index:uq_meditation_path"`
	MedType   int        `json:"medType" gorm:"column:med_type;default:0"` // can be 0 => LINK or 1 => FILE
	Comment   string     `json:"comment"`
	Schedules []Schedule `json:"schedules" gorm:"many2many:schedules_meditations"`
}

//TableName sets the table name
func (Meditation) TableName() string {
	return "meditations"
}

func init() {
	parentDir = config.GetDataRoot()

}

// DeleteMeditation ....
func DeleteMeditation(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	id := c.Params("id")
	var meditation Meditation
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

	id := c.FormValue("id")
	if id == "" {
		id = "-1"
	}

	if meditationID, err = strconv.Atoi(id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Client Error: Invalid meditation id value %s", err)})
	}

	name := c.FormValue("name")
	path := c.FormValue("path")
	medTypeString := c.FormValue("medType")
	comment := c.FormValue("comment")

	if medTypeString == "" {
		medTypeString = "0"
	}

	var medType int = 0

	if medType, err = strconv.Atoi(medTypeString); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Client Error: Invalid meditation type value %s", err)})
	}

	// Multipart form
	form, err := c.MultipartForm()
	if err != nil {
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to get form data")
		return nil
	}

	files := form.File["files"]
	var serverFullFileName string = ""
	var meditationFile *multipart.FileHeader

	var formHasFile bool = (files != nil && len(files) > 0)

	if formHasFile {
		meditationFile = files[0]
	}

	var meditation Meditation
	meditation = Meditation{Name: name, MedType: medType, Path: path, Comment: comment}

	parentDir := config.GetDataRoot() + utilities.GetPathSeparator() + "mediaFiles"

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

	if meditationID <= 0 { //New meditation, so we will create it
		if medType == 0 { // LINK
			saveLink(&meditation, c, tx)
		} else if medType == 1 { // FILE
			if !formHasFile {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "No file received from client"})
			}

			meditation.Path = serverFullFileName
			if err := tx.Create(&meditation).Error; err != nil {
				logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to store Meditation Link information in Database")
				return nil
			}
			saveFile(meditationFile, serverFullFileName, c, tx)
		} else {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "UnKnown meditation type"})
		}
	}
	return c.JSON(meditation)
}

// Saves the file to server OS file system
func saveFile(meditationFile *multipart.FileHeader, serverFullFileName string, c *fiber.Ctx, tx *gorm.DB) {
	if err := c.SaveFile(meditationFile, serverFullFileName); err != nil {
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error during storing files to server file system")
	}
}

func saveLink(meditation *Meditation, c *fiber.Ctx, tx *gorm.DB) {
	if strings.TrimSpace(meditation.Path) == "" { // empty links are not allowed here
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Empty links are not allowed"})
		return
	}
	if meditation.ID > 0 { // exisitng so update/save it
		if err := tx.Save(&meditation).Error; err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to store Meditation Link information in Database")
		}
	} else { // new so create it
		if err := tx.Create(&meditation).Error; err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to store Meditation Link information in Database")
		}
	}
}

// ServeMultimediaFiles .... . . .
func ServeMultimediaFiles(c *fiber.Ctx) error {
	//Checking the session authorization cookie
	cookie := c.Cookies("Authorization")
	if cookie == "" {
		cookie = "NotSet"
	}

	isOK, _, err := auth.IsValidAuthentication(cookie)
	if err != nil || !isOK {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}
	path := c.Params("*")
	var pathPrefix = parentDir + pathSep + "mediaFiles"
	if !strings.HasPrefix(path, pathPrefix) {
		path = pathPrefix + pathSep + path
	}

	return c.SendFile(path)
}

// CreateDefaultMeditations generates and insert default meditations data into database
func CreateDefaultMeditations() error {
	var err error
	db := database.GetConnection()
	if db == nil {
		return errors.New("Can not connect to Database")
	}

	var count int64
	err = db.Model(&Meditation{}).Count(&count).Error
	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	meditations := []Meditation{
		{Name: "Twin hearts meditation", MedType: 0, Path: "https://youtu.be/unetHhb9qp8", Comment: "Les Coeurs Jumeaux se rapportent au chakra du coeur qui est le centre du coeur émotionnel et au chakra de la couronne qui est le centre du coeur divin"},
	}

	for index := range meditations {
		err := db.Save(&meditations[index]).Error
		if err != nil {
			return err
		}
	}

	return nil
}

// GetMeditation ...
func GetMeditation(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not acess database, please try again later"})
	}
	id := c.Params("id")
	var meditation Meditation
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
	var meditations []Meditation
	if err := db.Find(&meditations).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(meditations)
}
