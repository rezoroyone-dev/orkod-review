package models

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

// Document is the database table
type Document struct {
	// gorm.Model
	ID       uint32 `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	FileName string `json:"fileName" gorm:"column:file_name"`
	PersonID uint32 `json:"personID" gorm:"column:person_id;required;Not Null"`
	Path     string `json:"path"` // file relative path on server
}

// DeleteDocument ....
func DeleteDocument(c *gin.Context) {
	var document Document

	filePath := document.Path
	if err := os.Remove(filePath); err != nil {
		log.Println(err)
		c.JSON(500, fmt.Sprintf("Error occured: File %s was not found in server \r\n %s", document.FileName, err.Error()))
		return
	}
	c.JSON(200, "id deleted")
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

//removePathLeadingDots cleans up the path by removing leading dots, remove Leading Dots From Docs Paths
// func removePathLeadingDots(docs []Document) {
// 	for i := 0; i < len(docs); i++ {
// 		docs[i].Path = utilities.GetPathWithoutLeadingDots(docs[i].Path)
// 	}
// }
