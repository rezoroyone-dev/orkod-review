package database

// only need mysql OR sqlite
// both are included here for reference
import (
	"PranicServer/config"
	"PranicServer/logger"
	"PranicServer/utilities"
	"fmt"
	"log"
	"os"
	"strings"

	//log "github.com/sirupsen/logrus"

	"github.com/jinzhu/gorm"

	// must import sqlite or mysql driver
	_ "github.com/jinzhu/gorm/dialects/postgres"
	// _ "github.com/jinzhu/gorm/dialects/sqlite"
	//_ "github.com/go-sql-driver/mysql"
)

var db *gorm.DB
var err error

var dbFileName string = config.GetDataRoot() + utilities.GetPathSeparator() + "database/PranicHealing.db"

func init() {
	configParams := config.GetConfigParams()

	username := configParams.DbUser
	password := configParams.DbPassword
	dbName := configParams.DbName
	dbHost := configParams.DbHost
	dbPort := configParams.DbPort

	if strings.HasSuffix(dbName, ".db") { //checking if using SQLite
		fmt.Println("dbFileName => " + dbFileName)

		if _, err := os.Stat(dbFileName); os.IsNotExist(err) {
			log.Println(err)
			log.Fatalln("Database File doesn't exist: ", err)
			return
		}
		// NOTE: See we're using = to assign the global var
		//         	instead of := which would assign it only in this function
		db, err = gorm.Open("sqlite3", dbFileName)
	} else {
		// Build connection string
		dbURI := "host=" + dbHost + " port=" + dbPort + " user=" + username + " dbname=" + dbName + " sslmode=disable password=" + password
		// fmt.Println(dbURI)
		// db, err = gorm.Open("mysql", "user:pass@tcp(127.0.0.1:3306)/database?charset=utf8&parseTime=True&loc=Local")
		db, err = gorm.Open("postgres", dbURI)
	}

	if err != nil {
		log.Println("Failed to connect database: ", err)
		log.Fatalln("Failed to connect database: ", err)
		//panic("failed to connect database")
		return
	}

	/* Not supported by PostgreSQL
	err = db.Raw("DROP DATABASE " + dbName).Error
	if err != nil {
		log.Fatalln(err)
		return
	}

	//CREATE DATABASE test WITH OWNER = postgres ENCODING = 'UTF8' CONNECTION LIMIT = -1;
	err = db.Debug().Raw("CREATE DATABASE " + dbName + " WITH OWNER = " + username).Error
	if err != nil {
		log.Fatalln(err)
		return
	}
	*/
	// println("Database dialect is " + db.Dialect().GetName())
	if db.Dialect().GetName() == "sqlite3" {
		// println("Identified a SQlite database dialect ")
		// enable foregin key constraint for SQlite database type only
		err := db.Exec("PRAGMA foreign_keys = ON;").Error
		if err != nil {
			log.Println(err)
			// log.Fatalln("failed to set database foreign_keys to ON : ", err)
			// return
		}
	}

	if configParams.Debug == "true" {
		enableLogging(db)
	} else {
		db.LogMode(false)
	}

}

// GetConnection ... returns database connection
func GetConnection() *gorm.DB {
	return db
}

func enableLogging(db *gorm.DB) {
	// var logFile io.Writer
	// var err error
	// logFile := config.GetLogFile()
	db.LogMode(true)
	/*
		gormLogFile := AppConfigs.LogLocation //"./Server_21-9-2019.log"
		if _, err = os.Stat(gormLogFile); os.IsNotExist(err) {
			logFile, err = os.Create(gormLogFile)
		} else {
			logFile, err = os.OpenFile(gormLogFile, os.O_RDWR|os.O_APPEND, 0660)
			if err != nil {
				fmt.Println("failed to create GORM log file: ", err)
			}
		}
	*/
	// gormLogger := log.New(logFile, "[GORM-DEBUG] ", log.LstdFlags)
	// gormLogger := log.New(logFile, "[GORM-DEBUG] ", log.Ldate|log.Ltime|log.Lmicroseconds)
	// gormLogger := gorm.LogFormatter()

	db.SetLogger(logger.GetLogger())
}
