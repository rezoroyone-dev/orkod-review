package models

import (
	"PranicServer/database"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/jinzhu/gorm"
)

// Healer is the database table
type Healer struct {
	//gorm.Model
	ID        uint32     `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	PersonID  uint32     `json:"personID" gorm:"column:person_id;unique;not null;foreignkey:PersonID;association_foreignkey:ID" sql:"FOREIGN KEY PersonID REFERENCES persons(id) ON UPDATE RESTRICT ON DELETE RESTRICT;"`
	Level     Level      `json:"level" gorm:"column:level;not null;DEFAULT:1"`
	Schedules []Schedule `json:"schedules" gorm:"column:schedules;foreignkey:HealerID;association_foreignkey:ID"`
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
func DeleteHealer(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	id := c.Params("id")

	var healer Healer
	err := db.Where("id = ?", id).First(&healer).Error

	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	// check first for any relatioed table entries before delete
	ok, err := okToDeleteHealer(healer)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if ok {
		err = db.Where("id = ?", id).Delete(&healer).Error

		if err != nil {
			log.Println(err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
	} else {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "SQL error,Failed to delete healer as it has other related entries in other tables"})
	}
	return c.JSON(fiber.Map{"id #" + id: "deleted"})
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

	if treatment.ID > 0 || schedule.ID > 0 {
		return false, nil
	}
	return true, nil
}

// CreateHealer ....
func CreateHealer(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var newHealer Healer
	if err := c.BodyParser(&newHealer); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing newHealer information: " + err.Error()})
	}

	if err := db.Create(&newHealer).Error; err != nil {
		log.Println(err)
		fmt.Println("error storing healer data in Database: ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: storing healer data in Database:" + err.Error()})
	}
	var createdHealer result

	selectStatment := "healers.id,healers.level, persons.id as person_id, persons.first_name, persons.last_name, persons.phone"
	joinStatment := "INNER JOIN healers on healers.person_id = persons.id"
	err := db.Table("persons").Select(selectStatment).Joins(joinStatment).Where("healers.id = ?", newHealer.ID).Scan(&createdHealer).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(createdHealer)
}

// GetHealer ...
func GetHealer(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var userInfo struct {
		ID uint32 `json:"id"`
	}
	if err := c.BodyParser(&userInfo); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing Healer ID: " + err.Error()})
	}

	var healer result
	selectStatment := "healers.id,healers.level, persons.id as person_id, persons.first_name, persons.last_name, persons.phone"
	joinStatment := "INNER JOIN healers on healers.person_id = persons.id"
	err := db.Table("persons").Select(selectStatment).Joins(joinStatment).Where("healers.id = ?", userInfo.ID).Scan(&healer).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(healer)
}

// GetAllHealers .....
func GetAllHealers(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var results []result
	selectStatment := "healers.id,healers.level, persons.id as person_id, persons.first_name, persons.last_name, persons.phone"
	joinStatment := "INNER JOIN healers on healers.person_id = persons.id"
	err := db.Table("persons").Select(selectStatment).Joins(joinStatment).Scan(&results).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(results)
}

// FindHealers .....
func FindHealers(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}

	type QueryInfo struct {
		Query string `json:"query"`
	}
	var queryInfo QueryInfo

	if err := c.BodyParser(&queryInfo); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing search query: " + err.Error()})
	}

	if len(queryInfo.Query) == 0 {
		log.Println("Empy query value for queryInfo.Query")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "empy query"})
	}
	query := queryInfo.Query + "%"

	var results []result

	if err := db.Table("persons").Select("healers.id as id, healers.level, persons.id as person_id,persons.first_name,persons.last_name,persons.phone").Joins("inner join healers on healers.person_id = persons.id").Where("UPPER(first_name) LIKE UPPER(?)", query).Or("UPPER(last_name) LIKE UPPER(?)", query).Scan(&results).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(results)
}
