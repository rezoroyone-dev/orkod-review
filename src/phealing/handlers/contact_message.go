package handlers

import (
	"PranicServer/database"
	"PranicServer/models"
	"PranicServer/utilities"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3/log"

	"github.com/gofiber/fiber/v3"
)

type contactMessageRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

// SaveContactMessage handles the public submission of a contact form
func SaveContactMessage(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal_error",
		})
	}

	var req contactMessageRequest
	if err := c.Bind().Body(&req); err != nil {
		log.Debug(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid_contact_message",
		})
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	subject := strings.TrimSpace(req.Subject)
	body := strings.TrimSpace(req.Message)
	if name == "" || email == "" || body == "" ||
		utf8.RuneCountInString(name) > 100 || len(email) > 254 ||
		utf8.RuneCountInString(subject) > 200 || utf8.RuneCountInString(body) > 5000 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid_contact_message",
		})
	}
	if addr, err := mail.ParseAddress(email); err != nil || !strings.EqualFold(addr.Address, email) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid_email",
		})
	}

	message := models.ContactMessage{
		Name:      name,
		Email:     email,
		Subject:   subject,
		Message:   body,
		CreatedAt: time.Now(),
		Read:      false,
	}
	if err := db.Create(&message).Error; err != nil {
		log.Debug(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal_error",
		})
	}

	return c.JSON(message)
}

// GetContactMessages returns all contact messages for the admin
func GetContactMessages(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	var messages []models.ContactMessage
	if err := db.Order("created_at desc").Find(&messages).Error; err != nil {
		log.Debug(err)
		return utilities.RespondDBError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(messages)
}

// DeleteContactMessage deletes a contact message
func DeleteContactMessage(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	id := c.Params("id")
	if err := db.Where("id = ?", id).Delete(&models.ContactMessage{}).Error; err != nil {
		log.Debug(err)
		return utilities.RespondDBError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{"status": "deleted", "id": id})
}

// MarkContactMessageAsRead marks a message as read
func MarkContactMessageAsRead(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	id := c.Params("id")
	if err := db.Model(&models.ContactMessage{}).Where("id = ?", id).Update("read", true).Error; err != nil {
		log.Debug(err)
		return utilities.RespondDBError(c, err, fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{"status": "updated", "id": id})
}
