package database

import (
	"PranicServer/config"
	"PranicServer/utilities"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db *gorm.DB

var dbFileName string = config.GetDataRoot() + utilities.GetPathSeparator() + "database/PranicHealing.db"

func init() {
	configParams := config.GetConfigParams()

	username := configParams.DbUser
	password := configParams.DbPassword
	dbName := configParams.DbName
	dbHost := configParams.DbHost
	dbPort := configParams.DbPort

	// Build DSN
	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=disable password=%s",
		dbHost, dbPort, username, dbName, password)

	gormConfig := &gorm.Config{}
	if configParams.Debug == "true" {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	} else {
		gormConfig.Logger = logger.Default.LogMode(logger.Silent)
	}

	var err error
	db, err = gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		log.Println("Failed to connect database: ", err)
		log.Fatalln("Failed to connect database: ", err)
		return
	}
}

// GetConnection ... returns database connection (kept for backward compatibility)
func GetConnection() *gorm.DB {
	return db
}

// DBMiddleware injects the *gorm.DB instance into each request's context via c.Locals("db").
// Apply this middleware globally so all handlers can retrieve the DB via GetDB(c).
func DBMiddleware() func(c fiber.Ctx) error {
	return func(c fiber.Ctx) error {
		c.Locals("db", db)
		return c.Next()
	}
}

// GetDB retrieves the *gorm.DB from the request context.
// Falls back to the global singleton if not set (e.g. in tests or non-middleware paths).
func GetDB(c fiber.Ctx) *gorm.DB {
	if v := c.Locals("db"); v != nil {
		if d, ok := v.(*gorm.DB); ok {
			return d
		}
	}
	return db
}
