package main

import (
	"PranicServer/auth"
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/invoice"
	"PranicServer/license"
	"PranicServer/logger"
	"PranicServer/models"
	"PranicServer/sms"
	"PranicServer/utilities"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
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
		superUser.UserName = "admin"
		superUser.PassWord = configParams.AdminPassword
		if superUser.PassWord == "" {
			superUser.PassWord = "R8g9f6T@21/N" // Fallback for backward compatibility, but should be set in .env
		}
		superUser.FirstName = "Admin"
		superUser.LastName = "Admin"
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

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/app", fiber.StatusMovedPermanently)
	})

	// Serve static files
	app.Static("/app", "./dist")
	// Note: You'll need to adapt resources.GetStaticFS() for Fiber if needed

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

	api := app.Group("/api")

	// removing ".." from original path, for example "../bin/dataRoot/mediaFiles" so that we have a good api route group
	baseRoutePath := utilities.GetPathWithoutLeadingDots(parentDir)

	{
		publicDir := parentDir + pathSep + "public"

		// Serving meditation video/audio files
		media := api.Group(baseRoutePath + "/mediaFiles")
		media.Get("/*", models.ServeMultimediaFiles)

		// public routes go here, no authentication is required
		public := api.Group("/public")

		// Static file serving
		licenseFiles := parentDir + pathSep + "licenseFiles"
		public.Static("/licenseFiles", licenseFiles)
		public.Static("/images", publicDir+pathSep+"images")
		public.Static("/audio", publicDir+pathSep+"audio")

		// License requests
		public.Post("/createLicenseRequestFile", license.CreateLicenseRequest)
		public.Post("/uploadLicenseFile", license.UploadLicenseFile)
		public.Post("/licenseStatus", license.Status)

		api.Post("/authenticate", auth.Authenticate)

		// SMS Routes and requests for Mobile App go here
		smsRoute := api.Group("/sms")
		smsRoute.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))
		smsRoute.Use(license.CheckLicense)
		smsRoute.Post("/allSMS", sms.GetAllSMS)

		// enabling auth for private routes
		api.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))
		// enabling license checks for each request
		api.Use(license.CheckLicense)

		api.Static(baseRoutePath+pathSep+"uploadedFiles", parentDir+pathSep+"uploadedFiles")
		api.Static("/uploadedFiles", parentDir+pathSep+"uploadedFiles")

		// SMS Routes and requests for Desktop App
		api.Post("/smsTemplates", sms.GetSmsTemplates)
		api.Post("/saveSmsTemplates", sms.SaveSmsTemplates)
		api.Post("/getServerIP", sms.GetServerIP)

		//Invoice
		invoiceRoute := api.Group("/invoice")
		invoiceRoute.Post("/saveTemplate", invoice.SaveTemplate)
		invoiceRoute.Post("/fetchTemplate", invoice.FetchTemplate)

		// people routes
		api.Get("/people", models.GetPersons)
		api.Get("/people/:id", models.GetPerson)
		api.Post("/people", models.CreatePerson)
		api.Post("/people/:id", models.UpdatePerson)
		api.Delete("/people/:id", models.DeletePerson)

		// SuperUser routes
		api.Post("/SuperUser/:id", models.UpdateSuperUser)

		// search routes
		api.Post("/search", models.Search)

		// Healer routes
		api.Post("/findHealers", models.FindHealers)
		api.Post("/getHealer", models.GetHealer)
		api.Post("/getAllHealers", models.GetAllHealers)
		api.Post("/createHealer", models.CreateHealer)
		api.Delete("/deleteHealer/:id", models.DeleteHealer)

		// schedule routes
		api.Post("/scheduleList", models.GetSchedules)
		api.Post("/futureScheduleList", models.GetFutureSchedules)
		api.Get("/schedule/:id", models.GetSchedule)
		api.Post("/createSchedule", models.CreateSchedule)
		api.Post("/updateSchedule", models.UpdateSchedule)

		api.Post("/GetSchedulesByPersonID", models.GetSchedulesByPersonID)
		api.Delete("/deleteSchedule/:id", models.DeleteSchedule)

		// Treatments
		api.Post("/createTreatment", models.CreateTreatment)
		api.Post("/updateTreatment", models.UpdateTreatment)
		api.Delete("/deleteTreatment/:id", models.DeleteTreatment)
		api.Get("/treatmentList/:status/:id", models.GetTreatments)

		// SicknessNatures
		api.Post("/sicknessNatures", models.GetSicknessNatures)
		api.Post("/protocolPDF", models.GetProtocolPDF)

		// Documents
		api.Post("/uploadDocuments", models.UploadDocuments)
		api.Delete("/deleteDocument/:id", models.DeleteDocument)
		api.Get("/document/:id", models.GetDocument)
		api.Get("/documentList/:personID", models.GetDocumentsByPersonID)

		//Centers
		api.Post("/getAllCenters", models.GetAllCenters)
		api.Delete("/center/:id", models.DeleteCenter)
		api.Post("/saveCenter", models.SaveCenter)

		//Meditations
		api.Post("/getAllMeditations", models.GetAllMeditations)
		api.Delete("/meditation/:id", models.DeleteMeditation)
		api.Post("/saveMeditation", models.SaveMeditation)

		// reporting routes
		api.Post("/getTreatmentsReportData", models.GetTreatmentsReportData)
		api.Post("/getPatientsReportData", models.GetPatientsReportData)
		api.Post("/exportToExcel", models.ExportToExcel)
	}

	// other routes

	// listen and serve
	var httpsEnabled bool = configParams.HTTPS_ENABLED == "true"
	if httpsEnabled {
		err = app.ListenTLS(":"+configParams.HTTPSPort, configParams.TLSCertLocation, configParams.TLSKeyLocation)
	} else {
		// For HTTP:
		err = app.Listen(":" + configParams.HTTPPort)
	}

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
