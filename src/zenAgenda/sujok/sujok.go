package sujok

import (
	"Agenda/config"
	"Agenda/logger"
	"Agenda/utils"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

var db *gorm.DB

func init() {
	var err error

	pathSep := utils.GetPathSeparator()
	dbDir := config.GetDataRoot() + pathSep + "db"
	dbPath := dbDir + pathSep + "sujok.db"

	// Check if database directory exists, create if not
	if _, err := os.Stat(dbDir); os.IsNotExist(err) {
		log.Printf("WARNING: Database directory does not exist, creating: %s\n", dbDir)
		err = os.MkdirAll(dbDir, 0755)
		if err != nil {
			panic(fmt.Sprintf("failed to create database directory: %v", err))
		}
	}

	// Check if database file exists
	dbExists := true
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		dbExists = false
		log.Printf("WARNING: Database file does not exist, creating new database: %s\n", dbPath)
	}

	db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}

	if !dbExists {
		log.Println("INFO: New database created successfully")
	} else {
		log.Println("INFO: Connected to existing database")
	}

	// Migrate the schema
	db.AutoMigrate(&User{})
}

// RequestLicense stores licesne requests info from front end in server database
func RequestLicense(c *gin.Context) {
	// db, err := gorm.Open(sqlite.Open("sujok.db"), &gorm.Config{})
	// if err != nil {
	// 	panic("failed to connect database")
	// }

	var user User
	err := c.BindJSON(&user)
	logger.CatchJSONError(http.StatusBadRequest, c, err, "error parsing json request data from client")
	if c.IsAborted() {
		return
	}

	// Decrypting user, Note server side DB is not encrypted

	decUser := DecryptUser(user)

	// use only during submission to Apple for review then comment out afterwards
	approved := approveAppleReviewRequest(c, decUser)

	if approved {
		return
	}

	var userExistsinDB bool = true

	err = db.First(&decUser, "ime = ?", decUser.Ime).Error // find user with ime
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			userExistsinDB = false
		} else {
			logger.CatchJSONError(http.StatusBadRequest, c, err, "Error fetching data from server DB")
			if c.IsAborted() {
				return
			}
			return
		}
	}

	if userExistsinDB {
		encUser := EncryptUser(decUser)
		c.JSON(http.StatusOK, encUser)
		return
	}

	// Creating a new user with default values and no payment

	// decUser.PaymentDone = false
	// decUser.PaymentDate = ""
	decUser.StartDate = ""
	decUser.ExpirationDate = ""

	// Create if ime doesn't exists
	db.Create(&decUser)

	// log.Println(user)
	encUser := EncryptUser(decUser)
	c.JSON(http.StatusOK, encUser)
}

// GetLicenseActivationRequests sends list of users pending license activation to front end
func GetLicenseActivationRequests(c *gin.Context) {
	// db, err := gorm.Open(sqlite.Open("sujok.db"), &gorm.Config{})
	// if err != nil {
	// 	panic("failed to connect database")
	// }
	var users []User
	// db.Find(&users, "expiration_date = ?", "")
	db.Find(&users)
	log.Println(users)

	// // Encrypting users before sending to client
	// for i := 0; i < len(users); i++ {
	// 	encUser := EncryptUser(users[i])
	// 	users[i] = encUser
	// }

	c.JSON(http.StatusOK, users)
}

func ActivateLicenses(c *gin.Context) {
	// db, err := gorm.Open(sqlite.Open("sujok.db"), &gorm.Config{})
	// if err != nil {
	// 	panic("failed to connect database")
	// }

	var users []User
	err := c.BindJSON(&users)
	logger.CatchJSONError(http.StatusBadRequest, c, err, "error parsing json request data from client")
	if c.IsAborted() {
		return
	}

	for i := 0; i < len(users); i++ {
		activateUserLicense(users[i], c)
	}
	c.JSON(http.StatusOK, users)
}

func activateUserLicense(user User, c *gin.Context) {
	var existingUser User
	// db.First(&user, 1) // find product with integer primary key
	err := db.First(&existingUser, "ime = ?", user.Ime).Error // find user with ime
	if err != nil {
		logger.CatchJSONError(http.StatusBadRequest, c, err, "can't find user in Database")
		if c.IsAborted() {
			return
		}
		return
	}

	if user.StartDate == "" || user.ExpirationDate == "" {
		return
	}

	// year, month, day := time.Now().Date()
	// expDate := time.Now().AddDate(1, 0, 0) // add one more year
	// expYear, expMonth, expDay := expDate.Date()

	//ToDo Check and validate user.startDate and user.ExpirationDate from activation request parameters or assume today by default and update it in DB
	// if user.StartDate == "" {
	// 	user.StartDate = strconv.Itoa(year) + "-" + strconv.Itoa(int(month)) + "-" + strconv.Itoa(day)
	// }

	// if user.ExpirationDate == "" {
	// 	user.ExpirationDate = strconv.Itoa(expYear) + "-" + strconv.Itoa(int(expMonth)) + "-" + strconv.Itoa(expDay)
	// }

	// user.PaymentDate = strconv.Itoa(year) + "-" + strconv.Itoa(int(month)) + "-" + strconv.Itoa(day)

	// Update - update product's price to 200
	// db.Model(&user).Update("Price", 200)
	// Update - update multiple fields

	db.Model(&existingUser).Updates(User{StartDate: user.StartDate, ExpirationDate: user.ExpirationDate /*PaymentDone: true, PaymentDate: user.PaymentDate,*/}) // non-zero fields
	// db.Model(&existingUser).Update("start_date", user.StartDate)
	// db.Model(&existingUser).Update("expiration_date", user.ExpirationDate)

	// Delete - delete product
	// db.Delete(&user, 1)
	// encUser := EncryptUser(user)
}

// Apple review approval for one week, using firstName:appReview
func approveAppleReviewRequest(c *gin.Context, user User) bool {
	if !strings.EqualFold(user.FirstName, "demo") {
		return false
	}

	var userExistsinDB bool = true

	err := db.First(&user, "ime = ?", user.Ime).Error // find user with ime
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			userExistsinDB = false
		} else {
			logger.CatchJSONError(http.StatusBadRequest, c, err, "Error fetching data from server DB")
			if c.IsAborted() {
				return false
			}
			return false
		}
	}

	// granting one week of app usage
	user.StartDate = time.Now().Format("2006-01-02")
	expDate := time.Now().AddDate(0, 0, 7) // add one week
	user.ExpirationDate = expDate.Format("2006-01-02")

	if userExistsinDB {
		db.Model(&user).Updates(User{StartDate: user.StartDate, ExpirationDate: user.ExpirationDate}) // non-zero fields
	} else {
		// Create if ime doesn't exists
		db.Create(&user)
	}
	encUser := EncryptUser(user)
	c.JSON(http.StatusOK, encUser)
	return true
}
