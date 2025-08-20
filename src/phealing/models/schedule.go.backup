package models

import (
	"PranicServer/database"
	"PranicServer/logger"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strconv"

	// "log"
	"time"

	"github.com/gin-gonic/gin"
	//	_ "github.com/go-sql-driver/mysql"
)

// Schedule is the database table
type Schedule struct {
	// gorm.Model
	ID              uint32           `json:"id,string" gorm:"primary_key;AUTO_INCREMENT"`
	HealerID        uint32           `json:"healerID" gorm:"column:healer_id;not null;REFERENCES healers(id)"`
	CalendarID      uint32           `json:"calendarID,string" gorm:"column:calendar_id;DEFAULT:1"`
	CenterID        int              `json:"centerID" gorm:"column:center_id;REFERENCES centers(id);DEFAULT:-1"`
	Center          Center           `json:"center"`
	StartDate       time.Time        `json:"start,string" gorm:"column:start_date;not null"`
	EndDate         time.Time        `json:"end,string" gorm:"column:end_date;not null"`
	Title           string           `json:"title" gorm:"not null"`
	Busy            bool             `json:"busy" gorm:"DEFAULT:false"`
	IsLocal         bool             `json:"isLocal" gorm:"column:is_local;not null"`
	Category        string           `json:"category" gorm:"DEFAULT:'time'"`
	DueDateClass    string           `json:"dueDateClass" gorm:"column:due_date_class"`
	Guide           uint32           `json:"guide"  gorm:"DEFAULT:0"`
	Attendees       []Person         `json:"attendees" gorm:"many2many:persons_schedules;REFERENCES persons_schedules(schedule_id);not null"`
	Meditations     []Meditation     `json:"meditations" gorm:"many2many:schedules_meditations;REFERENCES schedules_meditations(schedule_id)"`
	SicknessNatures []SicknessNature `json:"sicknessNatures" gorm:"many2many:schedules_sickness_natures;REFERENCES schedules_sickness_natures(schedule_id)"`
	BgColor         string           `json:"bgColor"  gorm:"column:bg_color;DEFAULT:'green'"`
	Color           string           `json:"color"  gorm:"column:color;DEFAULT:'white'"`
	// Healer       Healer       `json:"healer" gorm:"column:healer;REFERENCES healers(id);not null"`
	// Location     string       `json:"location" gorm:"not null"`
	// PersonsSchedules []PersonSchedule `gorm:"foreignkey:ScheduleID;association_foreignkey:ID"`
	// IsAllDay     bool      `json:"isAllDay" gorm:"column:isAllDay;DEFAULT:false"`
	//FirstName    string    `json:"firstName"`
	//City         string    `json:"city"`
	//Attendees    []string  `json:"attendees"`
	// UserId   int `sql:"type:bigint REFERENCES users(id)"`
	/*
		CREATE TABLE foo(
		    id INTEGER PRIMARY KEY NOT NULL,
		    foo_col INTEGER NOT NULL
		);
		CREATE TABLE bar(
		    id INTEGER PRIMARY KEY NOT NULL,
		    bar_col TEXT NOT NULL
		);
		CREATE TABLE foobar(
		    foo_id INTEGER,
		    bar_id INTEGER,
		    FOREIGN KEY(foo_id) REFERENCES foo(id) ON DELETE CASCADE,
		    FOREIGN KEY(bar_id) REFERENCES bar(id) ON DELETE CASCADE
		);
		CREATE INDEX fooindex ON foobar(foo_id);
		CREATE INDEX tagindex ON foobar(tag_id);

		// other example
		CREATE TABLE "LESSONS"
		(
		    "LESSONID"  INTEGER PRIMARY KEY NOT NULL,
		    "MODULEID"  INTEGER REFERENCES MODULES(MODULEID),
		    "STUDENTID" INTEGER REFERENCES STUDENTS(STUDENTID)
		);
	*/
}

// SchedulesBgColors represents the background colors for schedules
var SchedulesBgColors []string = []string{"red", "blue", "green", "magenta", "orange", "purple", "black"}

// PersonSchedule join table for the manytomany relation between Person and Schedule tables
type PersonSchedule struct {
	PersonID   uint32 `json:"personID"   gorm:"column:person_id;not null"`
	ScheduleID uint32 `json:"scheduleID" gorm:"column:schedule_id;not null"`
}

//TableName sets the table name
func (PersonSchedule) TableName() string {
	return "persons_schedules"
}

// ScheduleMeditation join table for the manytomany relation between Schedule and Meditation tables
type ScheduleMeditation struct {
	ScheduleID   uint32 `json:"scheduleID" gorm:"column:schedule_id;not null"`
	MeditationID uint32 `json:"meditationID"   gorm:"column:meditation_id;not null"`
}

//TableName sets the table name
func (ScheduleMeditation) TableName() string {
	return "schedules_meditations"
}

// ScheduleSicknessNature join table for the manytomany relation between Schedule and SicknessNature tables
type ScheduleSicknessNature struct {
	SicknessNatureID uint32 `json:"sicknessNatureID"   gorm:"column:sickness_nature_id;not null"`
	ScheduleID       uint32 `json:"scheduleID" gorm:"column:schedule_id;not null"`
}

//TableName sets the table name
func (ScheduleSicknessNature) TableName() string {
	return "schedules_sickness_natures"
}

// CreateSchedule ....
func CreateSchedule(c *gin.Context) {
	var err error
	//c.GetRawData() // to view request provided data
	// inspectData(c)

	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var schedule Schedule

	err = c.BindJSON(&schedule)
	logger.CatchJSONError(http.StatusBadRequest, c, err, "error parsing schedule")
	if c.IsAborted() {
		return
	}

	// setting schedule nice color
	var colorInfo struct {
		BgColor string `json:"bgColor"  gorm:"column:bg_color"`
	}

	db.Raw("SELECT bg_color FROM schedules WHERE ID = ( SELECT MAX(ID) FROM schedules)").Scan(&colorInfo)
	if colorInfo.BgColor != "" {
		var colorIndex int = 0
		var numberOfColors int = len(SchedulesBgColors)
		for i := 0; i < numberOfColors; i++ {
			if SchedulesBgColors[i] == colorInfo.BgColor {
				if i >= numberOfColors-1 {
					colorIndex = 0
				} else {
					colorIndex = i + 1
				}
				break
			}
		}
		schedule.BgColor = SchedulesBgColors[colorIndex]
		// db.Save(&schedule)
	}

	// layout := "2006-01-02T15:04:05.000Z"
	// fmt.Println(schedule.StartTime.Format(layout))

	if schedule.CenterID <= 0 {
		err = db.Model(&schedule).Omit("center_id", "center").Create(&schedule).Error
	} else {
		err = db.Create(&schedule).Error
	}
	logger.CatchJSONError(http.StatusInternalServerError, c, err, "error storing a schedule in Database")
	if c.IsAborted() {
		return
	}
	/*
		fmt.Println(schedule.StartTime.Format(time.ANSIC))
		fmt.Println(schedule.StartTime.Format(time.UnixDate))
		fmt.Println(schedule.StartTime.Format(time.RFC3339))
		fmt.Println(schedule.StartTime.Format(time.RFC1123))
		fmt.Println(schedule.StartTime.Format(time.RFC1123Z))
		fmt.Println(schedule.StartTime.Format(time.RFC3339Nano))
		fmt.Println(schedule.StartTime.Format(time.RFC822))
		fmt.Println(schedule.StartTime.Format(time.RFC822Z))
		fmt.Println(schedule.StartTime.Format(time.RFC850))
	*/
	c.JSON(200, schedule)
}

// GetSchedules .....
func GetSchedules(c *gin.Context) {
	var err error
	// db := database.GetConnection()
	// if db == nil {
	// 	c.JSON(500, "ERROR: Can not acess database, please try again later")
	// 	return
	// }

	// defer db.Close()
	var dateInfo struct {
		Start time.Time `json:"start,string"`
		End   time.Time `json:"end,string"`
	}
	if err = c.BindJSON(&dateInfo); err != nil {
		log.Println(err)
		c.JSON(400, "error parsing schedule date info: "+err.Error())
		return
	}
	var schedules []Schedule

	schedules, err = GetSchedulesByRange(dateInfo.Start, dateInfo.End)

	if err != nil {
		log.Println(err)
		c.JSON(500, err.Error())
		return
	}
	c.JSON(200, schedules)
}

// GetSchedulesByRange returns the schedules for a specific range
func GetSchedulesByRange(startDate time.Time, endDate time.Time) ([]Schedule, error) {
	var err error = nil
	var schedules []Schedule

	db := database.GetConnection()
	if db == nil {
		err = errors.New("ERROR: Can not acess database, please try again later")
		return schedules, err
	}

	err = db.Preload("Attendees").Preload("Meditations").Preload("Center").Preload("SicknessNatures").Where("start_date >= ? AND end_date <= ?", startDate, endDate).Find(&schedules).Error
	if err != nil {
		return schedules, err
	}
	return schedules, err
}

// GetFutureSchedules .....
func GetFutureSchedules(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var dateInfo struct {
		PersonID uint32    `json:"personId"`
		Start    time.Time `json:"start,string"`
		End      time.Time `json:"end,string"`
	}
	if err := c.BindJSON(&dateInfo); err != nil {
		log.Println(err)
		c.JSON(400, "error parsing schedule date info: "+err.Error())
		return
	}

	var schedules []Schedule
	//err := db.Where("person_id = ? AND (start_date >= ? AND end_date <= ?)", dateInfo.PersonID, dateInfo.Start, dateInfo.End).Find(&schedules).Error
	err := db.Raw("SELECT * from schedules WHERE id in (SELECT schedule_id FROM persons_schedules WHERE person_id = ?) AND (start_date >= ? AND end_date <= ?)", dateInfo.PersonID, dateInfo.Start, dateInfo.End).Find(&schedules).Error
	if err != nil {
		log.Println(err)
		c.JSON(500, err.Error())
		fmt.Println(err)
	} else {
		c.JSON(200, schedules)
	}
}

// GetSchedulesByPersonID .....
func GetSchedulesByPersonID(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var userInfo struct {
		PersonID uint32 `json:"personId"`
	}
	if err := c.BindJSON(&userInfo); err != nil {
		log.Println(err)
		c.JSON(400, "error parsing schedule personID: "+err.Error())
		return
	}
	// fmt.Println("personId = ", userInfo.PersonID)

	var schedules []Schedule
	if err := db.Where("personID = ?", userInfo.PersonID).Find(&schedules).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
	} else {
		c.JSON(200, schedules)
	}
}

// GetSchedule .....
func GetSchedule(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var schedule Schedule

	if err := db.Find(&schedule).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
	} else {
		c.JSON(200, schedule)
	}

}

// DeleteSchedule delets a schedule given its id
func DeleteSchedule(c *gin.Context) {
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
	var schedule Schedule
	/*
		if err := c.BindJSON(&id); err != nil {
			c.JSON(400, "error parsing schedule id: "+err.Error())
			fmt.Println(err)
			return
		}
	*/
	if err := db.Where("id = ?", id).First(&schedule).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
		return
	}
	/*
	  // Update - update product's price to 2000
	  db.Model(&product).Update("Price", 2000)
	*/
	// Delete schedule
	if err := db.Delete(&schedule).Error; err != nil {
		log.Println(err)
		c.JSON(400, err.Error())
		fmt.Println(err)
		return
	}
	c.JSON(200, id)

}

// UpdateSchedule ... updates a schedule
func UpdateSchedule(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var schedule Schedule

	if err := c.BindJSON(&schedule); err != nil {
		log.Println(err)
		c.JSON(400, "Error parsing schedule: "+err.Error())
		fmt.Println("Error parsing schedule: ", err)
		return
	}

	// Note the use of tx as the database handle once you are within a transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Error; err != nil {
		log.Println("Error: ", err)
		c.AbortWithStatusJSON(500, "Error: "+err.Error())
		return
	}

	/*
		DB.Preload("Friends").First(&user, "id = ?", 1)
		DB.Model(&user).Association("Friends").Append(&User{Name: "friend1"}, &User{Name: "friend2"})
		DB.Model(&user).Association("Friends").Delete(&User{Name: "friend2"})
		DB.Model(&user).Association("Friends").Replace(&User{Name: "new friend"})
		DB.Model(&user).Association("Friends").Clear()
		DB.Model(&user).Association("Friends").Count()
	*/

	// if err := db.Save(&schedule).Error; err != nil {
	var dbSchedule Schedule
	if err := tx.Preload("Attendees").Preload("Meditations").Preload("SicknessNatures").Where("id = ?", schedule.ID).First(&dbSchedule).Error; err != nil {
		log.Println("Error updating a schedule in Database: ", err)
		c.AbortWithStatusJSON(400, "Error updating a schedule in Database: "+err.Error())
		return
	}

	// updating the schedule attendees
	err := tx.Model(&dbSchedule).Association("Attendees").Delete(&dbSchedule.Attendees).Error
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Error updating a schedule attendees in Database: ")
	if c.IsAborted() {
		return
	}

	err = tx.Model(&dbSchedule).Association("Attendees").Replace(&schedule.Attendees).Error
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Error updating a schedule attendees in Database: ")
	if c.IsAborted() {
		return
	}

	// updating the schedule meditations
	if len(dbSchedule.Meditations) != 0 {
		err = tx.Model(&dbSchedule).Association("Meditations").Delete(&dbSchedule.Meditations).Error
		logger.CatchJSONError(http.StatusBadRequest, c, err, "Error updating a schedule meditations in Database: ")
		if c.IsAborted() {
			return
		}
	}

	err = tx.Model(&dbSchedule).Association("Meditations").Replace(&schedule.Meditations).Error
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Error updating a schedule meditations in Database: ")
	if c.IsAborted() {
		return
	}

	// updating the schedule sicknessNatures
	if len(dbSchedule.SicknessNatures) != 0 {
		err = tx.Model(&dbSchedule).Association("SicknessNatures").Delete(&dbSchedule.SicknessNatures).Error
		logger.CatchJSONError(http.StatusBadRequest, c, err, "Error updating a schedule sicknessNatures in Database: ")
		if c.IsAborted() {
			return
		}
	}

	err = tx.Model(&dbSchedule).Association("SicknessNatures").Replace(&schedule.SicknessNatures).Error
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Error updating a schedule sicknessNatures in Database: ")
	if c.IsAborted() {
		return
	}

	if schedule.CenterID <= 0 { //check if the value
		schedule.CenterID = -1
		// err = tx.Model(&Schedule{}).Omit("center_id", "center").Save(&schedule).Error
		err = tx.Model(&Schedule{}).Save(&schedule).Error
		logger.CatchJSONError(http.StatusBadRequest, c, err, "Error updating a schedule in Database:")
		if c.IsAborted() {
			return
		}
		// err = tx.Raw("UPDATE schedules SET center_id = NULL WHERE id = ?", schedule.ID).Error
		// err = tx.Model(&schedule).Select("center_id").Updates(map[string]interface{}{"center_id": nil}).Error
		// err = tx.Model(&schedule).Select("center_id").Updates(map[string]interface{}{"center_id": -1}).Error
	} else {
		err = tx.Save(&schedule).Error
	}
	logger.CatchJSONError(http.StatusBadRequest, c, err, "Error updating a schedule in Database:")
	if c.IsAborted() {
		return
	}

	err = tx.Commit().Error
	if err != nil {
		tx.Rollback()
		log.Println("Error updating a schedule in Database: ", err)
		c.JSON(500, "Error updating a schedule in Database: "+err.Error())
		return
	}
	c.JSON(200, schedule)
}

/*
// GetSchedules .....
func GetSchedules(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()
	var schedules []Schedule

	if err := db.Find(&schedules).Error; err != nil {
		c.JSON(400, err.Error())
		fmt.Println(err)
	} else {
		c.JSON(200, schedules)
	}

}
*/

// to ve used for debug purpose only as it will erase the request body after reading
func inspectData(c *gin.Context) {
	x, _ := ioutil.ReadAll(c.Request.Body)
	fmt.Printf("%s", string(x))
	c.JSON(http.StatusOK, c)
}
