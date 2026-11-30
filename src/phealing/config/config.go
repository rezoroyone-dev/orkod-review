package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3/log"
	"github.com/joho/godotenv"

	"PranicServer/utilities"
)

// LogFile,ConfigParams
var (
	logFile      io.Writer
	configParams *ParamsStruct
)

// ParamsStruct is the App configuration properties struct type
type ParamsStruct struct {
	AppRoot         string `json:"AppRoot"`
	HTTPS_ENABLED   string `json:"HTTPS_ENABLED"`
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
	// GormLogLevel: 0=Silent, 1=Error, 2=Warn, 3=Info, 4=Verbose
	GormLogLevel      string `json:"GormLogLevel"`
	// EnableDBMigration: controls whether database migrations should run automatically
	EnableDBMigration string `json:"EnableDBMigration"`
	// Database connection pool settings
	DBMaxOpenConns string `json:"DBMaxOpenConns"`
	DBMaxIdleConns string `json:"DBMaxIdleConns"`
	// ZenAgenda integration
	ZenAgendaURL      string `json:"ZenAgendaURL"`
	ZenAgendaUser     string `json:"ZenAgendaUser"`
	ZenAgendaPassword string `json:"ZenAgendaPassword"`
}

// init reads configuration file and populate local variables
func init() {
	// Load environment variables from .env file if it exists
	err := godotenv.Load()
	if err != nil {
		log.Debug("No .env file found, relying on system environment variables and config.json")
	}

	configFileName := "./config.json"

	// Look for an explicit -config=<path> anywhere in the arguments. The test
	// binary adds its own -test.* flags, so assuming the flag is always first
	// made every `go test` run bail out before loading the configuration.
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-config=") {
			configFileName = strings.TrimPrefix(arg, "-config=")
			break
		}
	}
	fmt.Println("configFileName = ", configFileName)
	//log.Debug("Config.init() invoked")
	file, err := os.ReadFile(configFileName)

	if err != nil {
		// When `go test` changes into a package subdirectory, ./config.json
		// won't be found. Fall back to the parent directory (module root).
		parentConfig := "../config.json"
		file, err = os.ReadFile(parentConfig)
		if err != nil {
			fmt.Println("Error reading configuration file: ", err)
			log.Debug(err.Error())
			return
		}
		configFileName = parentConfig
	}

	err = json.Unmarshal(file, &configParams)

	if err != nil {
		log.Error(err.Error())
		return
	}

	// Override with environment variables if present
	overrideWithEnvVars(configParams)

	// if configParams.Debug == "true" {
	// 	fmt.Println("Configuration Parameters")
	// 	fmt.Println(string(file))
	// }

	if configParams.Debug == "true" {
		logFilePath := getLogFilePath()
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
	if env := os.Getenv("ADMIN_PASSWORD"); env != "" {
		params.AdminPassword = env
	}
	if env := os.Getenv("DEBUG"); env != "" {
		params.Debug = env
	}
	if env := os.Getenv("GORM_LOG_LEVEL"); env != "" {
		params.GormLogLevel = env
	}
	if env := os.Getenv("ENABLE_DB_MIGRATION"); env != "" {
		params.EnableDBMigration = env
	}
	if env := os.Getenv("DB_MAX_OPEN_CONNS"); env != "" {
		params.DBMaxOpenConns = env
	}
	if env := os.Getenv("DB_MAX_IDLE_CONNS"); env != "" {
		params.DBMaxIdleConns = env
	}
	if env := os.Getenv("ZENAGENDA_URL"); env != "" {
		params.ZenAgendaURL = env
	}
	if env := os.Getenv("ZENAGENDA_USER"); env != "" {
		params.ZenAgendaUser = env
	}
	if env := os.Getenv("ZENAGENDA_PASSWORD"); env != "" {
		params.ZenAgendaPassword = env
	}
}

func getLogFilePath() string {
	pathSep := utilities.GetPathSeparator()
	t := time.Now()
	datePostfix := strconv.Itoa(t.Day()) + "-" + strconv.Itoa(int(t.Month())) + "-" + strconv.Itoa(t.Year())
	root, err := GetDataRoot()
	if err != nil {
		root = os.TempDir()
	}
	logFilePath := root + pathSep + "logs" + pathSep + "serverLog_" + datePostfix + ".log"
	return logFilePath
}

// GetLogFile initializes and returns the logFile writer
func GetLogFile() io.Writer {
	if logFile == nil {
		log.Debug("logFile is nil")
	}
	return logFile
}

// GetConfigParams initializes and returns the app Configuration parameters from configuration JSON File
func GetConfigParams() *ParamsStruct {
	if configParams == nil {
		log.Debug("configParams are nil")
	}
	return configParams
}

// GetDataRoot returns the App Data Root folder, which resides underneath the
// AppRoot folder. If the configuration has not been loaded (e.g. tests run
// outside the app root), it returns an empty string and an error so callers
// can fall back to a safe default instead of crashing with a nil pointer.
func GetDataRoot() (string, error) {
	if configParams == nil {
		return "", fmt.Errorf("configuration not loaded")
	}
	return configParams.AppRoot + utilities.GetPathSeparator() + "dataRoot", nil
}
