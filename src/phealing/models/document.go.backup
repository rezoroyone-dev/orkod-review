package models

import (
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/utilities"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Document is the database table
type Document struct {
	// gorm.Model
	ID        uint32    `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	FileName  string    `json:"fileName" gorm:"column:file_name"`
	PersonID  uint32    `json:"personID" gorm:"column:person_id;required;Not Null"`
	Path      string    `json:"path"` // file relative path on server
	CreatedOn time.Time `json:"createdOn,string" gorm:"column:created_on;DEFAULT:current_timestamp"`
}

// DeleteDocument ....
func DeleteDocument(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	id := c.Params.ByName("id")
	var document Document
	if err := db.Where("id = ?", id).First(&document).Error; err != nil {
		log.Println(err)
		c.AbortWithStatus(404)
		return
	}

	filePath := document.Path
	db.Where("id = ?", id).Delete(&document)
	if err := os.Remove(filePath); err != nil {
		log.Println(err)
		c.JSON(500, fmt.Sprintf("Error occured: File %s was not found in server \r\n %s", document.FileName, err.Error()))
		return
	}
	c.JSON(200, gin.H{"id #" + id: "deleted"})
}

/*
// UpdateDocument updates document fields
func UpdateDocument(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var document Document
	id := c.Params.ByName("id")

	if err := db.Where("id = ?", id).First(&document).Error; err != nil {
		log.Println(err)
		c.AbortWithStatus(404)
		fmt.Println(err)
	}
	c.BindJSON(&document)

	db.Save(&document)
	c.JSON(200, document)

}
*/

// UploadDocuments uploads files to server, each file is stored under
// ./uploadedFiles/YEAR/MONTH/DAY/DocumentID
func UploadDocuments(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()

	formPersonID := c.PostForm("personID")
	if formPersonID == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, "Client Error: Invalid personId value")
		return
	}
	var personID int
	var err error

	if personID, err = strconv.Atoi(formPersonID); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, fmt.Sprintf("Client Error: Invalid personID value %s", err))
		return
	}

	// Multipart form
	form, err := c.MultipartForm()
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Error in populating MultipartForm")
	if c.IsAborted() {
		return
	}

	files := form.File["files"]
	parentDir := config.GetDataRoot() + utilities.GetPathSeparator() + "uploadedFiles"

	for _, file := range files {
		if file.Filename == "" {
			continue
		}
		filename := filepath.Base(file.Filename)

		serverFullFileName, err := utilities.GenerateNextUniqueFileName(parentDir, c)
		logger.CatchJSONError(http.StatusInternalServerError, c, err, "Unable to generate unique file name "+parentDir)
		if c.IsAborted() {
			return
		}

		doc := Document{FileName: filename, Path: serverFullFileName, PersonID: uint32(personID)}

		if err := db.Save(&doc).Error; err != nil {
			log.Println(err)
			c.AbortWithError(http.StatusBadRequest, err)
			return
		}
		// Physical file storage is the last thing in transaction
		err = utilities.StoreFile(file, serverFullFileName, c)
		logger.CatchJSONError(http.StatusInternalServerError, c, err, "Error during storing files to server file system")
		if c.IsAborted() {
			return
		}
	}
	if len(files) > 0 {
		//c.String(http.StatusOK, fmt.Sprintf("Uploaded successfully %d files with fields email=%s and PersonID=%s.", len(files), email, PersonID))
		c.JSON(200, fmt.Sprintf("Uploaded successfully %d files with PersonID=%d", len(files), personID))
		//c.JSON(200, PersonID)
	} else {
		c.JSON(http.StatusBadRequest, "Client Error: Nothing was uploaded!!!")
	}
}

// GetDocument ...
func GetDocument(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	id := c.Params.ByName("id")
	var document Document
	if err := db.Where("id = ?", id).First(&document).Error; err != nil {
		log.Println(err)
		c.AbortWithStatus(404)
		return
	}

	document.Path = utilities.GetPathWithoutLeadingDots(document.Path)
	c.JSON(200, document)
}

// GetDocumentsByPersonID Gets all Documents for a specific user .....
func GetDocumentsByPersonID(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	personID := c.Params.ByName("personID")
	var documents []Document
	if err := db.Where("person_id = ?", personID).Find(&documents).Error; err != nil {
		log.Println(err)
		// c.AbortWithStatus(404)
		c.JSON(400, err.Error())
		fmt.Println(err)
	} else {
		removePathLeadingDots(documents)
		c.JSON(200, documents)
	}
}

// GetDocuments Gets All Documents .....
func GetDocuments(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var documents []Document
	if err := db.Find(&documents).Error; err != nil {
		log.Println(err)
		// c.AbortWithStatus(404)
		c.JSON(400, err.Error())
		fmt.Println(err)
	} else {
		removePathLeadingDots(documents)
		c.JSON(200, documents)
	}
}

//removePathLeadingDots cleans up the path by removing leading dots, remove Leading Dots From Docs Paths
func removePathLeadingDots(docs []Document) {
	for i := 0; i < len(docs); i++ {
		docs[i].Path = utilities.GetPathWithoutLeadingDots(docs[i].Path)
	}
}
