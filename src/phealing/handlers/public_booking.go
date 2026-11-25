package handlers

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"PranicServer/database"
	"PranicServer/models"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

const (
	errCodeInvalidBookingRequest = "Invalid_booking_request"
	errCodeInvalidAttendee       = "Invalid_attendee"
	errCodeInvalidEmail          = "Invalid_email"
)

const (
	maxPublicBookingAttendees = 5
	maxPublicBookingTitleLen  = 160
	maxPublicNameLen          = 100
	maxPublicEmailLen         = 254
	maxPublicPhoneLen         = 40
)

type publicBookingHealerRef struct {
	ID uint32 `json:"id"`
}

type publicBookingAttendee struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

type publicBookingRequest struct {
	Healers   []publicBookingHealerRef `json:"healers"`
	Start     time.Time                `json:"start"`
	End       time.Time                `json:"end"`
	Title     string                   `json:"title"`
	Attendees []publicBookingAttendee  `json:"attendees"`
	Consent   bool                     `json:"consent"`
}

func publicBookingHealerIDsFromRefs(refs []publicBookingHealerRef) ([]uint32, error) {
	healers := make([]models.Healer, 0, len(refs))
	for _, ref := range refs {
		healers = append(healers, models.Healer{ID: ref.ID})
	}
	return publicBookingHealerIDs(healers)
}

func normalizePublicAttendees(input []publicBookingAttendee) ([]models.Person, error) {
	if len(input) == 0 || len(input) > maxPublicBookingAttendees {
		return nil, vErr(errCodeInvalidAttendee)
	}
	attendees := make([]models.Person, 0, len(input))
	for _, a := range input {
		first := strings.TrimSpace(a.FirstName)
		last := strings.TrimSpace(a.LastName)
		email := strings.ToLower(strings.TrimSpace(a.Email))
		phone := strings.TrimSpace(a.Phone)

		if first == "" || utf8.RuneCountInString(first) > maxPublicNameLen || utf8.RuneCountInString(last) > maxPublicNameLen {
			return nil, vErr(errCodeInvalidAttendee)
		}
		if email == "" && phone == "" {
			return nil, vErr(errCodeContactRequired)
		}
		if len(email) > maxPublicEmailLen || len(phone) > maxPublicPhoneLen {
			return nil, vErr(errCodeInvalidAttendee)
		}
		if email != "" {
			addr, err := mail.ParseAddress(email)
			if err != nil || !strings.EqualFold(addr.Address, email) {
				return nil, vErr(errCodeInvalidEmail)
			}
		}

		attendees = append(attendees, models.Person{
			FirstName: first,
			LastName:  last,
			Email:     email,
			Phone:     phone,
			IsActive:  true,
			IsStaff:   false,
		})
	}
	return attendees, nil
}

func normalizePublicBookingTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "Healing session"
	}
	if utf8.RuneCountInString(title) > maxPublicBookingTitleLen {
		return "", vErr(errCodeInvalidBookingRequest)
	}
	return title, nil
}

func (r publicBookingRequest) toSchedule(now time.Time) (models.Schedule, error) {
	if !r.Consent {
		return models.Schedule{}, vErr(errCodeConsentRequired)
	}
	if err := validateBookingTimes(r.Start, r.End, now); err != nil {
		return models.Schedule{}, err
	}
	ids, err := publicBookingHealerIDsFromRefs(r.Healers)
	if err != nil {
		return models.Schedule{}, err
	}
	attendees, err := normalizePublicAttendees(r.Attendees)
	if err != nil {
		return models.Schedule{}, err
	}
	title, err := normalizePublicBookingTitle(r.Title)
	if err != nil {
		return models.Schedule{}, err
	}
	healers := make([]models.Healer, 0, len(ids))
	for _, id := range ids {
		healers = append(healers, models.Healer{ID: id})
	}
	return models.Schedule{
		Title:        title,
		StartDate:    r.Start,
		EndDate:      r.End,
		Healers:      healers,
		Attendees:    attendees,
		Busy:         true,
		IsLocal:      true,
		Category:     "time",
		Status:       models.ScheduleStatusPending,
		ConsentGiven: r.Consent,
	}, nil
}

func writePublicBookingError(c fiber.Ctx, err error) error {
	status := fiber.StatusBadRequest
	code := "Internal_error"
	var ve *validationError
	if errors.As(err, &ve) {
		code = ve.code
		switch ve.code {
		case errCodeSlotAlreadyBooked, errCodeHealerNotBookable, errCodeNoAvailabilityForDay:
			status = fiber.StatusConflict
		}
	} else {
		log.Warnf("public booking failed: %v", err)
	}
	return c.Status(status).JSON(fiber.Map{"error": code})
}

func CreatePublicBooking(c fiber.Ctx) error {
	db := database.GetDB(c)
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal_error"})
	}

	var req publicBookingRequest
	if err := c.Bind().Body(&req); err != nil {
		return writePublicBookingError(c, vErr(errCodeInvalidBookingRequest))
	}

	schedule, err := req.toSchedule(time.Now())
	if err != nil {
		return writePublicBookingError(c, err)
	}

	tx := db.Begin()
	if tx.Error != nil {
		return writePublicBookingError(c, tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := lockBookingIdentity(tx, schedule.Attendees); err != nil {
		tx.Rollback()
		return writePublicBookingError(c, err)
	}
	alreadyBooked, err := hasUpcomingBooking(tx, schedule.Attendees)
	if err != nil {
		tx.Rollback()
		return writePublicBookingError(c, err)
	}
	if alreadyBooked {
		tx.Rollback()
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Already_has_upcoming_booking"})
	}
	if err := validatePublicBooking(tx, &schedule); err != nil {
		tx.Rollback()
		return writePublicBookingError(c, err)
	}
	if err := persistSchedule(tx, &schedule); err != nil {
		tx.Rollback()
		return writePublicBookingError(c, err)
	}
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return writePublicBookingError(c, err)
	}

	if err := db.Preload("Healers.Person").Preload("Center").First(&schedule, schedule.ID).Error; err != nil {
		log.Warnf("public booking reload failed: %v", err)
	}
	return c.Status(fiber.StatusCreated).JSON(buildPublicBookingSummary(db, &schedule))
}
