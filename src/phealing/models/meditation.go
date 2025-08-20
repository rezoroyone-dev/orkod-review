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
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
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
func DeleteMeditation(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	id := c.Params.ByName("id")
	var meditation Meditation
	err := db.Where("id = ?", id).First(&meditation).Error
	if err != nil {
		log.Println(err)
		c.AbortWithError(http.StatusNotFound, err)
		return
	}

	err = db.Unscoped().Delete(meditation).Error
	if err != nil {
		c.AbortWithError(http.StatusConflict, errors.New("SQL error,Failed to delete healer as it has other related entries in other tables"))
		return
	}
	c.JSON(200, gin.H{"id #" + id: "deleted"})
}

// SaveMeditation .... check psedo code at the end of this file
func SaveMeditation(c *gin.Context) {
	var err error
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	var meditationID int

	id := c.PostForm("id")
	if id == "" {
		id = "-1"
	}

	if meditationID, err = strconv.Atoi(id); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, fmt.Sprintf("Client Error: Invalid meditation id value %s", err))
		return
	}

	name := c.PostForm("name")
	path := c.PostForm("path")
	medTypeString := c.PostForm("medType")
	comment := c.PostForm("comment")

	if medTypeString == "" {
		medTypeString = "0"
	}

	var medType int = 0

	if medType, err = strconv.Atoi(medTypeString); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, fmt.Sprintf("Client Error: Invalid meditation type value %s", err))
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
	var meditationFile *multipart.FileHeader

	var formHasFile bool = (files != nil)

	if formHasFile {
		meditationFile = files[0]
	}

	var meditation Meditation
	meditation = Meditation{Name: name, MedType: medType, Path: path, Comment: comment}

	parentDir := config.GetDataRoot() + utilities.GetPathSeparator() + "mediaFiles"

	if formHasFile {
		if meditationFile.Filename == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, "Invalid meditation file name")
			return
		}

		// filename := filepath.Base(photoFile.Filename)
		serverFullFileName, err = utilities.GenerateNextUniqueFileName(parentDir, c)
		logger.CatchJSONError(http.StatusInternalServerError, c, err, "Unable to generate unique file name "+parentDir)
		if c.IsAborted() {
			return
		}

		// adding File extension to enable better playback later on in the client (this helps to detect the file type and use the correct associated app to open/play it)
		extension := filepath.Ext(meditationFile.Filename)
		serverFullFileName += extension
	}

	// using transaction to make sure database info and file system photo storage are all ok
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			c.AbortWithStatusJSON(http.StatusInternalServerError, "Error occurred while saving meditation information, transaction rolled back")
			return
		}
	}()

	err = tx.Error
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Error starting database transaction for storing Meditation information")
	if c.IsAborted() {
		return
	}

	if meditationID <= 0 { //New meditation, so we will create it
		if medType == 0 { // LINK
			saveLink(&meditation, c, tx)
		} else if medType == 1 { // FILE
			if !formHasFile {
				c.AbortWithStatusJSON(http.StatusBadRequest, "No file received from client")
				return
			}

			meditation.Path = serverFullFileName
			err = tx.Create(&meditation).Error
			logger.CatchJSONError(http.StatusInternalServerError, c, err, "Failed to store Meditation Link information in Database")
			if c.IsAborted() {
				return
			}
			// Saving the file to server file system
			saveFile(meditationFile, serverFullFileName, c, tx)
		} else {
			c.AbortWithStatusJSON(http.StatusBadRequest, "UnKnown meditation type")
			return
		}
	} else { //existing meditation, so we will update/save it
		meditation = Meditation{ID: meditationID, Name: name, MedType: medType, Path: path, Comment: comment}
		if medType == 0 { // LINK
			saveLink(&meditation, c, tx)
		} else if medType == 1 { // FILE
			if !formHasFile { // empty File then we will ignore the file and update only the other information
				err = tx.Model(&meditation).Omit("id", "path").Updates(map[string]interface{}{"name": name, "med_type": medType, "comment": comment}).Error
				logger.CatchJSONError(http.StatusInternalServerError, c, err, "Failed to store Meditation File information in Database")
				if c.IsAborted() {
					return
				}

			} else {
				meditation.Path = serverFullFileName
				err = tx.Save(&meditation).Error
				logger.CatchJSONError(http.StatusInternalServerError, c, err, "Failed to store Meditation File information in Database")
				if c.IsAborted() {
					return
				}

				// Save and replace the existing file
				saveFile(meditationFile, serverFullFileName, c, tx)
			}
		} else {
			c.AbortWithStatusJSON(http.StatusBadRequest, "UnKnown meditation type")
			return
		}

		// if serverFullFileName == "" {
		// 	meditation.Path = path
		// 	err = tx.Model(&meditation).Omit("id", "path").Updates(map[string]interface{}{"name": name, "med_type": medType, "comment": comment}).Error
		// } else {
		// 	err = tx.Save(&meditation).Error
		// }
	}
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Failed to store Meditation information in Database")
	if c.IsAborted() {
		return
	}
	err = tx.Commit().Error
	if err != nil {
		logger.CatchJSONError(http.StatusInternalServerError, c, err, "Error saving meditation info in Database")
		tx.Rollback()
		return
	}
	c.JSON(200, meditation)
	return
}

// Saves the file to server OS file system
func saveFile(meditationFile *multipart.FileHeader, serverFullFileName string, c *gin.Context, tx *gorm.DB) {
	// Physical file storage is the last thing in transaction
	err := utilities.StoreFile(meditationFile, serverFullFileName, c)
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Error during storing files to server file system")
	if c.IsAborted() {
		return
	}
}

func saveLink(meditation *Meditation, c *gin.Context, tx *gorm.DB) {
	var err error
	if strings.TrimSpace(meditation.Path) == "" { // empty links are not allowed here
		c.AbortWithStatusJSON(http.StatusBadRequest, "Empty links are not allowed")
		return
	}
	if meditation.ID > -1 { // exisitng so update/save it
		err = tx.Save(&meditation).Error
	} else { // new so create it
		err = tx.Create(&meditation).Error
	}
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Failed to store Meditation Link information in Database")
	if c.IsAborted() {
		return
	}
}

// ServeMultimediaFiles .... . . .
func ServeMultimediaFiles(c *gin.Context) {
	//Checking the session authorization cookie
	cookie, err := c.Cookie("Authorization")
	if err != nil {
		cookie = "NotSet"
		//   c.SetCookie("Authorization", "test", 3600, "/", "localhost", false, true)
	}

	isOK, _, err := IsValidAuthentication(cookie)
	if err != nil || !isOK {
		c.AbortWithStatusJSON(http.StatusUnauthorized, err)
		return
	}

	// contentType := c.Request.Header.Get("Content-Type")
	w := c.Writer
	r := c.Request
	path := c.Param("filepath")

	var pathPrefix = parentDir + pathSep + "mediaFiles"
	if !strings.HasPrefix(path, pathPrefix) {
		path = pathPrefix + path
	}
	// fmt.Println(path)
	// for serving video/audio files to clients/browsers
	http.ServeFile(w, r, path)
}

// CreateDefaultMeditations generates and insert default meditations data into database
func CreateDefaultMeditations() error {
	var err error
	db := database.GetConnection()
	if db == nil {
		return errors.New("Can not connect to Database")
	}

	var count uint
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
		// meditations[index].ManagerID = person.ID
		err := db.Save(&meditations[index]).Error
		if err != nil {
			return err
		}
	}

	return nil
}

/* // CreateMeditation ....
func CreateMeditation(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	var meditation Meditation

	if err := c.BindJSON(&meditation); err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(402, "ERROR: parsing meditation data: "+err.Error())
		return
	}

	if creationError := db.Create(&meditation).Error; creationError != nil {
		log.Println(creationError)
		c.AbortWithStatusJSON(402, "ERROR: storing meditation data in Database:"+creationError.Error())
		return
	}
	c.JSON(200, meditation)
} */

// GetMeditation ...
func GetMeditation(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	id := c.Params.ByName("id")
	var meditation Meditation
	if err := db.Where("id = ?", id).First(&meditation).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(404, err)
		return
	}

	c.JSON(200, meditation)
}

// GetAllMeditations collects all meditations in database
func GetAllMeditations(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	var meditations []Meditation
	if err := db.Find(&meditations).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, err.Error())
		return
	}

	// // populating Meditation manager information
	// for index := range meditations {
	// 	var manager Person
	// 	err := db.First(&manager, "id = ?", meditations[index].ManagerID).Error
	// 	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Unable to fetch Meditation's Manager data")
	// if c.IsAborted() {
	// 		return
	// 	}
	// 	meditations[index].Manager = manager
	// }

	c.JSON(200, meditations)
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
	var meditations []Meditation
	if err := db.Where("UPPER(first_name) LIKE UPPER(?)", query).Or("UPPER(last_name) LIKE UPPER(?)", query).Find(&meditations).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(400, err.Error())
		return
	}
	c.JSON(200, meditations)
}


psedo code for func saveMeditation()
HasFile : bool
ServerFileName string



Psedo code
LINK=>{
    create or update is the same
}

FILE=>{
    create{
        should not be empty=> hasFile should be true
        always store file in server os


    }
    update{
        1- if empty (hasFile == false) then ignore file storage
        update.omit(id,path)

        2- if hasFile then store it
    }
}
-------------
There are some ghost objects

*/
