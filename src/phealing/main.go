package main

import (
	"PranicServer/auth"
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/license"
	"PranicServer/logger"
	"PranicServer/server"
	"log"
	"time"

	"github.com/jinzhu/gorm"
)

var db *gorm.DB
var configParams *config.ParamsStruct

func init() {
	// ensureAsingleInstance(os.Args[0])
	logger.Start()

	configParams = config.GetConfigParams()

	license.PerformLicenseChecks()
	db = database.GetConnection()

	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		return
	}

	database.MigrateDB(db)
	database.CreateDefaultMeditations(db)
	auth.SeedRolesAndPermissions(db)
	auth.SeedAdminUser(db, configParams.AdminPassword)
}

func main() {

	defer db.Close()

	// scheduler implementaion
	ticker := time.NewTicker(time.Hour * 24) //Hour
	go func() {
		for range ticker.C {
			license.PerformLicenseChecks()
			database.CleanupAuditLogs(db)
		}
	}()

	// Start server
	server.Start(configParams)
}
