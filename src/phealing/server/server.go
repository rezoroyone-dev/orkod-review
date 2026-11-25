package server

import (
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"PranicServer/config"
	"PranicServer/logger"
	"PranicServer/routes"
)

// serverInstance holds the Fiber app for graceful shutdown
var serverInstance *fiber.App

// Start initializes and starts the Fiber server
func Start(configParams *config.ParamsStruct) {
	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			message := "Internal_error"
			if code < fiber.StatusInternalServerError {
				message = err.Error()
			} else {
				log.Errorf("request failed: %v", err)
			}
			return c.Status(code).JSON(fiber.Map{
				"error": message,
			})
		},
		// BodyLimit caps the request body at 100 MiB. Per-file validation
		// (document: 50 MB, meditation: 50 MB, center photo: 10 MB) enforces
		// tighter limits inside the handlers, but a global cap prevents a
		// single request from exhausting server memory before handler checks
		// run.
		BodyLimit: 100 * 1024 * 1024,
		// ReadTimeout bounds how long the server spends reading a request.
		// Uploads that stall are cut off instead of hanging indefinitely.
		ReadTimeout: 60 * time.Second,
		// WriteTimeout bounds how long the server spends writing a response.
		WriteTimeout: 60 * time.Second,
		// IdleTimeout closes keep-alive connections that have been idle longer
		// than this, preventing slowloris-style resource exhaustion.
		IdleTimeout: 120 * time.Second,
	})

	// Store reference for graceful shutdown
	serverInstance = app

	// Add middleware
	app.Use(recover.New())

	// CORS: load allowed origins from CORS_ALLOWED_ORIGINS env var.
	// In production set this to your actual domain (e.g., "https://yourdomain.com").
	// Falls back to localhost origins for local development only.
	corsOriginsStr := os.Getenv("CORS_ALLOWED_ORIGINS")
	if corsOriginsStr == "" {
		corsOriginsStr = "https://www.orkodcenter.com,https://orkodcenter.com,http://www.orkodcenter.local:8080,http://www.orkodcenter.local:9091,http://www.orkodcenter.local:80,http://www.orkodcenter.local:5173"
	}
	// Fiber v3 AllowOrigins is []string
	corsOrigins := strings.Split(corsOriginsStr, ",")

	app.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     []string{"GET", "POST", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Access-control-allow-origin", "Access-Control-Allow-Headers", "authorization", "Origin", "Content-Length", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           int(12 * time.Hour / time.Second),
	}))

	// Security headers: applied to every response.
	// CSP is deliberately conservative: Vue/Vuetify inline styles and Google Fonts
	// are allowed; no unsafe-eval, no wildcard origins.
	httpsEnabled := configParams.HTTPS_ENABLED == "true"
	app.Use(func(c fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=(), payment=(), usb=(), magnetometer=(), gyroscope=(), accelerometer=()")

		if httpsEnabled {
			c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		}

		csp := "default-src 'self'; " +
			"script-src 'self' 'unsafe-inline' https://www.googletagmanager.com/; " +
			"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com/; " +
			"font-src 'self' https://fonts.gstatic.com/; " +
			"img-src 'self' data: https:; " +
			"connect-src 'self' https://api.orkodcenter.com wss:; " +
			"frame-ancestors 'none'; " +
			"base-uri 'self'; " +
			"form-action 'self';"
		c.Set("Content-Security-Policy", csp)

		return c.Next()
	})

	// Setup routes
	routes.Setup(app)

	// listen and serve
	var err error
	if httpsEnabled {
		// Fiber v3: ListenTLS replaced by Listen with ListenConfig
		err = app.Listen(":"+configParams.HTTPSPort, fiber.ListenConfig{
			CertFile:    configParams.TLSCertLocation,
			CertKeyFile: configParams.TLSKeyLocation,
		})
	} else {
		// For HTTP:
		err = app.Listen(":" + configParams.HTTPPort)
	}

	logger.CatchFatalError(err)
}

// Stop gracefully shuts down the Fiber server
func Stop() error {
	if serverInstance != nil {
		return serverInstance.Shutdown()
	}
	return nil
}
