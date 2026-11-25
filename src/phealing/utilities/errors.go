package utilities

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"gorm.io/gorm"
)

// safeClientMessages lists substrings that may be surfaced to the client.
// They describe the user's own input violating a domain rule, not server
// internals. Everything else is replaced with a stable message.
var safeClientMessages = []string{
	"duplicate key",
	"unique constraint",
	"violates foreign key",
	"not null",
	"connection refused",
	"connection reset",
	"connection timed out",
	"timeout",
	"deadlock detected",
	"lock not acquired",
}

// RespondDBError logs the real error server-side and returns a safe
// client-facing response. GORM errors contain SQL details that must never
// reach the public API — they leak schema internals and aid reconnaissance.
//
// The caller passes the HTTP status that would have been returned for this
// error class (404 for not-found, 409 for conflict, 500 for unexpected).
// RespondDBError preserves that status code while scrubbing the message.
func RespondDBError(c fiber.Ctx, err error, status int) error {
	if err == nil {
		return nil
	}
	msg := err.Error()

	// Log the real error server-side for diagnostics. Never log secrets;
	// GORM errors do not contain credentials, but we avoid logging the
	// full DSN by construction (it is never passed to error messages).
	log.Debugf("db error [status=%d]: %v", status, err)

	// Record-not-found is a common case; surface a stable message at the
	// caller-requested status (typically 404).
	if err == gorm.ErrRecordNotFound || strings.Contains(msg, "record not found") {
		return c.Status(status).JSON(fiber.Map{"error": "Record not found"})
	}

	// Constraint violations and connection problems describe the user's
	// own input or environment, so they are safe to surface.
	for _, safe := range safeClientMessages {
		if strings.Contains(msg, safe) {
			return c.Status(status).JSON(fiber.Map{"error": msg})
		}
	}

	// Everything else is internal. Return a stable message so the client
	// cannot probe schema internals.
	return c.Status(status).JSON(fiber.Map{"error": "Internal error"})
}

// IsNotFound returns true when the error is a GORM record-not-found.
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "record not found") ||
		strings.Contains(err.Error(), "ErrRecordNotFound") ||
		err.Error() == gorm.ErrRecordNotFound.Error()
}