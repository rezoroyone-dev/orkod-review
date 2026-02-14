package database

import (
	"PranicServer/models"
	"errors"

	"github.com/jinzhu/gorm"
)

// MigrateDB :Migrate the schema
func MigrateDB(db *gorm.DB) {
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
}

// CreateDefaultMeditations generates and insert default meditations data into database
func CreateDefaultMeditations(db *gorm.DB) error {
	if db == nil {
		return errors.New("can not connect to database")
	}

	var count int64
	err := db.Model(&models.Meditation{}).Count(&count).Error
	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	meditations := []models.Meditation{
		{Name: "Twin hearts meditation", MedType: 0, Path: "https://youtu.be/unetHhb9qp8", Comment: "Les Coeurs Jumeaux se rapportent au chakra du coeur qui est le centre du coeur émotionnel et au chakra de la couronne qui est le centre du coeur divin"},
	}

	for index := range meditations {
		err := db.Save(&meditations[index]).Error
		if err != nil {
			return err
		}
	}

	return nil
}
