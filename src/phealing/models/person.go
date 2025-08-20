package models

import (
	"PranicServer/database"
	"PranicServer/logger"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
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
}

//TableName sets the table name
func (Person) TableName() string {
	return "persons"
}

// DeletePerson ....
func DeletePerson(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	id := c.Params.ByName("id")
	var person Person
	err := db.Where("id = ?", id).First(&person).Error
	if err != nil {
		log.Println(err)
		c.AbortWithError(http.StatusNotFound, err)
		return
	}

	log.Println(err)
	ok, err := okToDelete(person)
	if err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, err.Error())
		return
	}

	if ok {
		db.Unscoped().Delete(person)
	} else {
		c.AbortWithError(http.StatusConflict, errors.New("SQL error,Failed to delete healer as it has other related entries in other tables"))
		return
	}
	c.JSON(200, gin.H{"id #" + id: "deleted"})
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
func UpdatePerson(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var person Person
	id := c.Params.ByName("id")

	if err := db.Where("id = ?", id).First(&person).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(404, err)
		return
	}

	err := c.BindJSON(&person)
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Unable to bind incoming user information")
	if c.IsAborted() {
		return
	}

	// Checking if same user exists before based on firstName and lastName
	var existingPerson Person
	firstName := person.FirstName
	lastName := person.LastName

	err = db.Where("UPPER(first_name) LIKE UPPER(?) AND UPPER(last_name) LIKE UPPER(?) AND id != ?", firstName, lastName, id).First(&existingPerson).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		log.Println(err)
		c.AbortWithStatusJSON(400, err.Error())
		return
	}

	if existingPerson.ID > 0 {
		c.AbortWithStatusJSON(400, "person will not be updated as an existing one has the same first and last name")
		return
	}

	err = db.Save(&person).Error
	if err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(200, person)
}

// CreatePerson ....
func CreatePerson(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var person Person

	if err := c.BindJSON(&person); err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(402, "ERROR: parsing person data: "+err.Error())
		return
	}
	/*
		birthDate := c.PostForm("birthDate")
		if birthDate == "" {
			person.BirthDate = ""
		}
	*/
	// layout := "2006-01-02T15:04:05.000Z"
	// fmt.Println(schedule.StartTime.Format(layout))

	// Checking if same user exists before based on firstName and lastName
	var existingPerson Person
	firstName := person.FirstName
	lastName := person.LastName

	err := db.Model(&Person{}).Where("UPPER(first_name) LIKE UPPER(?) AND UPPER(last_name) LIKE UPPER(?)", firstName, lastName).First(&existingPerson).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		log.Println(err)
		c.AbortWithStatusJSON(400, err)
		return
	}

	if existingPerson.ID > 0 {
		c.AbortWithStatusJSON(400, "New person will not be added as an existing one has the same first and last name")
		return
	}

	if creationError := db.Create(&person).Error; creationError != nil {
		log.Println(creationError)
		c.AbortWithStatusJSON(402, "ERROR: storing person data in Database:"+creationError.Error())
		return
	}
	c.JSON(200, person)
}

// GetPerson ...
func GetPerson(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	id := c.Params.ByName("id")
	var person Person
	if err := db.Where("id = ?", id).First(&person).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(404, err)
		return
	}
	c.JSON(200, person)
}

// GetPersons .....
func GetPersons(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var persons []Person
	if err := db.Find(&persons).Error; err != nil {
		log.Println(err)
		// c.AbortWithStatus(404)
		c.AbortWithStatusJSON(400, err.Error())
		return
	}
	c.JSON(200, persons)
}

// Search .....
func Search(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.AbortWithStatusJSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()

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
	//query := "%" + queryInfo.Query + "%"
	query := queryInfo.Query + "%"
	var persons []Person
	if err := db.Where("UPPER(first_name) LIKE UPPER(?)", query).Or("UPPER(last_name) LIKE UPPER(?)", query).Find(&persons).Error; err != nil {
		log.Println(err)
		c.AbortWithStatusJSON(400, err.Error())
		return
	}
	c.JSON(200, persons)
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
