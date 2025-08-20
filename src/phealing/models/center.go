package models

import (
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/utilities"
	"fmt"
	"log"
	"mime/multipart"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Center is the database table
type Center struct {
	//gorm.Model
	ID          int        `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	ManagerName string     `json:"managerName" gorm:"column:manager_name"`
	Name        string     `json:"name" gorm:"column:name;unique_index:uq_CenterName;not null"`
	Phone       string     `json:"phone" gorm:"column:phone;not null"`
	Email       string     `json:"email"`
	Address     string     `json:"address"`
	City        string     `json:"city"`
	Photo       string     `json:"photo" gorm:"column:photo"`
	Schedules   []Schedule `json:"schedules" gorm:"column:schedules;foreignkey:CenterID;association_foreignkey:ID"`
}

// TableName sets the table name
func (Center) TableName() string {
	return "centers"
}

// DeleteCenter ....
func DeleteCenter(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	id := c.Params("id")
	var center Center
	err := db.Where("id = ?", id).First(&center).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	err = db.Unscoped().Delete(center).Error
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "SQL error,Failed to delete healer as it has other related entries in other tables"})
	}
	return c.JSON(fiber.Map{"id #" + id: "deleted"})
}

// SaveCenter ....
func SaveCenter(c *fiber.Ctx) error {
	var err error
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var centerID int

	id := c.FormValue("id")
	if id == "" {
		id = "-1"
	}

	if centerID, err = strconv.Atoi(id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": fmt.Sprintf("Client Error: Invalid center id value %s", err)})
	}

	name := c.FormValue("name")
	city := c.FormValue("city")
	managerName := c.FormValue("managerName")
	phone := c.FormValue("phone")
	email := c.FormValue("email")
	address := c.FormValue("address")
	photo := c.FormValue("photo")

	// using transaction to make sure database info and file system photo storage are all ok
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error occurred while saving center information, transaction rolled back"})
		}
	}()

	if err := tx.Error; err != nil {
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error starting database transaction for storing Center information")
		return nil
	}

	// Multipart form
	form, err := c.MultipartForm()
	if err != nil {
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to get form data")
		return nil
	}
	files := form.File["files"]
	var serverFullFileName string = ""
	var photoFile *multipart.FileHeader

	if files != nil && len(files) > 0 {
		photoFile = files[0]
		parentDir := config.GetDataRoot() + utilities.GetPathSeparator() + "public/images"

		if photoFile.Filename == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid image file name"})
		}

		serverFullFileName, err = utilities.GenerateNextUniqueFileName(parentDir, c)
		if err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Unable to generate unique file name "+parentDir)
			return nil
		}
	}

	var center Center

	if centerID <= 0 {
		center = Center{Name: name, City: city, ManagerName: managerName, Phone: phone, Email: email, Address: address, Photo: serverFullFileName}
		if err := tx.Create(&center).Error; err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to store Center information in Database")
			return nil
		}
	} else {
		center = Center{ID: centerID, Name: name, City: city, ManagerName: managerName, Phone: phone, Email: email, Address: address, Photo: serverFullFileName}
		if serverFullFileName == "" {
			center.Photo = photo
			if err := tx.Model(&center).Omit("id", "photo").Updates(map[string]interface{}{"name": name, "city": city, "manager_name": managerName, "phone": phone, "email": email, "address": address}).Error; err != nil {
				logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to store Center information in Database")
				return nil
			}
		} else {
			if err := tx.Save(&center).Error; err != nil {
				logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Failed to store Center information in Database")
				return nil
			}
		}
	}

	if files != nil && len(files) > 0 {
		if err := c.SaveFile(photoFile, serverFullFileName); err != nil {
			logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error during storing files to server file system")
			return nil
		}
	}
	if err := tx.Commit().Error; err != nil {
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error saving center info in Database")
		tx.Rollback()
		return nil
	}

	return c.JSON(center)
}

// GetCenter ...
func GetCenter(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not acess database, please try again later"})
	}
	id := c.Params("id")
	var center Center
	if err := db.Where("id = ?", id).First(&center).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(center)
}

// GetAllCenters collects all centers in database
func GetAllCenters(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not acess database, please try again later"})
	}
	var centers []Center
	if err := db.Find(&centers).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(centers)
}
