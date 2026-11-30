package main

import (
	"Agenda/auth"
	"Agenda/config"
	"Agenda/logger"
	"Agenda/models"
	"Agenda/sujok"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	// To insure single instance only is runing
)

// var person *models.Person
// var schedule *models.Schedule
var configParams *config.ParamsStruct

// var parentDir string
// var pathSep string = utils.GetPathSeparator()

func init() {
	// ensureAsingleInstance(os.Args[0])
	logger.Start()

	configParams = config.GetConfigParams()
	// parentDir = config.GetDataRoot()
	// logFile := config.GetLogFile()
	// gin.SetMode(gin.ReleaseMode)

	// if configParams.Debug == "true" {
	// 	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.Llongfile)
	// 	log.SetOutput(logFile)
	// 	log.SetPrefix("[DEBUG] ")
	// 	gin.DefaultWriter = logFile
	// }

	//fmt.Println("Main Initializing !!!")
	//if config.ConfigParams.Debug == "true" {
	//gormLogger := log.New(gin.DefaultWriter, "GORM DEBUG", 2)
	// gormLogger := log.New(os.Stdout, "GORM DEBUG", log.LstdFlags)
	//}

	/*
		var person models.Person
		db.AutoMigrate(&person)

		//	db.DropTableIfExists(&models.Treatment{}, &models.Person{})
		db.AutoMigrate(&models.Treatment{}, &models.Person{})

		db.Model(&person).Association("Treatments")
		db.Model(&person).Association("Schedules")
	*/
	//db.Model(&Treatment{}).AddForeignKey("PersonID", "Person(ID)", "RESTRICT", "RESTRICT") // Foreign key need to define manually
}

func main() {

	var err error
	// err = Test()
	// catchError(err)

	// Check the license
	// if !license.IsLicenseOK {
	// 	log.Println("Error: License is expired or invalid, Please contact us to renew the license")
	// }

	// scheduler implementaion
	ticker := time.NewTicker(time.Hour * 24) //Hour
	go func() {
		for range ticker.C {
		}
	}()
	// wait for 10 seconds
	// time.Sleep(time.Second * 3)
	// ticker.Stop()

	// CORS for https://foo.com and https://github.com origins, allowing:
	// - PUT and PATCH methods
	// - Origin header
	// - Credentials share
	// - Preflight requests cached for 12 hours
	//	r.Use(cors.Default())
	/*
		response.setHeader("Access-Control-Allow-Origin", "*");
		response.setHeader("Access-Control-Allow-Credentials", "true");
		response.setHeader("Access-Control-Allow-Methods", "GET,HEAD,OPTIONS,POST,PUT");
		response.setHeader("Access-Control-Allow-Headers", "Access-Control-Allow-Headers, Origin,Accept, X-Requested-With, Content-Type, Access-Control-Request-Method, Access-Control-Request-Headers");

			Access-Control-Allow-Headers: Origin,Content-Length,Content-Type
			Access-Control-Allow-Methods: GET,POST,PUT,PATCH,DELETE,HEAD
			Access-Control-Allow-Origin: *
			Access-Control-Max-Age: 43200
	*/
	corsConfig := cors.Config{
		//AllowOrigins:     []string{"http://localhost:8080","*"},
		//AllowMethods:     []string{"GET", "POST", "DELETE", "HEAD", "OPTIONS","PUT", "CONNECT", "TRACE", "PATCH"},
		//AllowHeaders:     []string{"Access-control-allow-origin", "Access-Control-Allow-Headers", "authorization", "Origin", "Content-Length", "Content-Type", "Accept", "X-Requested-With", "Content-Type", "Access-Control-Request-Method", "Access-Control-Request-Headers"}, // ,"Accept", "X-Requested-With", "Content-Type", "Access-Control-Request-Method", "Access-Control-Request-Headers"
		AllowOrigins:     []string{"http://localhost:8080", "http://localhost:9091", "http://localhost:80", "http://127.0.0.1:9091", "https://www.orkodcenter.local", "https://orkodcenter.local"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Access-control-allow-origin", "Access-Control-Allow-Headers", "authorization", "Origin", "Content-Length", "Content-Type", "cache-control"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,

		AllowOriginFunc: func(origin string) bool {
			allowed := []string{"http://localhost:8080", "http://localhost:9091", "http://localhost:80", "http://127.0.0.1:9091", "https://www.orkodcenter.local", "https://orkodcenter.local"}
			for _, o := range allowed {
				if o == origin {
					return true
				}
			}
			return false
		},

		MaxAge: 12 * time.Hour,
	}

	//gin.SetMode(gin.DebugMode)
	//gin.SetMode(gin.ReleaseMode)
	//gin.DisableConsoleColor()

	r := gin.Default()
	r.Use(gin.Recovery())
	r.Use(cors.New(corsConfig))

	/*
		   // for serving video/audio files to clients/browsers
		   	if contentType == "video/mp4" {
		               http.ServeFile(w, r, path)
		           } else {
		               w.Header().Add("Content-Type", contentType)
		               w.Write(data)
				   }

				   // below is not tested
			reader := response.Body
			contentLength := response.ContentLength
			contentType := response.Header.Get("Content-Type")

			extraHeaders := map[string]string{
				"Content-Disposition": `attachment; filename="gopher.png"`,
			}

			c.DataFromReader(http.StatusOK, contentLength, contentType, reader, extraHeaders)
	*/

	//Serving Web contents

	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/app")
	})
	// r.StaticFS("/app", http.Dir("./dist"))

	// staticHTML := r.Group("/app")
	// {
	// 	// staticHTML.StaticFS("/", http.Dir("./dist"))
	// 	staticHTML.StaticFS("/", resources.GetStaticFS())
	// }

	/*
		e := echo.New()
		e.Static("/", "dist")
		go e.Start(":80")
	*/
	// r.GET("/*filepath", StaticHandler)

	// Serve the contents over HTTP.
	// r.StaticFS("/home/*filepath", StaticHandler)

	// router.Static("/assets", "./assets")
	// router.StaticFS("/more_static", http.Dir("my_file_system"))
	// r.StaticFile("/favicon.ico", "./dist/favicon.ico")
	//r.Static("/uploadedFiles/documents/", "./uploadedFiles/documents")
	// r.StaticFile("/", "./dist/index.html")
	// staticHTML := gin.Default()
	// staticHTML.StaticFS("/", http.Dir("./dist"))
	// go staticHTML.Run(":80") // running it in a separate goroutine

	api := r.Group("/api")

	// removing ".." from original path, for example "../bin/dataRoot/mediaFiles" so that we have a good api route group

	{

		// Serving meditation video/audio files, to avoid the GIN limitation of router conflicts, the client should send /mediaFiles for files stored under uploadefFiles/mediaFiles
		// media := api.Group(baseRoutePath + "/mediaFiles")
		// {
		// 	media.GET("/*filepath", models.ServeMultimediaFiles)
		// }

		api.POST("/authenticate", models.Authenticate)

		//routes for sujok mobile app
		sujokApi := api.Group("/sujok")
		{
			sujokApi.POST("/requestLicense", sujok.RequestLicense)

			//Authentication is enforced inside the functions
			sujokApi.POST("/getLicenseActivationRequests", sujok.GetLicenseActivationRequests)
			sujokApi.POST("/activateLicenses", sujok.ActivateLicenses)
		}

		// enabling auth for private routes
		api.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))
		// enabling license checks for each request

		// reporting routes
		api.POST("/generateAgenda", models.GenerateAgenda)
	}

	// other routes

	// listen and serve
	// for single PC we are not enabling the configParams.HTTPPort
	// err = r.RunTLS(":"+configParams.HttpsPort, config.ConfigParams.TLSCertLocation, config.ConfigParams.TLSKeyLocation) // listen and serve on 0.0.0.0:8080
	err = r.Run(":" + configParams.HTTPPort)
	// err = r.Run(":9091")
	// err = r.Run(":80")
	logger.CatchFatalError(err)
}

/*
// ensures a single instance of the application is running
func ensureAsingleInstance(appName string) {
	//appName is your-app-name
	s := single.New(appName)
	if err := s.CheckLock(); err != nil && err == single.ErrAlreadyRunning {
		log.Fatal("another instance of the app is already running, exiting")
	} else if err != nil {
		// Another error occurred, might be worth handling it as well
		log.Fatalf("failed to acquire exclusive app lock: %v", err)
	}
	defer s.TryUnlock()

	// log.Println("working")
	time.Sleep(60 * time.Second)
	// log.Println("finished")
}
*/
