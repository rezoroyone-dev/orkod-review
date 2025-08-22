package models

import (
	"PranicServer/database"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/jinzhu/gorm"
)

// Person is the database table
type Person struct {
	//gorm.Model
	ID        uint32 `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	FirstName string `json:"firstName" gorm:"column:first_name;unique_index:uq_firstName_lastName;not null"`
	LastName  string `json:"lastName" gorm:"column:last_name;unique_index:uq_firstName_lastName;not null"`
	IsStaff   bool   `json:"isStaff" gorm:"column:is_staff;not null"`
	IsActive  bool   `json:"isActive" gorm:"column:is_active;not null"`

	Phone        string     `json:"phone" gorm:"column:phone;not null"`
	Email        string     `json:"email"`
	BloodGroup   string     `json:"bloodGroup" gorm:"column:blood_group"`
	City         string     `json:"city"`
	CivileStatus string     `json:"civilState" gorm:"column:civil_state"`
	BirthDate    string     `json:"birthDate" gorm:"column:birth_date;DEFAULT:''"`
	Address      string     `json:"address"`
	FolderNumber string     `json:"folderNumber" gorm:"column:folder_number"`
	Schedules    []Schedule `json:"schedules" gorm:"many2many:persons_schedules"`
	// PersonsSchedules []PersonSchedule `gorm:"foreignkey:PersonID;association_foreignkey:ID"`
	Treatments []Treatment `gorm:"foreignkey:PersonID;association_foreignkey:ID"`
	//BirthDate    time.Time   	`json:"birthDate,string" gorm:"DEFAULT:''"`
	Weight string `json:"weight"`
	Height string `json:"height"`
}

// TableName sets the table name
func (Person) TableName() string {
	return "persons"
}

// DeletePerson ....
func DeletePerson(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}
	id := c.Params("id")
	var person Person
	err := db.Where("id = ?", id).First(&person).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	ok, err := okToDelete(person)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if ok {
		db.Unscoped().Delete(person)
	} else {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "SQL error,Failed to delete person as it has other related entries in other tables",
		})
	}
	return c.JSON(fiber.Map{"id #" + id: "deleted"})
}

// okToDelete performs pre delete validation checks, if person has entries in any of these tables: Treatment, Documents, schedule,Healer etc...
func okToDelete(person Person) (bool, error) {
	db := database.GetConnection()
	var treatment Treatment
	var schedule Schedule
	var document Document
	var healer Healer

	err := db.Where("person_id = ?", person.ID).First(&treatment).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		return false, err
	}
	err = db.Where("person_id = ?", person.ID).First(&schedule).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		return false, err
	}
	err = db.Where("person_id = ?", person.ID).First(&document).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		return false, err
	}

	err = db.Where("person_id = ?", person.ID).First(&healer).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		return false, err
	}

	if treatment.ID > 0 || schedule.ID > 0 || document.ID > 0 || healer.ID > 0 {
		return false, nil
	}
	return true, nil
}

// UpdatePerson ....
func UpdatePerson(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}
	var person Person
	id := c.Params("id")

	if err := db.Where("id = ?", id).First(&person).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	if err := c.BodyParser(&person); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Unable to bind incoming user information: " + err.Error(),
		})
	}

	// Checking if same user exists before based on firstName and lastName
	var existingPerson Person
	firstName := person.FirstName
	lastName := person.LastName

	err := db.Where("UPPER(first_name) LIKE UPPER(?) AND UPPER(last_name) LIKE UPPER(?) AND id != ?", firstName, lastName, id).First(&existingPerson).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if existingPerson.ID > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "person will not be updated as an existing one has the same first and last name",
		})
	}

	err = db.Save(&person).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(person)
}

// CreatePerson ....
func CreatePerson(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}
	var person Person

	if err := c.BodyParser(&person); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ERROR: parsing person data: " + err.Error(),
		})
	}

	// Checking if same user exists before based on firstName and lastName
	var existingPerson Person
	firstName := person.FirstName
	lastName := person.LastName

	err := db.Model(&Person{}).Where("UPPER(first_name) LIKE UPPER(?) AND UPPER(last_name) LIKE UPPER(?)", firstName, lastName).First(&existingPerson).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if existingPerson.ID > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "New person will not be added as an existing one has the same first and last name",
		})
	}

	if creationError := db.Create(&person).Error; creationError != nil {
		log.Println(creationError)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ERROR: storing person data in Database:" + creationError.Error(),
		})
	}
	return c.JSON(person)
}

// GetPerson ...
func GetPerson(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not access database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}
	id := c.Params("id")
	var person Person
	if err := db.Where("id = ?", id).First(&person).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(person)
}

// GetPersons .....
func GetPersons(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}
	var persons []Person
	if err := db.Find(&persons).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(persons)
}

// Search .....
func Search(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	type QueryInfo struct {
		Query string `json:"query"`
	}
	var queryInfo QueryInfo

	if err := c.BodyParser(&queryInfo); err != nil {
		log.Println("Error parsing search query: ", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error parsing search query: " + err.Error(),
		})
	}

	if len(queryInfo.Query) == 0 {
		log.Println("empty query")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "empty query"})
	}
	query := queryInfo.Query + "%"
	var persons []Person
	if err := db.Where("UPPER(first_name) LIKE UPPER(?)", query).Or("UPPER(last_name) LIKE UPPER(?)", query).Find(&persons).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(persons)
}

/*
// Test  .....
func getDBConnection(c *fiber.Ctx) *gorm.DB {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return nil
	}
	// c.JSON(200, "Success: Operation completed successfully")
	return db
}
*/
