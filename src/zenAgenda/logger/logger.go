package logger

import (
	"Agenda/config"
	"log"

	"github.com/gin-gonic/gin"
)

func init() {
	configParams := config.GetConfigParams()
	logFile := config.GetLogFile()
	gin.SetMode(gin.ReleaseMode)

	if configParams.Debug == "true" {
		// log.SetPrefix("[DEBUG] ")
		log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
		log.SetOutput(logFile)
		gin.SetMode(gin.DebugMode)
		gin.DefaultWriter = logFile
	}
}

// Start enables loggin
func Start() {

}

// CatchError ...
func CatchError(err error) {
	if err != nil {
		log.Println("ERROR: ", err)
	}
}

// CatchFatalError ...
func CatchFatalError(err error) {
	if err != nil {
		log.Fatalln("ERROR: ", err)
	}
}

// CatchJSONError ...
func CatchJSONError(errorCode int, c *gin.Context, err error, msg string) {
	if err != nil {
		if msg != "" {
			msg += "\n"
		}
		errorMSG := msg + err.Error()
		log.Println(errorMSG)
		c.AbortWithStatusJSON(errorCode, errorMSG)
	}
}
