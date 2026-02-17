package handlers

import (
	"PranicServer/database"
	"PranicServer/models"
	"log"

	"github.com/gofiber/fiber/v2"
)

// GetAuditLogs returns all audit logs for the admin
func GetAuditLogs(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	var logs []models.AuditLog
	if err := db.Order("created_at desc").Find(&logs).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: fetching audit logs: " + err.Error(),
		})
	}

	return c.JSON(logs)
}

// DeleteAuditLog deletes an audit log entry
func DeleteAuditLog(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	id := c.Params("id")
	if err := db.Where("id = ?", id).Delete(&models.AuditLog{}).Error; err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: deleting audit log: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{"status": "deleted", "id": id})
}
