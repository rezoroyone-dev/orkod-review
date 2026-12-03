package config

import (
	"Agenda/utils"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// LogFile,ConfigParams
var (
	logFile      io.Writer
	configParams *ParamsStruct = &ParamsStruct{}
)

// ParamsStruct is the App configuration properties struct type
type ParamsStruct struct {
	AppRoot         string `json:"AppRoot"`
	HTTPPort        string `json:"HttpPort"`
	HTTPSPort       string `json:"HttpsPort"`
	TLSKeyLocation  string `json:"TLSKeyLocation"`
	TLSCertLocation string `json:"TLSCertLocation"`
	DbUser          string `json:"DatabaseUser"`
	DbPassword      string `json:"DatabasePassword"`
	DbName          string `json:"DatabaseName"`
	DbHost          string `json:"DatabaseHost"`
	DbPort          string `json:"DatabasePort"`
	Debug           string `json:"Debug"`
	AdminPassword   string `json:"AdminPassword"`
	AdminUser       string `json:"AdminUser"`
}

// init reads configuration file and populate local variables
func init() {
	// Load environment variables from .env file if it exists
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on system environment variables and config.json")
	}

	configFileName := "./config.json"

	args := os.Args
	for i := 1; i < len(args); i++ {
		configArg := args[i]
		argParam := strings.Split(configArg, "=")[0]
		if argParam == "-config" {
			configFileName = strings.Split(configArg, "=")[1]
			break
		}
	}
	fmt.Println("configFileName = ", configFileName)
	//log.Println("Config.init() invoked")
	file, err := ioutil.ReadFile(configFileName)

	if err != nil {
		// When `go test` changes into a package subdirectory, ./config.json
		// won't be found. Fall back to the parent directory (module root).
		parentConfig := "../config.json"
		file, err = ioutil.ReadFile(parentConfig)
		if err != nil {
			fmt.Println("Error reading configuration file: ", err)
			log.Println(err.Error())
		} else {
			configFileName = parentConfig
		}
	} else {
		err = json.Unmarshal(file, &configParams)
		if err != nil {
			log.Print(err.Error())
		}
	}

	// Override with environment variables if present
	overrideWithEnvVars(configParams)

	// if configParams.Debug == "true" {
	// 	fmt.Println("Configuration Parameters")
	// 	fmt.Println(string(file))
	// }

	if configParams.Debug == "true" {
		logFilePath := getLogFilePath()

		// Ensure logs directory exists
		logDir := GetDataRoot() + utils.GetPathSeparator() + "logs"
		if _, err := os.Stat(logDir); os.IsNotExist(err) {
			log.Printf("WARNING: Logs directory does not exist, creating: %s\n", logDir)
			err = os.MkdirAll(logDir, 0755)
			if err != nil {
				fmt.Printf("Failed to create logs directory: %v\n", err)
			}
		}

		if _, err := os.Stat(logFilePath); os.IsNotExist(err) {
			fileLog, fileErr := os.Create(logFilePath)
			if fileErr != nil {
				fmt.Println(fileErr)
				fileLog = os.Stdout
			} else {
				fmt.Println("Writing logs to file " + logFilePath)
			}
			logFile = fileLog
		} else {
			fileLog, fileErr := os.OpenFile(logFilePath, os.O_RDWR|os.O_APPEND, 0600)
			if fileErr != nil {
				fmt.Println(fileErr)
				fileLog = os.Stdout
			} else {
				fmt.Println("Writing logs to file " + logFilePath)
			}
			logFile = fileLog
		}
	} else {
		logFile = os.Stdout
	}
}

func overrideWithEnvVars(params *ParamsStruct) {
	if env := os.Getenv("DB_USER"); env != "" {
		params.DbUser = env
	}
	if env := os.Getenv("DB_PASSWORD"); env != "" {
		params.DbPassword = env
	}
	if env := os.Getenv("DB_NAME"); env != "" {
		params.DbName = env
	}
	if env := os.Getenv("DB_HOST"); env != "" {
		params.DbHost = env
	}
	if env := os.Getenv("DB_PORT"); env != "" {
		params.DbPort = env
	}
	if env := os.Getenv("DEBUG"); env != "" {
		params.Debug = env
	}
	if env := os.Getenv("ADMIN_USER"); env != "" {
		params.AdminUser = env
	}
	if env := os.Getenv("ADMIN_PASSWORD"); env != "" {
		params.AdminPassword = env
	}
}

func getLogFilePath() string {
	pathSep := utils.GetPathSeparator()
	t := time.Now()
	datePostfix := strconv.Itoa(t.Day()) + "-" + strconv.Itoa(int(t.Month())) + "-" + strconv.Itoa(t.Year())
	logFilePath := GetDataRoot() + pathSep + "logs" + pathSep + "serverLog_" + datePostfix + ".log"
	return logFilePath
}

// GetLogFile initializes and returns the logFile writer
func GetLogFile() io.Writer {
	if logFile == nil {
		log.Println("logFile is nil")
	}
	return logFile
}

// GetConfigParams initializes and returns the app Configuration parameters from configuration JSON File
func GetConfigParams() *ParamsStruct {
	if configParams == nil {
		log.Println("configParams are nil")
	}
	return configParams
}

// GetDataRoot returns the App Data Root folder, which resides underneath the AppRoot folder
func GetDataRoot() string {
	return configParams.AppRoot + utils.GetPathSeparator() + "dataRoot"
}
