package models

import (
	"PranicServer/database"
	"PranicServer/license"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gofiber/fiber/v2"
	"github.com/jinzhu/gorm"
	"golang.org/x/crypto/bcrypt"
)

// SuperUser is the database table
type SuperUser struct {
	//gorm.Model
	ID        uint32 `json:"id"       gorm:"primary_key;AUTO_INCREMENT"`
	UserName  string `json:"userName" gorm:"column:user_name;unique"`
	PassWord  string `json:"passWord" gorm:"pass_word"`
	FirstName string `json:"firstName" gorm:"column:first_name;unique_index:uq_firstName_lastName;not null"`
	LastName  string `json:"lastName"  gorm:"column:last_name;unique_index:uq_firstName_lastName;not null"`
}

// TableName sets the table name
func (SuperUser) TableName() string {
	return "super_users"
}

// DeleteSuperUser ....
func DeleteSuperUser(c *fiber.Ctx) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	id := c.Params("id")
	var superUser SuperUser
	d := db.Where("id = ?", id).Delete(&superUser)
	fmt.Println(d)
	c.JSON(200, gin.H{"id #" + id: "deleted"})
}

// UpdateSuperUser ....
func UpdateSuperUser(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}
	var superUser SuperUser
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
func CreateSuperUser(c *fiber.Ctx) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var superUser SuperUser

	if err := c.BindJSON(&superUser); err != nil {
		log.Println(err)
		fmt.Println("error parsing superUser data: ", err)
		c.JSON(402, "ERROR: parsing superUser data:"+err.Error())
		return
	}
	// layout := "2006-01-02T15:04:05.000Z"
	// fmt.Println(schedule.StartTime.Format(layout))

	if creationError := db.Create(&superUser).Error; creationError != nil {
		log.Println(creationError)
		fmt.Println("error storing superUser data in Database: ", creationError)
		c.JSON(402, "ERROR: storing superUser data in Database:"+creationError.Error())
		return
	}

	c.JSON(200, superUser)

}

// GetSuperUser  ... get superUser by ID as a POST request parameter
func GetSuperUser(c *fiber.Ctx) {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	id := c.Params.ByName("id")
	var superUser SuperUser
	if err := db.Where("id = ?", id).First(&superUser).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}
	c.JSON(200, superUser)
}

/*
// GetSuperUserByUserName  ... get superUser by userName as a POST request parameter
func GetSuperUserByUserName(c *fiber.Ctx) {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	username := c.Params.ByName("userName")
	var superUser SuperUser
	if err := db.Where("user_name = ?", username).First(&superUser).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}
	c.JSON(200, superUser)
}
*/

// Authenticate ... checks if user name and password are correct and returns the superUser or error
func Authenticate(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not access database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	reqToken := c.Get("Authorization")

	isOK, superUser, err := IsValidAuthentication(reqToken)
	if err != nil || !isOK {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"error": err.Error()})
	}

	// Check the license
	if !license.IsLicenseOK {
		log.Println("License is expired, Please contact us to renew the license")
		err := errors.New("License Expired")
		return c.Status(580).JSON(fiber.Map{"error": err.Error()})
	}

	// setting a blank password as client already knows the password
	superUser.PassWord = ""

	return c.JSON(superUser)
}

// IsValidAuthentication checks if the provided user credentials are valid or not, can be used to check incoming sessipon authorization tokens as well
func IsValidAuthentication(authToken string) (bool, SuperUser, error) {
	var superUser SuperUser
	db := database.GetConnection()
	if db == nil {
		return false, superUser, errors.New("ERROR: Can not acess database, please try again later")
	}

	splitToken := strings.Split(authToken, " ")
	if len(splitToken) != 2 {
		return false, superUser, errors.New("Invalid authentication request header")
	}
	authToken = strings.TrimSpace(splitToken[1])
	// log.Println(reqToken)

	payload, _ := base64.StdEncoding.DecodeString(authToken)
	pair := strings.SplitN(string(payload), ":", 2)

	userName := pair[0]
	password := pair[1]
	// log.Println(userName, password)

	err := db.Where("user_name = ?", userName).First(&superUser).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return false, superUser, err
		}
		log.Println(err)
		return false, superUser, err
	}
	// Comparing the password with the hash
	if err := bcrypt.CompareHashAndPassword([]byte(superUser.PassWord), []byte(password)); err != nil {
		log.Println(err)
		return false, superUser, errors.New("User name or password is incorrect")
	}
	return true, superUser, nil
}

// GetSuperUsers collects all super users
func GetSuperUsers(c *fiber.Ctx) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var superUsers []SuperUser
	if err := db.Find(&superUsers).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(400, err.Error())
		return
	}
	c.JSON(200, superUsers)
}

/*
// Test  .....
func getDBConnection(c *fiber.Ctx) *gorm.DB {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return nil
	}
	// c.JSON(200, "Success: Operation completed successfully")
	return db
}
*/
