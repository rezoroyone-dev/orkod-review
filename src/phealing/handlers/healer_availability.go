package handlers

import (
	"PranicServer/database"
	"PranicServer/models"
	"PranicServer/utilities"
	"fmt"
	"github.com/gofiber/fiber/v3"
)

// GetHealerAvailability returns availability for a specific healer
func GetHealerAvailability(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal_error"})
	}
	healerID := c.Params("healerID")
	var availabilities []models.HealerAvailability
	if err := db.Where("healer_id = ?", healerID).Find(&availabilities).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal_error"})
	}
	return c.JSON(availabilities)
}

// SaveHealerAvailability saves or updates availability for a healer
func SaveHealerAvailability(c fiber.Ctx) error {
	db := database.GetDB(c)
	healerID := c.Params("healerID")

	var availabilities []models.HealerAvailability
	if err := c.Bind().Body(&availabilities); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// Simple approach: remove old and insert new
	db.Where("healer_id = ?", healerID).Delete(&models.HealerAvailability{})

	for i := range availabilities {
		availabilities[i].HealerID = uint32(parseUint(healerID))
		db.Create(&availabilities[i])
	}

	authUser := c.Locals("user").(*models.SuperUser)
	utilities.RecordAudit(db, authUser, "Update", "Availability", uint32(parseUint(healerID)), fmt.Sprintf("Updated availability for healer ID: %s", healerID))

	return c.JSON(availabilities)
}

type publicHealerSummary struct {
	ID        uint32       `json:"id" gorm:"column:id"`
	PersonID  uint32       `json:"personID" gorm:"column:person_id"`
	Level     models.Level `json:"level" gorm:"column:level"`
	FirstName string       `json:"firstName" gorm:"column:first_name"`
	LastName  string       `json:"lastName" gorm:"column:last_name"`
}

// GetAvailableHealers returns public healer details without contact information.
func GetAvailableHealers(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal_error"})
	}

	var results []publicHealerSummary
	selectStatement := "healers.id, healers.level, persons.id as person_id, persons.first_name, persons.last_name"
	joinStatement := "INNER JOIN healers on healers.person_id = persons.id"
	availabilityJoin := "INNER JOIN healer_availabilities ON healer_availabilities.healer_id = healers.id"

	err := db.Table("persons").
		Select(selectStatement).
		Joins(joinStatement).
		Joins(availabilityJoin).
		Where("healer_availabilities.is_active = ?", true).
		Group("healers.id, healers.level, persons.id, persons.first_name, persons.last_name").
		Scan(&results).Error
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal_error"})
	}

	return c.JSON(results)
}

func parseUint(s string) uint64 {
	// Helper since I don't want to import strconv everywhere for a quick cast
	// In real project use strconv.ParseUint
	var res uint64
	for _, c := range s {
		res = res*10 + uint64(c-'0')
	}
	return res
}
