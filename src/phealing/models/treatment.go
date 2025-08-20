package models

import (
	"PranicServer/database"
	"log"
	"strconv"

	"time"

	"github.com/gofiber/fiber/v2"
)

// Treatment is the database table
type Treatment struct {
	// gorm.Model
	ID         uint32    `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	PersonID   uint32    `json:"personID" gorm:"column:person_id"`
	HealerID   uint32    `json:"healerID" gorm:"column:healer_id;required;Not Null"`
	Nature     uint32    `json:"nature" gorm:"required;Not Null"` // treatment nature de soin, description
	Diagnostic uint32    `json:"diagnostic" gorm:"required;Not Null"`
	Status     string    `json:"status" gorm:"required;Not Null"` // closed open inprogress
	Comment    string    `json:"comment"`
	StartDate  time.Time `json:"startDate,string" gorm:"column:start_date;required;Not Null"`
	StartTime  string    `json:"startTime" gorm:"column:start_time;required;Not Null"`
	TotalCost  float32   `json:"totalCost" gorm:"column:total_cost;required;Not Null"`
	Payed      float32   `json:"payed" gorm:"required;Not Null"`
	Mode       string    `json:"mode"`
}

// CreateTreatment ....
func CreateTreatment(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var treatment Treatment

	if err := c.BodyParser(&treatment); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing Treatment: " + err.Error()})
	}

	if creationError := db.Create(&treatment).Error; creationError != nil {
		log.Println(creationError)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "error storing a Treatment in Database: " + creationError.Error()})
	}
	return c.JSON(treatment)
}

// GetTreatments for a specific user id
func GetTreatments(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}

	personID := c.Params("id")
	status := c.Params("status")
	var treatments []Treatment
	if err := db.Where("person_id = ? AND UPPER(status) LIKE UPPER(?)", personID, status).Find(&treatments).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	} else {
		return c.JSON(treatments)
	}
}

// GetTreatment .....
func GetTreatment(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var treatment Treatment

	if err := db.Find(&treatment).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	} else {
		return c.JSON(treatment)
	}

}

// DeleteTreatment delets a Treatment given its id
func DeleteTreatment(c *fiber.Ctx) error {
	var strID = c.Params("id")
	if len(strID) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id value is empty"})
	}

	id, err := strconv.ParseUint(strID, 10, 32)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing string id value to uint32" + err.Error()})
	}

	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var treatment Treatment
	if err := db.Where("id = ?", id).First(&treatment).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	if err := db.Delete(&treatment).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(id)

}

// UpdateTreatment ... updates a Treatment
func UpdateTreatment(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var treatment Treatment

	if err := c.BodyParser(&treatment); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing Treatment: " + err.Error()})
	}

	if err := db.Save(&treatment).Error; err != nil {
		log.Println("Error updating a Treatment in Database: ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error updating a Treatment in Database: " + err.Error()})
	}
	return c.JSON(treatment)
}
