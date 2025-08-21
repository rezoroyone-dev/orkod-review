package models

import (
	"PranicServer/database"
	"PranicServer/logger"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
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
func CreateSchedule(c *fiber.Ctx) error {
	var err error
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var schedule Schedule

	err = c.BodyParser(&schedule)
	logger.CatchJSONError(fiber.StatusBadRequest, c, err, "error parsing schedule")
	if err != nil { // Replaced c.IsAborted()
		return nil // Return nil as error is handled by CatchJSONError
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
	}

	if schedule.CenterID <= 0 {
		err = db.Model(&schedule).Omit("center_id", "center").Create(&schedule).Error
	} else {
		err = db.Create(&schedule).Error
	}
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "error storing a schedule in Database")
	if err != nil { // Replaced c.IsAborted()
		return nil // Return nil as error is handled by CatchJSONError
	}
	return c.JSON(schedule)
}

// GetSchedules .....
func GetSchedules(c *fiber.Ctx) error {
	var err error
	var dateInfo struct {
		Start time.Time `json:"start,string"`
		End   time.Time `json:"end,string"`
	}
	if err = c.BodyParser(&dateInfo); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing schedule date info: " + err.Error()})
	}
	var schedules []Schedule

	schedules, err = GetSchedulesByRange(dateInfo.Start, dateInfo.End)

	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(schedules)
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
func GetFutureSchedules(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var dateInfo struct {
		PersonID uint32    `json:"personId"`
		Start    time.Time `json:"start,string"`
		End      time.Time `json:"end,string"`
	}
	if err := c.BodyParser(&dateInfo); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing schedule date info: " + err.Error()})
	}

	var schedules []Schedule
	err := db.Raw("SELECT * from schedules WHERE id in (SELECT schedule_id FROM persons_schedules WHERE person_id = ?) AND (start_date >= ? AND end_date <= ?)", dateInfo.PersonID, dateInfo.Start, dateInfo.End).Find(&schedules).Error
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	} else {
		return c.JSON(schedules)
	}
}

// GetSchedulesByPersonID .....
func GetSchedulesByPersonID(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var userInfo struct {
		PersonID uint32 `json:"personId"`
	}
	if err := c.BodyParser(&userInfo); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing schedule personID: " + err.Error()})
	}

	var schedules []Schedule
	if err := db.Where("personID = ?", userInfo.PersonID).Find(&schedules).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	} else {
		return c.JSON(schedules)
	}
}

// GetSchedule .....
func GetSchedule(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var schedule Schedule

	if err := db.Find(&schedule).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	} else {
		return c.JSON(schedule)
	}

}

// DeleteSchedule delets a schedule given its id
func DeleteSchedule(c *fiber.Ctx) error {
	var strID = c.Params("id") // Corrected c.Param to c.Params
	if len(strID) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id value is empty"})
	}

	id, err := strconv.ParseUint(strID, 10, 32)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing string id value to uint32" + err.Error()})
	}

	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var schedule Schedule
	if err := db.Where("id = ?", id).First(&schedule).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	if err := db.Delete(&schedule).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(id)

}

// UpdateSchedule ... updates a schedule
func UpdateSchedule(c *fiber.Ctx) error {
	var err error // Declare err at the top of the function
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var schedule Schedule

	if err = c.BodyParser(&schedule); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error parsing schedule: " + err.Error()})
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err = tx.Error; err != nil {
		log.Println("Error: ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error: " + err.Error()})
	}

	var dbSchedule Schedule
	if err = tx.Preload("Attendees").Preload("Meditations").Preload("SicknessNatures").Where("id = ?", schedule.ID).First(&dbSchedule).Error; err != nil {
		log.Println("Error updating a schedule in Database: ", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error updating a schedule in Database: " + err.Error()})
	}

	err = tx.Model(&dbSchedule).Association("Attendees").Delete(&dbSchedule.Attendees).Error // Corrected
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule attendees in Database: ")
	if err != nil {
		return nil // Return nil as error is handled by CatchJSONError
	}

	err = tx.Model(&dbSchedule).Association("Attendees").Replace(&schedule.Attendees).Error // Corrected
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule attendees in Database: ")
	if err != nil {
		return nil // Return nil as error is handled by CatchJSONError
	}

	if len(dbSchedule.Meditations) != 0 {
		err = tx.Model(&dbSchedule).Association("Meditations").Delete(&dbSchedule.Meditations).Error // Corrected
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule meditations in Database: ")
		if err != nil {
			return nil // Return nil as error is handled by CatchJSONError
		}
	}

	err = tx.Model(&dbSchedule).Association("Meditations").Replace(&schedule.Meditations).Error // Corrected
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule meditations in Database: ")
	if err != nil {
		return nil // Return nil as error is handled by CatchJSONError
	}

	if len(dbSchedule.SicknessNatures) != 0 {
		err = tx.Model(&dbSchedule).Association("SicknessNatures").Delete(&dbSchedule.SicknessNatures).Error // Corrected
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule sicknessNatures in Database: ")
		if err != nil {
			return nil // Return nil as error is handled by CatchJSONError
		}
	}

	err = tx.Model(&dbSchedule).Association("SicknessNatures").Replace(&schedule.SicknessNatures).Error // Corrected
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule sicknessNatures in Database: ")
	if err != nil {
		return nil // Return nil as error is handled by CatchJSONError
	}

	if schedule.CenterID <= 0 {
		schedule.CenterID = -1
		err = tx.Model(&Schedule{}).Save(&schedule).Error
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule in Database:")
		if err != nil {
			return nil // Return nil as error is handled by CatchJSONError
		}
	} else {
		err = tx.Save(&schedule).Error
	}
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule in Database:")
	if err != nil {
		return nil // Return nil as error is handled by CatchJSONError
	}

	err = tx.Commit().Error
	if err != nil {
		tx.Rollback()
		log.Println("Error updating a schedule in Database: ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error updating a schedule in Database: " + err.Error()})
	}
	return c.JSON(schedule)
}