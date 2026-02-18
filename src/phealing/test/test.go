package test

import (
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/models"
	"PranicServer/utilities"
	"errors"
	"math/rand"
	"time"
)

// Result ....
type Result struct {
	ID uint32
	// PersonID      uint32
	FirstName string
	LastName  string
	Phone     string
}

func main2() {
	/*
		t := time.Now()
		rounded := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, t.Location())
		fmt.Println(t)
		fmt.Println(rounded.Format(time.RFC3339))

		// currentTime := time.Now().Truncate(time.Millisecond)
		// fmt.Println("Time is ", currentTime.Format(time.RFC3339))
		//test()
	*/
}

func testLicenseFromMotherBoardSerial() {
	// mbSerial := ghw.BaseboardInfo.SerialNumber
	// fmt.Println("mBSerial", mbSerial)
}

// PopulateDemoData is a test function to generate and insert demo data into database
func PopulateDemoData() error {
	var err error
	db := database.GetConnection()
	if db == nil {
		return errors.New("Can not connect to Database")
	}

	// Note the use of tx as the database handle once you are within a transaction
	if err = db.Error; err != nil {
		return err
	}

	persons := []models.Person{
		{FirstName: "Abdelhakk", LastName: "Bakry", Phone: "+2120614411039", Address: "Luxor", BirthDate: "05-05-1980", BloodGroup: "O+"},
		{FirstName: "Abderrahmane", LastName: "Bakry", Phone: "0021264585255", Address: "Rabat", BirthDate: "15-05-2009", BloodGroup: "A-"},
		{FirstName: "Hamza", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Asmaa", LastName: "Elmoudni", Phone: "0021264585255", Address: "Rabat", BirthDate: "15-05-1980", BloodGroup: "A-"},
		{FirstName: "Jamal", LastName: "Elmoudni", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Elhaj", LastName: "Elmoudni", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Mostafa", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Ahmed", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "ABDO", LastName: "Bakry", Phone: "0614411039", Address: "Luxor", BirthDate: "05-05-1980", BloodGroup: "O+"},
		{FirstName: "Oubaid", LastName: "Elmoudni", Phone: "0021264585255", Address: "Rabat", BirthDate: "15-05-1980", BloodGroup: "A-"},
		{FirstName: "Ali", LastName: "Bakry", Phone: "0021264585255", Address: "Rabat", BirthDate: "15-05-2009", BloodGroup: "A-"},
		{FirstName: "Mohammed", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Jimmy", LastName: "Elmoudni", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Wafaa", LastName: "Elmoudni", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Khalid", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Hussien", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Sabry", LastName: "Bakry", Phone: "0614411039", Address: "Luxor", BirthDate: "05-05-1980", BloodGroup: "O+"},
		{FirstName: "Noh", LastName: "Elmoudni", Phone: "0021264585255", Address: "Rabat", BirthDate: "15-05-1980", BloodGroup: "A-"},
		{FirstName: "Houssam", LastName: "Bakry", Phone: "0021264585255", Address: "Rabat", BirthDate: "15-05-2009", BloodGroup: "A-"},
		{FirstName: "Faten", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Siham", LastName: "Elmoudni", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Nagwa", LastName: "Elmoudni", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Madiha", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
		{FirstName: "Kasmeea", LastName: "Bakry", Phone: "+2125555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
	}

	for index := range persons {
		if err := db.Create(&persons[index]).Error; err != nil {
			return err
		}
	}

	var person models.Person
	err = db.Model(&models.Person{}).First(&person).Error
	logger.CatchError(err)

	var healer models.Healer
	healer = models.Healer{PersonID: person.ID}
	// db.Model(&healer).Association("Person").Append(&person)
	// err = db.Model(&person).Association("PersonID").Append(healer).Error
	// catchError(err)

	if err := db.Save(&healer).Error; err != nil {
		return err
	}

	var asmaa models.Person = persons[3]

	treatments := []models.Treatment{
		{Healers: []models.Healer{healer}, Diagnostic: 3, Nature: 2, TotalCost: 2000, Payed: 500, PersonID: asmaa.ID, StartTime: "11:30", Status: "Closed", Mode: "Local", Comment: "This is a treatment comment"},
		{Healers: []models.Healer{healer}, Diagnostic: 4, Nature: 1, TotalCost: 1500, Payed: 350, PersonID: asmaa.ID, StartTime: "11:30", Status: "Closed", Mode: "remote", Comment: "This is a treatment comment 2"},
		{Healers: []models.Healer{healer}, Diagnostic: 5, Nature: 3, TotalCost: 2000, Payed: 2000, PersonID: asmaa.ID, StartTime: "11:30", Status: "OPEN", Mode: "Local", Comment: "This is a treatment comment 3"},
		{Healers: []models.Healer{healer}, Diagnostic: 6, Nature: 2, TotalCost: 3500, Payed: 2580, PersonID: asmaa.ID, StartTime: "11:30", Status: "closed", Mode: "REMOTE", Comment: "This is a treatment comment 4"},
		{Healers: []models.Healer{healer}, Diagnostic: 7, Nature: 2, TotalCost: 1500, Payed: 850, PersonID: asmaa.ID, StartTime: "11:30", Status: "open", Mode: "Local", Comment: "This is a treatment comment 5"},
		{Healers: []models.Healer{healer}, Diagnostic: 8, Nature: 2, TotalCost: 450, Payed: 350, PersonID: asmaa.ID, StartTime: "11:30", Status: "Closed", Mode: "remote", Comment: "This is a treatment comment 6"},
		{Healers: []models.Healer{healer}, Diagnostic: 9, Nature: 2, TotalCost: 750, Payed: 340, PersonID: asmaa.ID, StartTime: "11:30", Status: "Open", Mode: "Local", Comment: "This is a treatment comment 7"},
		{Healers: []models.Healer{healer}, Diagnostic: 10, Nature: 4, TotalCost: 820, Payed: 387, PersonID: asmaa.ID, StartTime: "11:30", Status: "Closed", Mode: "Remote", Comment: "This is a treatment comment 8"},
		{Healers: []models.Healer{healer}, Diagnostic: 11, Nature: 2, TotalCost: 500, Payed: 500, PersonID: asmaa.ID, StartTime: "11:30", Status: "Closed", Mode: "LOCAL", Comment: "This is a treatment comment 9"},
		{Healers: []models.Healer{healer}, Diagnostic: 12, Nature: 2, TotalCost: 2000, Payed: 1780, PersonID: asmaa.ID, StartTime: "11:30", Status: "open", Mode: "Local", Comment: "This is a treatment comment 10"},
		{Healers: []models.Healer{healer}, Diagnostic: 13, Nature: 3, TotalCost: 1525.5, Payed: 728, PersonID: asmaa.ID, StartTime: "11:30", Status: "open", Mode: "remote", Comment: "This is a treatment comment 11"},
		{Healers: []models.Healer{healer}, Diagnostic: 14, Nature: 2, TotalCost: 358.258, Payed: 254, PersonID: asmaa.ID, StartTime: "11:30", Status: "Closed", Mode: "Local", Comment: "This is a treatment comment 12"},
		{Healers: []models.Healer{healer}, Diagnostic: 15, Nature: 1, TotalCost: 127.658, Payed: 56, PersonID: asmaa.ID, StartTime: "11:30", Status: "open", Mode: "remote", Comment: "This is a treatment comment 13"},
		{Healers: []models.Healer{healer}, Diagnostic: 16, Nature: 2, TotalCost: 10500.258, Payed: 8000, PersonID: asmaa.ID, StartTime: "11:30", Status: "Closed", Mode: "Local", Comment: "This is a treatment comment 14"},
	}

	healers := []models.Healer{healer}
	schedules := []models.Schedule{
		{Title: "1st Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Luxor" */},
		{Title: "2nd Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Cairo" */},
		{Title: "3rd Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Rabat" */},
		{Title: "4th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Salé" */},
		{Title: "5th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Egypt" */},
		{Title: "6th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Morocco" */},
		{Title: "7th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Asfi" */},
		{Title: "8th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Assuit" */},
		{Title: "9th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Luxor" */},
		{Title: "10th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Cairo" */},
		{Title: "11th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Rabat" */},
		{Title: "12th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Salé" */},
		{Title: "13th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Egypt" */},
		{Title: "14th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Morocco" */},
		{Title: "15th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Asfi" */},
		{Title: "16th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Assuit" */},
		{Title: "17th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Luxor" */},
		{Title: "18th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Cairo" */},
		{Title: "19th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Rabat" */},
		{Title: "20th Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Salé" */},
		{Title: "21st Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /*  Location: "Egypt" */},
		{Title: "22 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Luxor" */},
		{Title: "23 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Cairo" */},
		{Title: "24 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Rabat" */},
		{Title: "25 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Salé" */},
		{Title: "26 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Egypt" */},
		{Title: "27 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Morocco" */},
		{Title: "28 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Asfi" */},
		{Title: "29 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Luxor" */},
		{Title: "30 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Cairo" */},
		{Title: "31 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Rabat" */},
		{Title: "32 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Salé" */},
		{Title: "33 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Egypt" */},
		{Title: "34 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Morocco" */},
		{Title: "35 Scedule", Guide: 0, CalendarID: 1, Busy: false, Healers: healers /* Location: "Asfi" */},
	}

	colorIndex := 0
	start := time.Now()
	stIndex := 3
	for index := range schedules {
		schedules[index].StartDate = start
		schedules[index].EndDate = start.Add(30 * time.Minute)
		if stIndex >= (len(persons) - 10) {
			stIndex = 3
		}
		var inc int = 0
		if index%2 == 0 {
			inc = 2
		} else {
			inc = 1
		}
		var number int = rand.Intn(stIndex) + 3
		var attendees []models.Person = persons[number:(number + inc)]
		schedules[index].Attendees = attendees
		if colorIndex >= len(models.SchedulesBgColors) {
			colorIndex = 0
		}
		schedules[index].BgColor = models.SchedulesBgColors[colorIndex]
		// schedules[index].Color = "white"
		if schedules[index].CenterID <= 0 {
			err = db.Model(&models.Schedule{}).Omit("center_id", "center").Save(&schedules[index]).Error
		} else {
			err = db.Save(&schedules[index]).Error
		}
		if err != nil {
			return err
		}
		start = start.Add(4 * time.Hour)
		colorIndex++
		stIndex++
	}

	start = time.Now()
	for index := range treatments {
		treatments[index].StartDate = start.Add(60 * time.Minute)
		// schedule.HealerID = 0
		if err := db.Save(&treatments[index]).Error; err != nil {
			return err
		}
		start = start.Add(1 * time.Hour)
	}

	parentDir := config.GetDataRoot()
	pathSep := utilities.GetPathSeparator()

	meditations := []models.Meditation{
		{Name: "MEDITATION AUTO", MedType: 0, Path: "https://youtu.be/unetHhb9qp8", Comment: "La relaxation la plus profonde et la baisse du stress"},
		{Name: "Twin hearts meditation", MedType: 1, Path: parentDir + pathSep + "mediaFiles/fatiha", Comment: "Les Coeurs Jumeaux se rapportent au chakra du coeur qui est le centre du coeur émotionnel et au chakra de la couronne qui est le centre du coeur divin"},
		{Name: "Meditation G.chakral", MedType: 1, Path: parentDir + pathSep + "mediaFiles/falaq", Comment: "5th Chakra Tone for healing and adjustment"},
	}

	for index := range meditations {
		// meditations[index].ManagerID = person.ID
		err := db.Save(&meditations[index]).Error
		logger.CatchError(err)
	}

	/*
		var personSchedule models.PersonSchedule

		var firstSchedule models.Schedule
		db.Model(&models.Schedule{}).First(&firstSchedule)

		personSchedule = models.PersonSchedule{PersonID: person.ID, ScheduleID: firstSchedule.ID}

		err = db.Create(&personSchedule).Error
		if err != nil {
			return err
		}
	*/
	// db.Model(&schedule.Persons).Preload(column string, conditions ...interface{})

	centers := []models.Center{
		{Name: "First Center", City: "Rabat", Address: "Success street", ManagerName: person.FirstName + " " + person.LastName, Email: "test@mail.com", Phone: "00212564564564", Photo: "public/images/Chakras.jpg"},
		{Name: "Second Center", City: "Rabat", ManagerName: person.FirstName + " " + person.LastName, Phone: "+21222500037", Email: "pranic@gEmail.com", Address: "rue lune rabat"},
		{Name: "Third Center", City: "Luxor", ManagerName: person.FirstName + " " + person.LastName, Phone: "+21222500037", Email: "pranic@gEmail.com", Address: "rue lune rabat", Photo: "public/images/Chakras.jpg"},
		{Name: "Fourth Center", City: "Cairo", ManagerName: person.FirstName + " " + person.LastName, Phone: "+21222500037", Email: "pranic@gEmail.com", Address: "rue lune rabat"},
		{Name: "Fifth Center", City: "Casablanca", ManagerName: person.FirstName + " " + person.LastName, Phone: "+21222500037", Email: "pranic@gEmail.com", Address: "rue lune rabat", Photo: "public/images/Chakras.jpg"},
	}

	for index := range centers {
		// centers[index].ManagerID = person.ID
		err := db.Save(&centers[index]).Error
		logger.CatchError(err)
	}
	/*
		// using a struct then select query to map to this struct after this construct the main struct with Manager sub struct injected and send the results back to front end
		type centerOut struct {
			//gorm.Model
			ID        uint32 `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
			ManagerID uint32 `json:"manager_id" gorm:"column:manager_id;not null"`
			Name      string `json:"name" gorm:"column:name;unique_index:uq_CenterName;not null"`
			Phone     string `json:"phone" gorm:"column:phone;not null"`
			Email     string `json:"email"`
			Address   string `json:"address"`
			City      string `json:"city"`
			Photo     string `json:"photo" gorm:"column:photo"`

			ManagerFirstName string `json:"managerFirstName" gorm:"column:manager_first_name;not null"`
			ManagerLastName  string `json:"managerLastName" gorm:"column:manager_last_name;not null"`
		}
		var cenOut centerOut
		err = db.Raw("SELECT * from centers,persons WHERE centers.manager_id = persons.id and centers.id =?", centers[0].ID).Scan(&cenOut).Error
		catchError(err)
		log.Println(cenOut)

		centerManager := models.Person{ID: cenOut.ManagerID, FirstName: cenOut.ManagerFirstName, LastName: cenOut.ManagerLastName}
		center := models.Center{ID: cenOut.ID, Manager: centerManager, Name: cenOut.Name, City: cenOut.City, Email: cenOut.Email, Address: cenOut.Address, ManagerID: cenOut.ManagerID, Phone: cenOut.Phone, Photo: cenOut.Photo}

		log.Println(center)
	*/
	return nil
}

/* // PopulateDemoData is a test function to generate and insert demo data into database
func PopulateDemoData() error {
	db := database.GetConnection()
	if db == nil {
		return errors.New("Can not connect to Database")
	}

	// Note the use of tx as the database handle once you are within a transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Error; err != nil {
		return err
	}

	persons := []models.Person{
		{FirstName: "Abdelhakk", LastName: "Bakry", Phone: "0614411039", Address: "Luxor", BirthDate: "05-05-1980", BloodGroup: "O+"},
		{FirstName: "Asmaa", LastName: "Elmoudni", Phone: "0021264585255", Address: "Rabat", BirthDate: "15-05-1980", BloodGroup: "A-"},
		{FirstName: "Abderrahmane", LastName: "Bakry", Phone: "0021264585255", Address: "Rabat", BirthDate: "15-05-2009", BloodGroup: "A-"},
		{FirstName: "Hamza", LastName: "Bakry", Phone: "5555555555", Address: "Hay Elshams", BirthDate: "15-05-2013", BloodGroup: "O-"},
	}

	for _, person := range persons {
		if err := tx.Create(&person).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	var person models.Person
	tx.Model(&models.Person{}).First(&person)

	var healer models.Healer
	// healer = models.Healer{PersonID: person.ID}
	// tx.Model(&healer).Association("Person").Append(&person)
	tx.Model(&healer).Association("PersonID").Append(person.ID)
	if err := tx.Save(&healer).Error; err != nil {
		tx.Rollback()
		return err
	}

	schedules := []models.Schedule{
		{Title: "First Scedule", Guide: 0, CalendarID: 1, Busy: false, HealerID: healer.ID, Location: "Luxor"},
		{Title: "2nd Scedule", Guide: 0, CalendarID: 1, Busy: false, HealerID: healer.ID, Location: "Luxor"},
		{Title: "3rd Scedule", Guide: 0, CalendarID: 1, Busy: false, HealerID: healer.ID, Location: "Luxor"},
		{Title: "4th Scedule", Guide: 0, CalendarID: 1, Busy: false, HealerID: healer.ID, Location: "Luxor"},
		{Title: "5th Scedule", Guide: 0, CalendarID: 1, Busy: false, HealerID: healer.ID, Location: "Luxor"},
		{Title: "6th Scedule", Guide: 0, CalendarID: 1, Busy: false, HealerID: healer.ID, Location: "Luxor"},
		{Title: "7th Scedule", Guide: 0, CalendarID: 1, Busy: false, HealerID: healer.ID, Location: "Luxor"},
	}

	start := time.Now()
	for _, schedule := range schedules {
		schedule.StartDate = start
		schedule.EndDate = start.Add(30 * time.Minute)
		tx.Model(&schedule).Association("Attendees").Append(&persons)
		// schedule.Attendees = persons
		if err := tx.Create(&schedule).Error; err != nil {
			tx.Rollback()
			return err
		}
		start = start.Add(1 * time.Hour)
	}

	var personSchedule models.PersonSchedule

	var firstSchedule models.Schedule
	tx.Model(&models.Schedule{}).First(&firstSchedule)

	personSchedule = models.PersonSchedule{PersonID: person.ID, ScheduleID: firstSchedule.ID}

	err := tx.Create(&personSchedule).Error
	if err != nil {
		tx.Rollback()
		return err
	}
	// db.Model(&schedule.Persons).Preload(column string, conditions ...interface{})
	return tx.Commit().Error
}
*/
