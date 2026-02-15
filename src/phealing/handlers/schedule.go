package handlers

import (
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/models"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// CreateSchedule ....
func CreateSchedule(c *fiber.Ctx) error {
	var err error
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var schedule models.Schedule

	err = c.BodyParser(&schedule)
	if err != nil {
		log.Printf("CreateSchedule BodyParser error: %v, Body: %s", err, string(c.Body()))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing schedule: " + err.Error()})
	}

	// setting schedule nice color
	var colorInfo struct {
		BgColor string `json:"bgColor"  gorm:"column:bg_color"`
	}

	db.Raw("SELECT bg_color FROM schedules WHERE ID = ( SELECT MAX(ID) FROM schedules)").Scan(&colorInfo)
	if colorInfo.BgColor != "" {
		var colorIndex int = 0
		var numberOfColors int = len(models.SchedulesBgColors)
		for i := 0; i < numberOfColors; i++ {
			if models.SchedulesBgColors[i] == colorInfo.BgColor {
				if i >= numberOfColors-1 {
					colorIndex = 0
				} else {
					colorIndex = i + 1
				}
				break
			}
		}
		schedule.BgColor = models.SchedulesBgColors[colorIndex]
	}

	if schedule.CenterID <= 0 {
		err = db.Model(&schedule).Omit("center_id", "center").Create(&schedule).Error
	} else {
		err = db.Create(&schedule).Error
	}
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "error storing a schedule in Database")
	if err != nil {
		return nil
	}
	return c.JSON(schedule)
}

// GetSchedules .....
func GetSchedules(c *fiber.Ctx) error {
	var err error
	var dateInfo struct {
		Start time.Time `json:"start"`
		End   time.Time `json:"end"`
	}
	if err = c.BodyParser(&dateInfo); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing schedule date info: " + err.Error()})
	}
	var schedules []models.Schedule

	schedules, err = GetSchedulesByRange(dateInfo.Start, dateInfo.End)

	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(schedules)
}

// GetSchedulesByRange returns the schedules for a specific range
func GetSchedulesByRange(startDate time.Time, endDate time.Time) ([]models.Schedule, error) {
	var err error = nil
	var schedules []models.Schedule

	db := database.GetConnection()
	if db == nil {
		err = errors.New("ERROR: Can not acess database, please try again later")
		return schedules, err
	}

	err = db.Preload("Healers").Preload("Attendees").Preload("Meditations").Preload("Center").Preload("SicknessNatures").Where("start_date >= ? AND end_date <= ?", startDate, endDate).Find(&schedules).Error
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
		Start    time.Time `json:"start"`
		End      time.Time `json:"end"`
	}
	if err := c.BodyParser(&dateInfo); err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing schedule date info: " + err.Error()})
	}

	var schedules []models.Schedule
	err := db.Preload("Healers").Raw("SELECT * from schedules WHERE id in (SELECT schedule_id FROM persons_schedules WHERE person_id = ?) AND (start_date >= ? AND end_date <= ?)", dateInfo.PersonID, dateInfo.Start, dateInfo.End).Find(&schedules).Error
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

	var schedules []models.Schedule
	if err := db.Preload("Healers").Where("personID = ?", userInfo.PersonID).Find(&schedules).Error; err != nil {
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
	var schedule models.Schedule

	if err := db.Find(&schedule).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	} else {
		return c.JSON(schedule)
	}

}

// DeleteSchedule delets a schedule given its id
func DeleteSchedule(c *fiber.Ctx) error {
	var strID = c.Params("id")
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
	var schedule models.Schedule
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
	var err error
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}
	var schedule models.Schedule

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

	var dbSchedule models.Schedule
	if err = tx.Preload("Healers").Preload("Attendees").Preload("Meditations").Preload("SicknessNatures").Where("id = ?", schedule.ID).First(&dbSchedule).Error; err != nil {
		log.Println("Error updating a schedule in Database: ", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Error updating a schedule in Database: " + err.Error()})
	}

	err = tx.Model(&dbSchedule).Association("Healers").Clear().Error
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule healers in Database: ")
	if err != nil {
		return nil
	}

	err = tx.Model(&dbSchedule).Association("Healers").Replace(&schedule.Healers).Error
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule healers in Database: ")
	if err != nil {
		return nil
	}

	err = tx.Model(&dbSchedule).Association("Attendees").Clear().Error
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule attendees in Database: ")
	if err != nil {
		return nil
	}

	err = tx.Model(&dbSchedule).Association("Attendees").Replace(&schedule.Attendees).Error
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule attendees in Database: ")
	if err != nil {
		return nil
	}

	if len(dbSchedule.Meditations) != 0 {
		err = tx.Model(&dbSchedule).Association("Meditations").Delete(&dbSchedule.Meditations).Error
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule meditations in Database: ")
		if err != nil {
			return nil
		}
	}

	err = tx.Model(&dbSchedule).Association("Meditations").Replace(&schedule.Meditations).Error
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule meditations in Database: ")
	if err != nil {
		return nil
	}

	if len(dbSchedule.SicknessNatures) != 0 {
		err = tx.Model(&dbSchedule).Association("SicknessNatures").Delete(&dbSchedule.SicknessNatures).Error
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule sicknessNatures in Database: ")
		if err != nil {
			return nil
		}
	}

	err = tx.Model(&dbSchedule).Association("SicknessNatures").Replace(&schedule.SicknessNatures).Error
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule sicknessNatures in Database: ")
	if err != nil {
		return nil
	}

	if schedule.CenterID <= 0 {
		schedule.CenterID = -1
		err = tx.Model(&models.Schedule{}).Save(&schedule).Error
		logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule in Database:")
		if err != nil {
			return nil
		}
	} else {
		err = tx.Save(&schedule).Error
	}
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Error updating a schedule in Database:")
	if err != nil {
		return nil
	}

	err = tx.Commit().Error
	if err != nil {
		tx.Rollback()
		log.Println("Error updating a schedule in Database: ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error updating a schedule in Database: " + err.Error()})
	}
	return c.JSON(schedule)
}
