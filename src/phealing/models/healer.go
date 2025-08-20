package models

import (
	"PranicServer/database"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
)

// Healer is the database table
type Healer struct {
	//gorm.Model
	ID        uint32     `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	PersonID  uint32     `json:"personID" gorm:"column:person_id;unique;not null;foreignkey:PersonID;association_foreignkey:ID" sql:"FOREIGN KEY PersonID REFERENCES persons(id) ON UPDATE RESTRICT ON DELETE RESTRICT;"`
	Level     Level      `json:"level" gorm:"column:level;not null;DEFAULT:1"`
	Schedules []Schedule `json:"schedules" gorm:"column:schedules;foreignkey:HealerID;association_foreignkey:ID"`
	// PersonID  uint32     `json:"personID" gorm:"column:person_id;unique;not null;" sql:"FOREIGN KEY PersonID REFERENCES persons(id) ON UPDATE RESTRICT ON DELETE RESTRICT;"`
}

//FOREIGN KEY (foreign_key_columns) REFERENCES parent_table(parent_key_columns) ON UPDATE RESTRICT ON DELETE RESTRICT;

// Result is the response data sent to client with healer info collected from two tables
type result struct {
	ID        uint32 `json:"id" gorm:"column:id"`
	PersonID  uint32 `json:"personID" gorm:"column:person_id"`
	Level     Level  `json:"level" gorm:"column:level;DEFAULT:1"`
	FirstName string `json:"firstName" gorm:"column:first_name"`
	LastName  string `json:"lastName" gorm:"column:last_name"`
	Phone     string `json:"phone" gorm:"column:phone"`
}

// DeleteHealer ....
func DeleteHealer(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	id := c.Params.ByName("id")

	var healer Healer
	err := db.Where("id = ?", id).First(&healer).Error

	if err != nil {
		log.Println(err)
		c.JSON(500, err)
		return
	}

	// check first for any relatioed table entries before delete
	ok, err := okToDeleteHealer(healer)
	if err != nil {
		log.Println(err)
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if ok {
		err = db.Where("id = ?", id).Delete(&healer).Error

		if err != nil {
			log.Println(err)
			c.JSON(http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		c.AbortWithError(http.StatusConflict, errors.New("SQL error,Failed to delete healer as it has other related entries in other tables"))
		return
	}
	c.JSON(200, gin.H{"id #" + id: "deleted"})
}

// okToDelete performs pre delete validation checks, if healer has entries in any of these tables: Treatment, Documents, schedule etc...
func okToDeleteHealer(healer Healer) (bool, error) {
	db := database.GetConnection()
	var treatment Treatment
	var schedule Schedule

	err := db.Where("healer_id = ?", healer.ID).First(&treatment).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		return false, err
	}

	// err = db.Where("healer_id = ?", healer.ID).First(&schedule).Error
	// if err != nil && !gorm.IsRecordNotFoundError(err) {
	// 	return false, err
	// }

	if treatment.ID > 0 || schedule.ID > 0 {
		return false, nil
	}
	return true, nil
}

// CreateHealer ....
func CreateHealer(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var newHealer Healer
	if err := c.BindJSON(&newHealer); err != nil {
		log.Println(err)
		c.JSON(400, "error parsing newHealer information: "+err.Error())
		return
	}

	if err := db.Create(&newHealer).Error; err != nil {
		log.Println(err)
		fmt.Println("error storing healer data in Database: ", err)
		c.JSON(402, "ERROR: storing healer data in Database:"+err.Error())
		return
	}
	var createdHealer result

	selectStatment := "healers.id,healers.level, persons.id as person_id, persons.first_name, persons.last_name, persons.phone"
	joinStatment := "INNER JOIN healers on healers.person_id = persons.id"
	err := db.Table("persons").Select(selectStatment).Joins(joinStatment).Where("healers.id = ?", newHealer.ID).Scan(&createdHealer).Error
	// err := db.Preload("Persons").Where("id = ?", healer.ID).First(&createdHealer).Error
	// err := db.Preload("Attendees").Where("start_date >= ? AND end_date <= ?", startDate, endDate).Find(&schedules).Error
	if err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(200, createdHealer)
}

// GetHealer ...
func GetHealer(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var userInfo struct {
		ID uint32 `json:"id"`
	}
	if err := c.BindJSON(&userInfo); err != nil {
		log.Println(err)
		c.JSON(400, "error parsing Healer ID: "+err.Error())
		return
	}

	var healer result
	selectStatment := "healers.id,healers.level, persons.id as person_id, persons.first_name, persons.last_name, persons.phone"
	joinStatment := "INNER JOIN healers on healers.person_id = persons.id"
	err := db.Table("persons").Select(selectStatment).Joins(joinStatment).Where("healers.id = ?", userInfo.ID).Scan(&healer).Error
	if err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}
	c.JSON(200, healer)
}

// GetAllHealers .....
func GetAllHealers(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var results []result
	selectStatment := "healers.id,healers.level, persons.id as person_id, persons.first_name, persons.last_name, persons.phone"
	joinStatment := "INNER JOIN healers on healers.person_id = persons.id"
	err := db.Table("persons").Select(selectStatment).Joins(joinStatment).Scan(&results).Error
	if err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		return
	}
	c.JSON(200, results)
}

// FindHealers .....
func FindHealers(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()

	type QueryInfo struct {
		Query string `json:"query"`
	}
	var queryInfo QueryInfo

	if err := c.BindJSON(&queryInfo); err != nil {
		log.Println(err)
		c.JSON(400, "Error parsing search query: "+err.Error())
		fmt.Println("Error parsing search query: ", err)
		return
	}

	if len(queryInfo.Query) == 0 {
		log.Println("Empy query value for queryInfo.Query")
		c.AbortWithStatusJSON(http.StatusBadRequest, "empy query")
		return
	}
	//query := "%" + queryInfo.Query + "%"
	query := queryInfo.Query + "%"

	var results []result

	if err := db.Table("persons").Select("healers.id as id, healers.level, persons.id as person_id,persons.first_name,persons.last_name,persons.phone").Joins("inner join healers on healers.person_id = persons.id").Where("UPPER(first_name) LIKE UPPER(?)", query).Or("UPPER(last_name) LIKE UPPER(?)", query).Scan(&results).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusBadRequest, err)
		return
	}
	c.JSON(200, results)
}

/*
// Test  .....
func getDBConnection(c *gin.Context) *gorm.DB {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return nil
	}
	// c.JSON(200, "Success: Operation completed successfully")
	return db
}
*/

/*
	// UpdateHealer ....
	func UpdateHealer(c *gin.Context) {
		db := database.GetConnection()
		if db == nil {
			c.JSON(500, "ERROR: Can not acess database, please try again later")
			return
		}
		// defer db.Close()
		var healer Healer
		id := c.Params.ByName("id")

		if err := db.Where("id = ?", id).First(&healer).Error; err != nil {
			log.Println(err)
			c.AbortWithStatus(404)
			fmt.Println(err)
		}
		c.BindJSON(&healer)

		db.Save(&healer)
		c.JSON(200, healer)

	}
*/
