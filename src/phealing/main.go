package main

import (
	"PranicServer/auth"
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/invoice"
	"PranicServer/license"
	"PranicServer/logger"
	"PranicServer/models"
	"PranicServer/resources"
	"PranicServer/sms"
	"PranicServer/utilities"
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	// To insure single instance only is runing
)

// var person *models.Person
// var schedule *models.Schedule
var db *gorm.DB
var configParams *config.ParamsStruct
var parentDir string
var pathSep string = utilities.GetPathSeparator()

func init() {
	// ensureAsingleInstance(os.Args[0])
	logger.Start()

	configParams = config.GetConfigParams()
	parentDir = config.GetDataRoot()
	// logFile := config.GetLogFile()
	// gin.SetMode(gin.ReleaseMode)

	// if configParams.Debug == "true" {
	// 	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.Llongfile)
	// 	log.SetOutput(logFile)
	// 	log.SetPrefix("[DEBUG] ")
	// 	gin.DefaultWriter = logFile
	// }

	license.PerformLicenseChecks()
	//fmt.Println("Main Initializing !!!")
	db = database.GetConnection()
	//if config.ConfigParams.Debug == "true" {
	//gormLogger := log.New(gin.DefaultWriter, "GORM DEBUG", 2)
	// gormLogger := log.New(os.Stdout, "GORM DEBUG", log.LstdFlags)
	//}

	if db == nil {
		log.Println("ERROR: Can not acess database, please try again later")
		return
	}

	migrateDB(db)

	var superUser models.SuperUser
	err := db.Table("super_users").First(&superUser).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		panic(err)
	}

	if superUser.ID <= 0 {
		superUser.ID = 1
		superUser.UserName = "rabii"
		superUser.PassWord = "R8g9f7T@2/N"
		pass, err := auth.GenerateHashFromPassword(superUser.PassWord)
		if err != nil {
			log.Fatalln("Error generating default user password, after initial database setup", err)
		}
		superUser.PassWord = pass
		err = db.Save(&superUser).Error
		logger.CatchError(err)
	}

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
	defer db.Close()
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
			license.PerformLicenseChecks()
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
		AllowOrigins:     []string{"http://localhost:8080", "http://localhost:9091", "http://localhost:80"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Access-control-allow-origin", "Access-Control-Allow-Headers", "authorization", "Origin", "Content-Length", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,

		AllowOriginFunc: func(origin string) bool {
			// return origin == "https://localhost:9091"
			return true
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

	staticHTML := r.Group("/app")
	{
		// staticHTML.StaticFS("/", http.Dir("./dist"))
		staticHTML.StaticFS("/", resources.GetStaticFS())
	}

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
	baseRoutePath := utilities.GetPathWithoutLeadingDots(parentDir)

	{
		publicDir := parentDir + pathSep + "public"

		// Serving meditation video/audio files, to avoid the GIN limitation of router conflicts, the client should send /mediaFiles for files stored under uploadefFiles/mediaFiles
		media := api.Group(baseRoutePath + "/mediaFiles")
		{
			media.GET("/*filepath", models.ServeMultimediaFiles)
		}

		// public routes go here, no authentication is required
		public := api.Group("/public")
		{
			publicMedia := api.Group(publicDir)
			publicMedia.Static("", publicDir)

			// public.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))

			licenseFiles := parentDir + pathSep + "licenseFiles"
			public.Static("/licenseFiles", licenseFiles)
			// public.Static("/licenseFiles", "./licenseFiles")

			// public.Static("/images", publicDir+pathSep+"images")
			// public.Static("/audio", publicDir+pathSep+"audio")
			public.Static("/images", publicDir+pathSep+"images")
			public.Static("/audio", publicDir+pathSep+"audio")

			// License requests
			public.POST("/createLicenseRequestFile", license.CreateLicenseRequest)
			public.POST("/uploadLicenseFile", license.UploadLicenseFile)
			public.POST("/licenseStatus", license.Status)
		}

		api.POST("/authenticate", models.Authenticate)

		// SMS Routes and requests for Mobile App go here
		smsRoute := api.Group("/sms")
		smsRoute.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))
		smsRoute.Use(license.CheckLicense) // enabling license checks for each request
		{
			smsRoute.POST("allSMS", sms.GetAllSMS)
			// go smsRoute.Run(":8081") // running it in a separate goroutine
		}

		// enabling auth for private routes
		api.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))
		// enabling license checks for each request
		api.Use(license.CheckLicense)

		api.Static(baseRoutePath+pathSep+"uploadedFiles", parentDir+pathSep+"uploadedFiles")
		api.Static("/uploadedFiles", parentDir+pathSep+"uploadedFiles")

		// SMS Routes and requests for Desktop App
		api.POST("/smsTemplates", sms.GetSmsTemplates)
		api.POST("/saveSmsTemplates", sms.SaveSmsTemplates)
		api.POST("/getServerIP", sms.GetServerIP)

		//Invoice
		invoiceRoute := api.Group("/invoice")
		{
			invoiceRoute.POST("/saveTemplate", invoice.SaveTemplate)
			invoiceRoute.POST("/fetchTemplate", invoice.FetchTemplate)
		}

		// people routes
		api.GET("/people", models.GetPersons)
		api.GET("/people/:id", models.GetPerson)
		api.POST("/people", models.CreatePerson)
		api.POST("/people/:id", models.UpdatePerson)
		api.DELETE("/people/:id", models.DeletePerson)

		// SuperUser routes
		// api.GET("/SuperUser", models.GetSuperUsers)
		// api.GET("/SuperUser/:id", models.GetSuperUser)
		// api.POST("/SuperUser", models.CreateSuperUser)
		//api.POST("/SuperUser", models.GetSuperUserByUserName)
		api.POST("/SuperUser/:id", models.UpdateSuperUser)
		// api.DELETE("/SuperUser/:id", models.DeleteSuperUser)

		// search routes
		api.POST("/search", models.Search)

		// Healer routes
		api.POST("/findHealers", models.FindHealers)
		api.POST("/getHealer", models.GetHealer)
		api.POST("/getAllHealers", models.GetAllHealers)
		api.POST("/createHealer", models.CreateHealer)
		api.DELETE("/deleteHealer/:id", models.DeleteHealer)

		// schedule routes
		api.POST("/scheduleList", models.GetSchedules)
		api.POST("/futureScheduleList", models.GetFutureSchedules)
		// api.POST("/todaySchedules", models.GetTodaySchedules)
		api.GET("/schedule/:id", models.GetSchedule)
		api.POST("/createSchedule", models.CreateSchedule)
		api.POST("/updateSchedule", models.UpdateSchedule)

		api.POST("/GetSchedulesByPersonID", models.GetSchedulesByPersonID)
		api.DELETE("/deleteSchedule/:id", models.DeleteSchedule)

		// Treatments
		api.POST("/createTreatment", models.CreateTreatment)
		api.POST("/updateTreatment", models.UpdateTreatment)
		api.DELETE("/deleteTreatment/:id", models.DeleteTreatment)
		api.GET("/treatmentList/:status/:id", models.GetTreatments)

		// SicknessNatures
		api.POST("/sicknessNatures", models.GetSicknessNatures)
		api.POST("/protocolPDF", models.GetProtocolPDF)

		// Documents
		api.POST("/uploadDocuments", models.UploadDocuments)
		api.DELETE("/deleteDocument/:id", models.DeleteDocument)
		api.GET("/document/:id", models.GetDocument)
		api.GET("/documentList/:personID", models.GetDocumentsByPersonID)

		//Centers
		api.POST("/getAllCenters", models.GetAllCenters)
		api.DELETE("/center/:id", models.DeleteCenter)
		api.POST("/saveCenter", models.SaveCenter)

		//Meditations
		api.POST("/getAllMeditations", models.GetAllMeditations)
		api.DELETE("/meditation/:id", models.DeleteMeditation)
		api.POST("/saveMeditation", models.SaveMeditation)

		// reporting routes
		api.POST("/getTreatmentsReportData", models.GetTreatmentsReportData)
		api.POST("/getPatientsReportData", models.GetPatientsReportData)
		api.POST("/exportToExcel", models.ExportToExcel)
	}

	// other routes

	// listen and serve
	// for single PC we are not enabling the configParams.HTTPPort
	// err = r.RunTLS(":"+configParams.HttpsPort, configParams.TLSCertLocation, configParams.TLSKeyLocation)
	

	err = r.RunTLS(":"+configParams.HTTPSPort, configParams.TLSCertLocation, configParams.TLSKeyLocation)
	// err = r.Run(":" + configParams.HTTPPort)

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

// migrateDB :Migrate the schema
func migrateDB(db *gorm.DB) {
	// var person *models.Person
	// var schedule *models.Schedule

	dropAllTables := false
	// createDemoData := false

	if dropAllTables {
		db.DropTableIfExists(&models.ScheduleSicknessNature{})
		db.DropTableIfExists(&models.SicknessNature{})
		db.DropTableIfExists(&models.PersonSchedule{})
		db.DropTableIfExists(&models.ScheduleMeditation{})
		db.DropTableIfExists(&models.Schedule{})
		db.DropTableIfExists(&models.Treatment{})
		db.DropTableIfExists(&models.Document{})
		db.DropTableIfExists(&models.Healer{})
		db.DropTableIfExists(&models.SuperUser{})
		db.DropTableIfExists(&models.Center{})
		db.DropTableIfExists(&models.Person{})
		db.DropTableIfExists(&models.Meditation{})
	}

	db.AutoMigrate(&models.Person{})
	db.AutoMigrate(&models.SuperUser{})
	db.AutoMigrate(&models.Healer{})
	db.AutoMigrate(&models.Center{})
	db.AutoMigrate(&models.Meditation{})
	db.AutoMigrate(&models.Schedule{})
	db.AutoMigrate(&models.PersonSchedule{})
	db.AutoMigrate(&models.Treatment{})
	db.AutoMigrate(&models.Document{})
	db.AutoMigrate(&models.ScheduleMeditation{})
	db.AutoMigrate(&models.SicknessNature{})
	db.AutoMigrate(&models.ScheduleSicknessNature{})

	// db.DropTableIfExists(&Treatment{}, &Person{})
	// db.AutoMigrate(&Treatment{}, &Person{})

	// err := db.Model(&models.Person{}).Association("Treatments").Error
	// catchError(err)
	// db.Model(&person).Association("Schedules")
	if db.Dialect().GetName() != "sqlite3" {
		// Foreign keys must be defined manually
		db.Model(&models.Healer{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")
		// db.Model(&Person{}).AddUniqueIndex("uq_firstName_lastName", "first_name", "last_name")
		db.Model(&models.Treatment{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")
		db.Model(&models.Schedule{}).AddForeignKey("healer_id", "healers(id)", "RESTRICT", "RESTRICT")

		// disabled below constraint as it blocks creating a schedule
		// db.Model(&models.Schedule{}).AddForeignKey("center_id", "centers(id)", "RESTRICT", "RESTRICT")

		db.Model(&models.PersonSchedule{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")
		db.Model(&models.PersonSchedule{}).AddForeignKey("schedule_id", "schedules(id)", "CASCADE", "RESTRICT")

		db.Model(&models.ScheduleMeditation{}).AddForeignKey("schedule_id", "schedules(id)", "CASCADE", "RESTRICT")
		db.Model(&models.ScheduleMeditation{}).AddForeignKey("meditation_id", "meditations(id)", "CASCADE", "RESTRICT")

		db.Model(&models.Document{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")
		//db.Model(&models.Center{}).AddForeignKey("manager_id", "persons(id)", "RESTRICT", "RESTRICT")
	}

	// if createDemoData {
	// 	err := test.PopulateDemoData()
	// 	logger.CatchError(err)
	// }
	// err := models.CreateDefaultMeditations()
	// logger.CatchError(err)
}
