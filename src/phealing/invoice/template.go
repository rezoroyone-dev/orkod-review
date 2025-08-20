package invoice

import (
	"PranicServer/config"
	"PranicServer/utilities"
	"encoding/json"
	"io/ioutil"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

var jsonFileName string = config.GetDataRoot() + utilities.GetPathSeparator() + "invoiceTemplate.json"

//SaveTemplate Writes the Invoice Template file invoiceTemplate.json based on the incoming JSON from client
func SaveTemplate(c *gin.Context) {
	var err error

	type InvoiceTemplate struct {
		Contents string `json:"contents"`
	}

	var invoiceTemplate InvoiceTemplate

	if err := c.BindJSON(&invoiceTemplate); err != nil {
		log.Println(err)
		c.JSON(400, "error parsing invoiceTemplate: "+err.Error())
		return
	}

	if err != nil {
		log.Println("Error Parsing Invoice Templates JSON file into templates structur" + err.Error())
		c.AbortWithError(500, err)
		return
	}

	jsonString, err := json.Marshal(&invoiceTemplate)

	if err != nil {
		log.Println("Error decoding Invoice Templates " + err.Error())
		c.AbortWithError(500, err)
		return
	}

	err = ioutil.WriteFile(jsonFileName, jsonString, os.ModePerm)
	if err != nil {
		log.Println("Error Wrtiting Invoice Templates JSON file " + err.Error())
		c.AbortWithError(500, err)
		return
	}
	c.JSON(200, gin.H{"Saved": "Yes"})
}

//FetchTemplate sends the Invoice Template file invoiceTemplate.json contents
func FetchTemplate(c *gin.Context) {
	jsonFileContents, err := ioutil.ReadFile(jsonFileName)
	if err != nil {
		log.Println("Error reading Invoice Templates JSON file in server" + err.Error())
		c.AbortWithError(500, err)
		return
	}
	c.JSON(200, string(jsonFileContents))
}
