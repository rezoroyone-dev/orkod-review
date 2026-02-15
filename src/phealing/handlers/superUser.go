package handlers

import (
	"PranicServer/database"
	"PranicServer/models"
	"PranicServer/utilities"
	"fmt"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// GetMe returns current authenticated user profile
func GetMe(c *fiber.Ctx) error {
	db := database.GetConnection()
	user := c.Locals("user").(*models.SuperUser)
	
	var superUser models.SuperUser
	db.Preload("Roles.Permissions").Preload("Person").Where("id = ?", user.ID).First(&superUser)
	
	// Check if this person is also a healer
	var healer models.Healer
	healerID := uint32(0)
	if superUser.PersonID > 0 {
		if err := db.Where("person_id = ?", superUser.PersonID).First(&healer).Error; err == nil {
			healerID = healer.ID
		}
	}

	superUser.FirstName = superUser.Person.FirstName
	superUser.LastName = superUser.Person.LastName
	if len(superUser.Roles) > 0 {
		superUser.Role = superUser.Roles[0]
	}

	return c.JSON(fiber.Map{
		"user":     superUser,
		"healerID": healerID,
	})
}

// DeleteUser ....
func DeleteUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not acess database, please try again later",
		})
	}
	id := c.Params("id")
	var user models.SuperUser
	
	db.Where("id = ?", id).First(&user)
	
	// Delete associations first
	db.Model(&user).Association("Roles").Clear()
	
	d := db.Where("id = ?", id).Delete(&user)
	fmt.Println(d)
	
	authUser := c.Locals("user").(*models.SuperUser)
	utilities.RecordAudit(db, authUser, "Delete", "User", user.ID, fmt.Sprintf("Deleted user: %s", user.UserName))
	
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"id #": id, "status": "deleted"})
}

// UpdateUser ....
func UpdateUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}
	var user models.SuperUser
	id := c.Params("id")

	if err := db.Where("id = ?", id).First(&user).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "User not found"})
	}

	var updateData models.SuperUser
	if err := c.BodyParser(&updateData); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Unable to bind incoming user information: " + err.Error(),
		})
	}

	// Update fields
	user.UserName = updateData.UserName
	user.PersonID = updateData.PersonID

	if updateData.PassWord != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(updateData.PassWord), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to hash password"})
		}
		user.PassWord = string(hash)
	}

	err := db.Save(&user).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// Update Roles
	db.Model(&user).Association("Roles").Replace(updateData.Roles)

	authUser := c.Locals("user").(*models.SuperUser)
	utilities.RecordAudit(db, authUser, "Update", "User", user.ID, fmt.Sprintf("Updated user: %s", user.UserName))

	user.PassWord = ""
	return c.JSON(user)
}

// CreateUser ....
func CreateUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not acess database, please try again later",
		})
	}

	type CreateUserRequest struct {
		models.SuperUser
		RoleID uint32 `json:"roleID"`
	}

	var req CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ERROR: parsing user data:" + err.Error(),
		})
	}

	user := req.SuperUser
	// Ensure ID is 0 for auto-increment if it's a new user
	user.ID = 0

	// If no PersonID is provided, create a Person record first
	if user.PersonID == 0 {
		newPerson := models.Person{
			FirstName: user.FirstName,
			LastName:  user.LastName,
			IsStaff:   true,
			IsActive:  true,
		}
		if err := db.Create(&newPerson).Error; err != nil {
			log.Println("Error creating person for user:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to create associated Person record: " + err.Error(),
			})
		}
		user.PersonID = newPerson.ID
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(user.PassWord), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to hash password"})
	}
	user.PassWord = string(hash)

	if creationError := db.Create(&user).Error; creationError != nil {
		log.Println(creationError)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: storing user data in Database:" + creationError.Error(),
		})
	}

	// Update Roles based on roleID if provided
	if req.RoleID > 0 {
		var role models.Role
		db.Where("id = ?", req.RoleID).First(&role)
		if role.ID > 0 {
			db.Model(&user).Association("Roles").Append(&role)
			
			// If the role is 'healer', automatically create a Healer record
			if strings.ToLower(role.Name) == "healer" {
				healer := models.Healer{
					PersonID: user.PersonID,
					Level:    1, // Default level
				}
				db.Create(&healer)
			}
		}
	}

	authUser := c.Locals("user").(*models.SuperUser)
	utilities.RecordAudit(db, authUser, "Create", "User", user.ID, fmt.Sprintf("Created user: %s", user.UserName))

	user.PassWord = ""
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser ... get user by ID
func GetUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not acess database, please try again later",
		})
	}
	id := c.Params("id")
	var user models.SuperUser
	if err := db.Preload("Roles").Preload("Person").Where("id = ?", id).First(&user).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	user.FirstName = user.Person.FirstName
	user.LastName = user.Person.LastName
	if len(user.Roles) > 0 {
		user.Role = user.Roles[0]
	}
	return c.Status(fiber.StatusOK).JSON(user)
}

// GetUsers collects all users
func GetUsers(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not acess database, please try again later",
		})
	}
	var users []models.SuperUser
	if err := db.Preload("Roles").Preload("Person").Find(&users).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	for i := range users {
		users[i].FirstName = users[i].Person.FirstName
		users[i].LastName = users[i].Person.LastName
		if len(users[i].Roles) > 0 {
			users[i].Role = users[i].Roles[0]
		}
	}
	return c.Status(fiber.StatusOK).JSON(users)
}
