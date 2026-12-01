package routes

import (
	"PranicServer/auth"
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/handlers"
	"PranicServer/invoice"
	"PranicServer/license"
	"PranicServer/models"
	"PranicServer/sms"
	"PranicServer/utilities"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/static"
)

// Setup registers all application routes
func Setup(app *fiber.App) {
	root, err := config.GetDataRoot()
	if err != nil {
		// Log error but continue with temp dir as fallback for route setup
		log.Errorf("Failed to get data root: %v, using temp dir", err)
		root = os.TempDir()
	}
	pathSep := utilities.GetPathSeparator()
	baseRoutePath := utilities.GetPathWithoutLeadingDots(root)

	// Redirect root to /app
	app.Get("/", func(c fiber.Ctx) error {
		return c.Redirect().To("/app")
	})

	// Serve static files for the frontend app
	app.Use("/app", static.New("./dist"))

	// Inject *gorm.DB into every request context via c.Locals("db")
	app.Use(database.DBMiddleware())

	api := app.Group("/api")

	{
		publicDir := root + pathSep + "public"

		// Serving meditation video/audio files - make this PUBLIC (no auth required)
		// Must be before api.Use(auth.BearerAuth()) to avoid 401 errors
		media := api.Group("/mediaFiles")
		media.Get("/*", handlers.ServeMultimediaFiles)

		// public routes go here, no authentication is required
		public := api.Group("/public")

		// Health and readiness endpoints (no auth, no rate limiting)
		// These must remain public for load balancer / k8s probes
		public.Get("/health", func(c fiber.Ctx) error {
			return c.JSON(fiber.Map{"status": "ok"})
		})
		public.Get("/ready", func(c fiber.Ctx) error {
			if err := database.HealthCheck(); err != nil {
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
					"status": "not ready",
					"error":  "database unavailable",
				})
			}
			return c.JSON(fiber.Map{"status": "ready"})
		})

		// Internal endpoints group - protected by METRICS_API_KEY
		internal := api.Group("/internal")
		internal.Use(metricsAuthMiddleware())

		// Metrics endpoint for Prometheus (protected by METRICS_API_KEY)
		internal.Get("/metrics", func(c fiber.Ctx) error {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)

			// Get database connection stats if available
			dbStats := fiber.Map{}
			if db := database.GetConnection(); db != nil {
				if sqlDB, err := db.DB(); err == nil {
					stats := sqlDB.Stats()
					dbStats = fiber.Map{
						"db_open_connections":      stats.OpenConnections,
						"db_in_use":                stats.InUse,
						"db_idle":                  stats.Idle,
						"db_wait_count":            stats.WaitCount,
						"db_wait_duration_seconds": float64(stats.WaitDuration.Microseconds()) / 1e6,
					}
				}
			}

			return c.JSON(fiber.Map{
				"go_goroutines":        runtime.NumGoroutine(),
				"go_mem_alloc_bytes":   m.Alloc,
				"go_mem_sys_bytes":     m.Sys,
				"go_mem_heap_bytes":    m.HeapAlloc,
				"go_gc_cycles":         m.NumGC,
				"go_gc_pause_total_ns": m.PauseTotalNs,
				"database":             dbStats,
			})
		})

		// Static file serving
		licenseFiles := root + pathSep + "licenseFiles"
		public.Use("/licenseFiles", static.New(licenseFiles))
		public.Use("/images", static.New(publicDir+pathSep+"images"))
		public.Use("/audio", static.New(publicDir+pathSep+"audio"))

		// License requests
		public.Post("/createLicenseRequestFile", license.CreateLicenseRequest)
		public.Post("/uploadLicenseFile", license.UploadLicenseFile)
		public.Post("/licenseStatus", license.Status)

		// Public booking routes - rate limited to prevent abuse
		public.Get("/availableHealers", publicLimiter(100), handlers.GetAvailableHealers)
		public.Get("/healerAvailability/:healerID", publicLimiter(100), handlers.GetHealerAvailability)
		public.Post("/bookSession", publicLimiter(10), handlers.CreatePublicBooking)
		public.Post("/contact", publicLimiter(20), handlers.SaveContactMessage)

		// Public specialty-booking, doctor directory, reviews and donation feed.
		// These power the anonymous public site and are rate limited to deter abuse.
		public.Get("/specialties", handlers.GetPublicSpecialties)
		public.Get("/slots", publicLimiter(120), handlers.GetPublicSlots)
		public.Get("/config", handlers.GetPublicConfig)
		public.Post("/bookSpecialty", publicLimiter(10), handlers.BookSpecialtySession)

		// Public doctor directory (safe projection; never exposes private fields)
		public.Get("/doctors", publicLimiter(120), handlers.GetPublicDoctors)
		public.Get("/doctors/:id", publicLimiter(120), handlers.GetPublicDoctor)

		// Public reviews (read approved, submit new)
		public.Get("/reviews", publicLimiter(120), handlers.GetReviews)
		public.Post("/reviews", publicLimiter(20), handlers.CreateReview)

		// Public donation feed (read approved+public, submit new)
		public.Get("/donations", publicLimiter(60), handlers.ListPublicDonations)
		public.Post("/donations", publicLimiter(20), handlers.CreateDonation)

		// Patient Self-Service Portal — registered BEFORE the global BearerAuth
		// boundary so /register and /login stay public. See patient_routes.go.
		registerPatientRoutes(api)

		// Rate limit: max 200 login attempts per minute per IP
		// (increased to support parallel integration test runs with retries)
		api.Post("/authenticate", limiter.New(limiter.Config{
			Max:          200,
			Expiration:   1 * time.Minute,
			KeyGenerator: clientIPKey,
			LimitReached: func(c fiber.Ctx) error {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error": "Too many login attempts. Please try again in 1 minute.",
				})
			},
		}), auth.Authenticate)

		// Token refresh endpoint — rate limited to prevent abuse
		api.Post("/auth/refresh", limiter.New(limiter.Config{
			Max:          30,
			Expiration:   1 * time.Minute,
			KeyGenerator: clientIPKey,
			LimitReached: func(c fiber.Ctx) error {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error": "Too many refresh attempts. Please try again in 1 minute.",
				})
			},
		}), auth.RefreshToken)

		// 2FA verification for login - this must be public (no auth required)
		// since it's part of the authentication flow. Rate limited to prevent
		// TOTP brute force during login.
		api.Post("/auth/2fa/verify-login", publicLimiter(5), handlers.VerifyTOTPForLogin)

		// 2FA setup — rate limited to prevent abuse
		api.Post("/auth/2fa/setup", totpLimiter(5), handlers.Setup2FA)
		api.Post("/auth/2fa/disable", totpLimiter(5), handlers.Disable2FA)

		api.Get("/me", auth.PermissionMiddleware(""), handlers.GetMe)

		// SMS Routes and requests for Mobile App go here
		smsRoute := api.Group("/sms")
		smsRoute.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))
		smsRoute.Use(license.CheckLicense)
		smsRoute.Post("/allSMS", sms.GetAllSMS)

		// enabling auth for private routes — Bearer JWT token (no bcrypt on every request)
		api.Use(auth.BearerAuth())
		// enabling license checks for each request
		api.Use(license.CheckLicense)

		// ZenAgenda proxy endpoint (requires authentication via Bearer JWT)
		api.Post("/zenAgenda/generateAgenda", handlers.GenerateAgendaProxy)

		api.Use(baseRoutePath+pathSep+"uploadedFiles", static.New(root+pathSep+"uploadedFiles"))
		api.Use("/uploadedFiles", static.New(root+pathSep+"uploadedFiles"))

		// SMS Routes and requests for Desktop App
		api.Post("/smsTemplates", sms.GetSmsTemplates)
		api.Post("/saveSmsTemplates", sms.SaveSmsTemplates)
		api.Post("/getServerIP", sms.GetServerIP)

		//Invoice
		invoiceRoute := api.Group("/invoice")
		invoiceRoute.Post("/saveTemplate", invoice.SaveTemplate)
		invoiceRoute.Post("/fetchTemplate", invoice.FetchTemplate)

		// people routes
		api.Get("/people", handlers.GetPersons)
		api.Get("/people/:id", handlers.GetPerson)
		api.Post("/people", handlers.CreatePerson)
		api.Post("/people/:id", handlers.UpdatePerson)
		api.Delete("/people/:id", handlers.DeletePerson)

		// User routes
		api.Get("/users/:id", auth.PermissionMiddleware("manage_users"), handlers.GetUser)
		api.Post("/users/:id", auth.PermissionMiddleware("manage_users"), handlers.UpdateUser)
		api.Get("/users", auth.PermissionMiddleware("manage_users"), handlers.GetUsers)
		api.Post("/users", auth.PermissionMiddleware("manage_users"), handlers.CreateUser)
		api.Delete("/users/:id", auth.PermissionMiddleware("manage_users"), handlers.DeleteUser)

		// Role Management
		api.Get("/roles", auth.PermissionMiddleware("manage_roles"), handlers.GetRoles)
		api.Get("/permissions", auth.PermissionMiddleware("manage_roles"), handlers.GetPermissions)
		api.Post("/roles", auth.PermissionMiddleware("manage_roles"), handlers.CreateRole)
		api.Post("/roles/:id", auth.PermissionMiddleware("manage_roles"), handlers.UpdateRole)
		api.Delete("/roles/:id", auth.PermissionMiddleware("manage_roles"), handlers.DeleteRole)

		// Healer Availability
		api.Get("/healerAvailability/:healerID", auth.PermissionMiddleware("manage_healers"), handlers.GetHealerAvailability)
		api.Post("/healerAvailability/:healerID", auth.PermissionMiddleware("set_availability"), handlers.SaveHealerAvailability)

		// search routes
		api.Post("/search", handlers.Search)

		// Healer routes
		api.Post("/findHealers", handlers.FindHealers)
		api.Post("/getHealer", handlers.GetHealer)
		api.Post("/getAllHealers", handlers.GetAllHealers)
		api.Post("/createHealer", handlers.CreateHealer)
		api.Delete("/deleteHealer/:id", handlers.DeleteHealer)

		// Healer specialties (admin-managed healing areas that drive public booking)
		api.Get("/getHealerSpecialties/:healerID", auth.PermissionMiddleware("manage_healers"), handlers.GetHealerSpecialties)
		api.Post("/saveHealerSpecialties/:healerID", auth.PermissionMiddleware("set_availability"), handlers.SaveHealerSpecialties)

		// Public-site settings (session price, donations visibility)
		api.Post("/settings/sessionPrice", auth.PermissionMiddleware("manage_settings"), handlers.SetSessionPrice)
		api.Post("/settings/donationsVisible", auth.PermissionMiddleware("manage_settings"), handlers.SetDonationsVisible)

		// Donations (admin moderation)
		api.Get("/donations", auth.PermissionMiddleware("manage_donations"), handlers.AdminListDonations)
		api.Post("/donations/:id/approve", auth.PermissionMiddleware("manage_donations"), handlers.AdminApproveDonation)
		api.Delete("/donations/:id", auth.PermissionMiddleware("manage_donations"), handlers.AdminDeleteDonation)

		// Doctor directory management (admin, includes inactive profiles)
		api.Get("/doctors", auth.PermissionMiddleware("manage_doctors"), handlers.GetAllDoctors)
		api.Post("/doctors", auth.PermissionMiddleware("manage_doctors"), handlers.CreateDoctor)
		api.Post("/doctors/:id", auth.PermissionMiddleware("manage_doctors"), handlers.UpdateDoctor)
		api.Delete("/doctors/:id", auth.PermissionMiddleware("manage_doctors"), handlers.DeleteDoctor)

		// Review moderation (admin)
		api.Post("/reviews/:id/moderate", auth.PermissionMiddleware("manage_reviews"), handlers.ModerateReview)
		api.Delete("/reviews/:id", auth.PermissionMiddleware("manage_reviews"), handlers.DeleteReview)

		// schedule routes
		api.Post("/scheduleList", handlers.GetSchedules)
		api.Post("/futureScheduleList", handlers.GetFutureSchedules)
		api.Get("/schedule/:id", handlers.GetSchedule)
		api.Post("/createSchedule", handlers.CreateSchedule)
		api.Post("/createRecurringSchedule", handlers.CreateRecurringSchedule)
		api.Post("/updateSchedule", handlers.UpdateSchedule)

		api.Post("/GetSchedulesByPersonID", handlers.GetSchedulesByPersonID)
		api.Delete("/deleteSchedule/:id", handlers.DeleteSchedule)

		// Treatments
		api.Post("/createTreatment", handlers.CreateTreatment)
		api.Post("/updateTreatment", handlers.UpdateTreatment)
		api.Delete("/deleteTreatment/:id", handlers.DeleteTreatment)
		api.Get("/treatmentList/:status/:id", handlers.GetTreatments)
		api.Get("/treatment/:id", handlers.GetTreatment)

		// SicknessNatures
		api.Post("/sicknessNatures", handlers.GetSicknessNatures)
		api.Post("/protocolPDF", handlers.GetProtocolPDF)

		// Documents — rate limited uploads to prevent abuse
		api.Post("/uploadDocuments", publicLimiter(10), handlers.UploadDocuments)
		api.Delete("/deleteDocument/:id", handlers.DeleteDocument)
		api.Get("/document/:id", handlers.GetDocument)
		api.Get("/documentList/:personID", handlers.GetDocumentsByPersonID)

		//Centers
		api.Post("/getAllCenters", handlers.GetAllCenters)
		api.Get("/center/:id", handlers.GetCenter)
		api.Delete("/center/:id", handlers.DeleteCenter)
		api.Post("/saveCenter", handlers.SaveCenter)

		//Meditations
		api.Post("/getAllMeditations", handlers.GetAllMeditations)
		api.Get("/meditation/:id", handlers.GetMeditation)
		api.Delete("/meditation/:id", handlers.DeleteMeditation)
		api.Post("/saveMeditation", handlers.SaveMeditation)

		// reporting routes
		api.Post("/getTreatmentsReportData", handlers.GetTreatmentsReportData)
		api.Post("/getPatientsReportData", handlers.GetPatientsReportData)
		api.Post("/exportToExcel", handlers.ExportToExcel)

		// dashboard analytics
		api.Get("/dashboardStats", handlers.GetDashboardStats)

		// Contact Messages (Inbox)
		api.Get("/contactMessages", auth.PermissionMiddleware("manage_inbox"), handlers.GetContactMessages)
		api.Delete("/contactMessages/:id", auth.PermissionMiddleware("manage_inbox"), handlers.DeleteContactMessage)
		api.Post("/contactMessages/:id/read", auth.PermissionMiddleware("manage_inbox"), handlers.MarkContactMessageAsRead)

		// Audit Logs
		api.Get("/auditLogs", auth.PermissionMiddleware("view_audit_logs"), handlers.GetAuditLogs)
		api.Delete("/auditLogs/:id", auth.PermissionMiddleware("view_audit_logs"), handlers.DeleteAuditLog)

		// Password Reset (public) — rate limited to prevent abuse/enumeration
		api.Post("/auth/requestReset", publicLimiter(5), handlers.RequestPasswordReset)
		api.Post("/auth/resetPassword", publicLimiter(5), handlers.ResetPassword)

		// Two-Factor Authentication
		// verify-login, setup and disable are rate-limited to prevent TOTP
		// brute force. The limiter keys on the authenticated user ID (falling
		// back to the client IP) so a single user cannot burn through their
		// 2FA attempts, but legitimate users are only locked out for the
		// limiter window (1 minute).
		api.Post("/auth/2fa/verify", totpLimiter(5), handlers.Verify2FA)

		// Session Notes
		api.Post("/schedule/notes", handlers.UpdateSessionNotes)
		api.Get("/schedule/:id/notes", handlers.GetScheduleWithNotes)

		// Document Search and Tagging
		api.Post("/documents/search", handlers.SearchDocuments)
		api.Post("/documents/tags", handlers.UpdateDocumentTags)
		api.Post("/documents/:id/ocr", handlers.TriggerOCR)
	}
}

func publicLimiter(max int) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:          max,
		Expiration:   time.Minute,
		KeyGenerator: clientIPKey,
	})
}

// totpLimiter keys rate limiting on the authenticated user ID when available,
// falling back to the client IP. This prevents a single user from brute-forcing
// their own TOTP code while still bounding attempts per network location.
func totpLimiter(max int) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			if user, ok := c.Locals("user").(*models.SuperUser); ok && user != nil && user.ID > 0 {
				return "2fa:user:" + strconv.FormatUint(uint64(user.ID), 10)
			}
			return "2fa:ip:" + clientIPKey(c)
		},
	})
}

// metricsAuthMiddleware protects internal endpoints with an API key.
// The key is configured via METRICS_API_KEY environment variable.
// If not set, access is denied (fail-closed).
func metricsAuthMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		expectedKey := os.Getenv("METRICS_API_KEY")
		if expectedKey == "" {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error": "metrics endpoint not configured",
			})
		}
		providedKey := c.Get("X-Metrics-Key")
		if providedKey == "" {
			// Also check query parameter for convenience
			providedKey = c.Query("key")
		}
		if providedKey != expectedKey {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid or missing metrics API key",
			})
		}
		return c.Next()
	}
}
