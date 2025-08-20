package models

import (
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/resources"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SicknessNature is the database table
type SicknessNature struct {
	// gorm.Model
	ID uint32 `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	// Description string       `json:"description" gorm:"not null"`
	// Items       []Diagnostic `json:"items" `
}

// Diagnostic is the sickness nature
type Diagnostic struct {
	ID               uint32 `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	Description      string `json:"description" gorm:"not null"`
	HealingFrequency string `json:"healingFrequency" gorm:"not null"`
	Protocol         string `json:"protocol" gorm:"not null"`
}

//TableName sets the table name
func (SicknessNature) TableName() string {
	return "sickness_natures"
}

// JSONSicknessNature is the struct
type JSONSicknessNature struct {
	// gorm.Model
	ID          uint32       `json:"id"`
	Description string       `json:"description"`
	Items       []Diagnostic `json:"items" `
}

// GetSicknessNatures returns the list of sickness natures by language
func GetSicknessNatures(c *gin.Context) {
	var err error
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}

	type QueryInfo struct {
		Lang string `json:"lang"`
	}
	var queryInfo QueryInfo

	err = c.BindJSON(&queryInfo)
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Failed to parse language from client")
	if c.IsAborted() {
		return
	}
	sicknessNatures, err := GetSicknessNaturesByLang(queryInfo.Lang)
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "Unable to collect Sickness Nature data in server")
	if c.IsAborted() {
		return
	}
	c.JSON(200, sicknessNatures)
}

//GetSicknessNaturesByLang returns the sickness nature by language
func GetSicknessNaturesByLang(lang string) ([]JSONSicknessNature, error) {
	var sicknessNatures []JSONSicknessNature
	var err error
	var data []byte

	switch lang {
	case "en":
		data, err = resources.ReadFile("/data/sicknessNature/sicknessNatures_en.json")
		break

	case "fr":
		data, err = resources.ReadFile("/data/sicknessNature/sicknessNatures_fr.json")
		break

	case "ar":
		data, err = resources.ReadFile("/data/sicknessNature/sicknessNatures_ar.json")
		break

	default:
		data, err = resources.ReadFile("/data/sicknessNature/sicknessNatures_en.json")
		break
	}
	if err != nil {
		return sicknessNatures, err
	}
	err = json.Unmarshal(data, &sicknessNatures)
	if err != nil {
		return sicknessNatures, err
	}
	return sicknessNatures, nil
}

// GetSicknessNature returns a single sickness nature by its ID and language
func GetSicknessNature(id uint32, lang string) (JSONSicknessNature, error) {
	var sicknessNature JSONSicknessNature
	var err error

	sicknessNatures, err := GetSicknessNaturesByLang(lang)
	if err != nil {
		return sicknessNature, err
	}

	for i := 0; i < len(sicknessNatures); i++ {
		if sicknessNatures[i].ID == id {
			return sicknessNatures[i], nil
		}
	}
	return sicknessNature, nil
}

// GetProtocolPDF returns the pdf file contents for a specific language and pdf file name
func GetProtocolPDF(c *gin.Context) {
	var err error

	type QueryInfo struct {
		Lang     string `json:"lang"`
		FileName string `json:"fileName"`
	}
	var queryInfo QueryInfo

	err = c.BindJSON(&queryInfo)
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Failed to parse protocol request from client")
	if c.IsAborted() {
		return
	}

	// sicknessNatures, err := GetSicknessNaturesByLang(queryInfo.Lang)
	// logger.CatchJSONError(http.StatusInternalServerError, c, err, "Unable to collect Sickness Nature data in server")
	// if c.IsAborted() {
	// 	return
	// }

	// contentType := c.Request.Header.Get("Content-Type")
	w := c.Writer
	// r := c.Request
	path := c.Param("filepath")
	// var pathPrefix = "./mediaFiles"
	// if !strings.HasPrefix(path, pathPrefix) {
	// 	path = pathPrefix + path
	// }
	fmt.Println(path)

	var filePath = "/data/sicknessNature/protocols/" + queryInfo.Lang + "/" + queryInfo.FileName
	// filePath = "assets/data/sicknessNature/protocols/" + queryInfo.Lang + "/" + queryInfo.FileName

	var pdfFileContents []byte
	pdfFileContents, err = resources.ReadFile(filePath)
	// pdfFileContents, err = ioutil.ReadFile(filePath)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, err)
		return
	}

	w.Write(pdfFileContents)

	/*
		response := c.Request.Response
		reader := response.Body
		contentLength := response.ContentLength
		contentType := response.Header.Get("Content-Type")

		extraHeaders := map[string]string{
			"Content-Disposition": `attachment; filename="test.pdf"`,
		}

		c.DataFromReader(http.StatusOK, contentLength, contentType, reader, extraHeaders)
	*/
	// for serving video/audio files to clients/browsers
	// http.ServeFile(w, r, path)

	// c.JSON(200, sicknessNatures)
}

/*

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
	var pathPrefix = "./mediaFiles"
	if !strings.HasPrefix(path, pathPrefix) {
		path = pathPrefix + path
	}
	fmt.Println(path)
	// for serving video/audio files to clients/browsers
	http.ServeFile(w, r, path)
}
*/
