package models

import (
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/utilities"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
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
	//ManagerID uint32 `json:"managerID" gorm:"column:manager_id;not null"`
}

//TableName sets the table name
func (Center) TableName() string {
	return "centers"
}

// DeleteCenter ....
func DeleteCenter(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	id := c.Params.ByName("id")
	var center Center
	err := db.Where("id = ?", id).First(&center).Error
	if err != nil {
		log.Println(err)
		c.AbortWithError(http.StatusNotFound, err)
		return
	}

	err = db.Unscoped().Delete(center).Error
	if err != nil {
		c.AbortWithError(http.StatusConflict, errors.New("SQL error,Failed to delete healer as it has other related entries in other tables"))
		return
	}
	c.JSON(200, gin.H{"id #" + id: "deleted"})
}

// SaveCenter ....
func SaveCenter(c *gin.Context) {
	var err error
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	var centerID int

	id := c.PostForm("id")
	if id == "" {
		// c.AbortWithStatusJSON(http.StatusBadRequest, "Client Error: Invalid center id value")
		// return
		id = "-1"
	}

	if centerID, err = strconv.Atoi(id); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, fmt.Sprintf("Client Error: Invalid center id value %s", err))
		return
	}

	name := c.PostForm("name")
	city := c.PostForm("city")
	managerName := c.PostForm("managerName")
	phone := c.PostForm("phone")
	email := c.PostForm("email")
	address := c.PostForm("address")
	photo := c.PostForm("photo")

	// using transaction to make sure database info and file system photo storage are all ok
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			c.AbortWithStatusJSON(http.StatusInternalServerError, "Error occurred while saving center information, transaction rolled back")
			return
		}
	}()

	err = tx.Error
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Error starting database transaction for storing Center information")
	if c.IsAborted() {
		return
	}

	// Multipart form
	form, err := c.MultipartForm()
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Failed to get form data")
	if c.IsAborted() {
		return
	}
	files := form.File["files"]
	// log.Println("We have files ", len(files))
	var serverFullFileName string = ""
	var photoFile *multipart.FileHeader

	if files != nil {
		photoFile = files[0]
		parentDir := config.GetDataRoot() + utilities.GetPathSeparator() + "public/images"

		if photoFile.Filename == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, "Invalid image file name")
			return
		}

		// filename := filepath.Base(photoFile.Filename)
		serverFullFileName, err = utilities.GenerateNextUniqueFileName(parentDir, c)
		logger.CatchJSONError(http.StatusInternalServerError, c, err, "Unable to generate unique file name "+parentDir)
		if c.IsAborted() {
			return
		}
	}

	var center Center

	if centerID <= 0 {
		center = Center{Name: name, City: city, ManagerName: managerName, Phone: phone, Email: email, Address: address, Photo: serverFullFileName}
		err = tx.Create(&center).Error
	} else {
		center = Center{ID: centerID, Name: name, City: city, ManagerName: managerName, Phone: phone, Email: email, Address: address, Photo: serverFullFileName}
		if serverFullFileName == "" {
			center.Photo = photo
			err = tx.Model(&center).Omit("id", "photo").Updates(map[string]interface{}{"name": name, "city": city, "manager_name": managerName, "phone": phone, "email": email, "address": address}).Error
		} else {
			err = tx.Save(&center).Error
		}
	}
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Failed to store Center information in Database")
	if c.IsAborted() {
		return
	}

	if files != nil {
		// Physical file storage is the last thing in transaction
		err = utilities.StoreFile(photoFile, serverFullFileName, c)
		logger.CatchJSONError(http.StatusInternalServerError, c, err, "Error during storing files to server file system")
		if c.IsAborted() {
			return
		}
	}
	err = tx.Commit().Error
	if err != nil {
		logger.CatchJSONError(http.StatusInternalServerError, c, err, "Error saving center info in Database")
		tx.Rollback()
		return
	}

	c.JSON(200, center)
}

/* // CreateCenter ....
func CreateCenter(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	var center Center

	if err := c.BindJSON(&center); err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(402, "ERROR: parsing center data: "+err.Error())
		return
	}

	if creationError := db.Create(&center).Error; creationError != nil {
		log.Println(creationError)
		c.AbortWithStatusJSON(402, "ERROR: storing center data in Database:"+creationError.Error())
		return
	}
	c.JSON(200, center)
} */

// GetCenter ...
func GetCenter(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	id := c.Params.ByName("id")
	var center Center
	if err := db.Where("id = ?", id).First(&center).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(404, err)
		return
	}

	c.JSON(200, center)
}

// GetAllCenters collects all centers in database
func GetAllCenters(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	var centers []Center
	if err := db.Find(&centers).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, err.Error())
		return
	}

	// // populating Center manager information
	// for index := range centers {
	// 	var manager Person
	// 	err := db.First(&manager, "id = ?", centers[index].ManagerID).Error
	// 	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Unable to fetch Center's Manager data")
	// if c.IsAborted() {
	// 		return
	// 	}
	// 	centers[index].Manager = manager
	// }

	c.JSON(200, centers)
}

/*
// FindAll .....
func FindAll(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}

	type QueryInfo struct {
		Query string `json:"query"`
	}
	var queryInfo QueryInfo

	if err := c.BindJSON(&queryInfo); err != nil {
		log.Println("Error parsing search query: ", err)
		c.AbortWithStatusJSON(400, "Error parsing search query: "+err.Error())
		return
	}

	if len(queryInfo.Query) == 0 {
		log.Println("empy query")
		c.AbortWithStatusJSON(400, "empy query")
		return
	}
	query := queryInfo.Query + "%"
	var centers []Center
	if err := db.Where("UPPER(first_name) LIKE UPPER(?)", query).Or("UPPER(last_name) LIKE UPPER(?)", query).Find(&centers).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(400, err.Error())
		return
	}
	c.JSON(200, centers)
}
*/
