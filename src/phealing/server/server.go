package server

import (
	"PranicServer/config"
	"PranicServer/logger"
	"PranicServer/routes"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Start initializes and starts the Fiber server
func Start(configParams *config.ParamsStruct) {
	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Add middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:8080,http://localhost:9091,http://localhost:80,http://localhost:5173,http://127.0.0.1:9091,http://127.0.0.1:8080",
		AllowMethods:     "GET,POST,DELETE,HEAD,OPTIONS",
		AllowHeaders:     "Access-control-allow-origin,Access-Control-Allow-Headers,authorization,Origin,Content-Length,Content-Type",
		ExposeHeaders:    "Content-Length",
		AllowCredentials: true,
		MaxAge:           int(12 * time.Hour / time.Second),
	}))

	// Setup routes
	routes.Setup(app)

	// listen and serve
	var err error
	var httpsEnabled bool = configParams.HTTPS_ENABLED == "true"
	if httpsEnabled {
		err = app.ListenTLS(":"+configParams.HTTPSPort, configParams.TLSCertLocation, configParams.TLSKeyLocation)
	} else {
		// For HTTP:
		err = app.Listen(":" + configParams.HTTPPort)
	}

	logger.CatchFatalError(err)
}
