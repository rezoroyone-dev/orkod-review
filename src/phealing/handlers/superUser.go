package handlers

import (
	"PranicServer/database"
	"PranicServer/models"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// DeleteSuperUser ....
func DeleteSuperUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not acess database, please try again later",
		})
	}
	id := c.Params("id")
	var superUser models.SuperUser
	d := db.Where("id = ?", id).Delete(&superUser)
	fmt.Println(d)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"id #": id, "status": "deleted"})
}

// UpdateSuperUser ....
func UpdateSuperUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}
	var superUser models.SuperUser
	id := c.Params("id")

	if err := db.Where("id = ?", id).First(&superUser).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := c.BodyParser(&superUser); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Unable to bind incoming user information: " + err.Error(),
		})
	}

	// Generate "hash" to store from user password
	hash, err := bcrypt.GenerateFromPassword([]byte(superUser.PassWord), bcrypt.DefaultCost)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Failed to create a secured password",
		})
	}

	superUser.PassWord = string(hash)

	err = db.Save(&superUser).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// setting a blank password as client already knows the password
	superUser.PassWord = ""
	return c.JSON(superUser)
}

// CreateSuperUser ....
func CreateSuperUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not acess database, please try again later",
		})
	}
	var superUser models.SuperUser

	if err := c.BodyParser(&superUser); err != nil {
		log.Println(err)
		fmt.Println("error parsing superUser data: ", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ERROR: parsing superUser data:" + err.Error(),
		})
	}

	if creationError := db.Create(&superUser).Error; creationError != nil {
		log.Println(creationError)
		fmt.Println("error storing superUser data in Database: ", creationError)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: storing superUser data in Database:" + creationError.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(superUser)
}

// GetSuperUser ... get superUser by ID as a POST request parameter
func GetSuperUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not acess database, please try again later",
		})
	}
	id := c.Params("id")
	var superUser models.SuperUser
	if err := db.Where("id = ?", id).First(&superUser).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(superUser)
}

// GetSuperUsers collects all super users
func GetSuperUsers(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not acess database, please try again later",
		})
	}
	var superUsers []models.SuperUser
	if err := db.Find(&superUsers).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(superUsers)
}
