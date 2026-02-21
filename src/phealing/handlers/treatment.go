package handlers

import (
	"PranicServer/database"
	"PranicServer/models"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// CreateTreatment ....
func CreateTreatment(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var treatment models.Treatment

	if err := c.Bind().Body(&treatment); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing Treatment: " + err.Error()})
	}

	if creationError := db.Create(&treatment).Error; creationError != nil {
		log.Println(creationError)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "error storing a Treatment in Database: " + creationError.Error()})
	}

	if len(treatment.Healers) > 0 {
		db.Model(&treatment).Association("Healers").Append(treatment.Healers)
	}

	// Reload treatment with healers and their person data
	if err := db.Preload("Healers.Person").Where("id = ?", treatment.ID).First(&treatment).Error; err != nil {
		log.Println("Error preloading healers:", err)
		// Continue anyway - at least the treatment was created
	}

	return c.JSON(treatment)
}

// GetTreatments for a specific user id
func GetTreatments(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}

	personID := c.Params("id")
	status := c.Params("status")
	var treatments []models.Treatment
	if err := db.Preload("Healers.Person").Where("person_id = ? AND UPPER(status) LIKE UPPER(?)", personID, status).Find(&treatments).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	} else {
		return c.JSON(treatments)
	}
}

// GetTreatment .....
func GetTreatment(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}

	strID := c.Params("id")
	if len(strID) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id value is empty"})
	}
	id, err := strconv.ParseUint(strID, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing id: " + err.Error()})
	}

	var treatment models.Treatment
	if err := db.Preload("Healers.Person").Where("id = ?", id).First(&treatment).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(treatment)
}

// DeleteTreatment delets a Treatment given its id
func DeleteTreatment(c fiber.Ctx) error {
	var strID = c.Params("id")
	if len(strID) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id value is empty"})
	}

	id, err := strconv.ParseUint(strID, 10, 32)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing string id value to uint32" + err.Error()})
	}

	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var treatment models.Treatment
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
func UpdateTreatment(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var treatment models.Treatment

	if err := c.Bind().Body(&treatment); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing Treatment: " + err.Error()})
	}

	tx := db.Begin()
	var dbTreatment models.Treatment
	if err := tx.Preload("Healers.Person").Where("id = ?", treatment.ID).First(&dbTreatment).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Treatment not found"})
	}

	if err := tx.Model(&dbTreatment).Association("Healers").Replace(treatment.Healers); err != nil {
		tx.Rollback()
		log.Println("Error updating healers for Treatment: ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error updating healers for Treatment: " + err.Error()})
	}

	if err := tx.Save(&treatment).Error; err != nil {
		tx.Rollback()
		log.Println("Error updating a Treatment in Database: ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error updating a Treatment in Database: " + err.Error()})
	}
	tx.Commit()

	// Reload treatment with healers and their person data for the response
	if err := db.Preload("Healers.Person").Where("id = ?", treatment.ID).First(&treatment).Error; err != nil {
		log.Println("Error preloading healers after update:", err)
	}

	return c.JSON(treatment)
}
