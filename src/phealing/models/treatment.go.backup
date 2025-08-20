package models

import (
	"PranicServer/database"
	"fmt"
	"log"
	"strconv"

	"time"

	"github.com/gin-gonic/gin"
)

// Treatment is the database table
type Treatment struct {
	// gorm.Model
	ID         uint32    `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	PersonID   uint32    `json:"personID" gorm:"column:person_id"`
	HealerID   uint32    `json:"healerID" gorm:"column:healer_id;required;Not Null"`
	Nature     uint32    `json:"nature" gorm:"required;Not Null"` // treatment nature de soin, description
	Diagnostic uint32    `json:"diagnostic" gorm:"required;Not Null"`
	Status     string    `json:"status" gorm:"required;Not Null"` // closed open inprogress
	Comment    string    `json:"comment"`
	StartDate  time.Time `json:"startDate,string" gorm:"column:start_date;required;Not Null"`
	StartTime  string    `json:"startTime" gorm:"column:start_time;required;Not Null"`
	TotalCost  float32   `json:"totalCost" gorm:"column:total_cost;required;Not Null"`
	Payed      float32   `json:"payed" gorm:"required;Not Null"`
	Mode       string    `json:"mode"`
	//End        time.Time `json:"endDate,string"`
	//DentNumber uint32      `json:"dentNumber"  gorm:"DEFAULT:0"` // N° Dent
	//Action     string    `json:"action"`                              // treatment Action "Acte"
	//CalendarID uint32      `json:"calendarId,string"`
}

/**
db.Model(&person).Related(&Schedules)
	db.Model(&person).Related(&treatments)
*/

// CreateTreatment ....
func CreateTreatment(c *gin.Context) {

	//c.GetRawData() // to view request provided data
	// inspectData(c)

	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var Treatment Treatment

	if err := c.BindJSON(&Treatment); err != nil {
		log.Println(err)
		fmt.Println("error parsing Treatment: ", err)
		return
	}
	// layout := "2006-01-02T15:04:05.000Z"
	// fmt.Println(Treatment.StartTime.Format(layout))

	if creationError := db.Create(&Treatment).Error; creationError != nil {
		log.Println(creationError)
		fmt.Println("error storing a Treatment in Database: ", creationError)
		return
	}
	/*
		fmt.Println(Treatment.StartTime.Format(time.ANSIC))
		fmt.Println(Treatment.StartTime.Format(time.UnixDate))
		fmt.Println(Treatment.StartTime.Format(time.RFC3339))
		fmt.Println(Treatment.StartTime.Format(time.RFC1123))
		fmt.Println(Treatment.StartTime.Format(time.RFC1123Z))
		fmt.Println(Treatment.StartTime.Format(time.RFC3339Nano))
		fmt.Println(Treatment.StartTime.Format(time.RFC822))
		fmt.Println(Treatment.StartTime.Format(time.RFC822Z))
		fmt.Println(Treatment.StartTime.Format(time.RFC850))
	*/
	c.JSON(200, Treatment)
}

// GetTreatments for a specific user id
func GetTreatments(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()

	personID := c.Params.ByName("id")
	status := c.Params.ByName("status")
	/*
		type QueryData struct {
			//PersonID uint32 `json:"personId,string"`
			PersonID string `uri:"personId" binding:"required"`
		}
		var queryData QueryData
		if err := c.BindQuery(&queryData); err != nil {
			c.JSON(400, "error parsing Treatment list personId: "+err.Error())
			return
		}
		personID := querymodels.PersonID
	*/
	var Treatments []Treatment
	if err := db.Where("person_id = ? AND UPPER(status) LIKE UPPER(?)", personID, status).Find(&Treatments).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
	} else {
		c.JSON(200, Treatments)
	}
}

// GetTreatment .....
func GetTreatment(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var Treatment Treatment

	if err := db.Find(&Treatment).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
	} else {
		c.JSON(200, Treatment)
	}

}

// DeleteTreatment delets a Treatment given its id
func DeleteTreatment(c *gin.Context) {
	var strID = c.Param("id")
	if len(strID) == 0 {
		c.JSON(400, "id value is empty")
		fmt.Println("id value is empty")
		return
	}

	id, err := strconv.ParseUint(strID, 10, 32)
	if err != nil {
		log.Println(err)
		c.JSON(400, "Error parsing string id value to uint32"+err.Error())
		fmt.Println(err)
		return
	}

	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var Treatment Treatment
	/*
		if err := c.BindJSON(&id); err != nil {
			c.JSON(400, "error parsing Treatment id: "+err.Error())
			fmt.Println(err)
			return
		}
	*/
	if err := db.Where("id = ?", id).First(&Treatment).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
		return
	}
	/*
	  // Update - update product's price to 2000
	  db.Model(&product).Update("Price", 2000)
	*/
	// Delete Treatment
	if err := db.Delete(&Treatment).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
		return
	}
	c.JSON(200, id)

}

// UpdateTreatment ... updates a Treatment
func UpdateTreatment(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var treatment Treatment

	if err := c.BindJSON(&treatment); err != nil {
		log.Println(err)
		c.JSON(400, "Error parsing Treatment: "+err.Error())
		fmt.Println("Error parsing Treatment: ", err)
		return
	}

	if err := db.Save(&treatment).Error; err != nil {
		log.Println("Error updating a Treatment in Database: ", err)
		c.JSON(400, "Error updating a Treatment in Database: "+err.Error())
		return
	}
	c.JSON(200, treatment)
}

/*
// GetTreatments .....
func GetTreatments(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var Treatments []Treatment

	if err := db.Find(&Treatments).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
	} else {
		c.JSON(200, Treatments)
	}

}
*/
