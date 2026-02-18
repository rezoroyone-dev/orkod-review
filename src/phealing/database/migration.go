package database

import (
	"PranicServer/models"
	"errors"
	"os"
	"time"

	"github.com/jinzhu/gorm"
)

// MigrateDB :Migrate the schema
func MigrateDB(db *gorm.DB) {
	// dropAllTables is controlled by the DROP_ALL_TABLES env var.
	// It must be explicitly set to "true" to take effect — never enabled by default.
	dropAllTables := os.Getenv("DROP_ALL_TABLES") == "true"

	if dropAllTables {
		db.DropTableIfExists(&models.ScheduleSicknessNature{})
		db.DropTableIfExists(&models.SicknessNature{})
		db.DropTableIfExists(&models.PersonSchedule{})
		db.DropTableIfExists(&models.ScheduleHealer{})
		db.DropTableIfExists(&models.TreatmentHealer{})
		db.DropTableIfExists(&models.ScheduleMeditation{})
		db.DropTableIfExists(&models.Schedule{})
		db.DropTableIfExists(&models.Treatment{})
		db.DropTableIfExists(&models.Document{})
		db.DropTableIfExists(&models.Healer{})
		db.DropTableIfExists(&models.HealerAvailability{})
		db.DropTableIfExists(&models.RolePermission{})
		db.DropTableIfExists(&models.Role{})
		db.DropTableIfExists(&models.Permission{})
		db.DropTableIfExists(&models.SuperUser{})
		db.DropTableIfExists(&models.Center{})
		db.DropTableIfExists(&models.Person{})
		db.DropTableIfExists(&models.Meditation{})
		db.DropTableIfExists(&models.AuditLog{})
		db.DropTableIfExists(&models.ContactMessage{})
	}

	db.AutoMigrate(&models.Person{})
	db.AutoMigrate(&models.Permission{})
	db.AutoMigrate(&models.Role{})
	
	// Ensure redundant columns are removed if they were accidentally created
	if db.HasTable(&models.SuperUser{}) {
		db.Model(&models.SuperUser{}).DropColumn("first_name")
		db.Model(&models.SuperUser{}).DropColumn("last_name")
	}
	if db.HasTable(&models.Schedule{}) {
		db.Model(&models.Schedule{}).DropColumn("healer_id")
	}
	if db.HasTable(&models.Treatment{}) {
		db.Model(&models.Treatment{}).DropColumn("healer_id")
	}
	db.AutoMigrate(&models.SuperUser{})
	db.AutoMigrate(&models.Healer{})
	db.AutoMigrate(&models.HealerAvailability{})
	db.AutoMigrate(&models.Center{})
	db.AutoMigrate(&models.Meditation{})
	db.AutoMigrate(&models.Schedule{})
	db.AutoMigrate(&models.PersonSchedule{})
	db.AutoMigrate(&models.ScheduleHealer{})
	db.AutoMigrate(&models.TreatmentHealer{})
	db.AutoMigrate(&models.Treatment{})
	db.AutoMigrate(&models.Document{})
	db.AutoMigrate(&models.ScheduleMeditation{})
	db.AutoMigrate(&models.SicknessNature{})
	db.AutoMigrate(&models.ScheduleSicknessNature{})
	db.AutoMigrate(&models.AuditLog{})
	db.AutoMigrate(&models.ContactMessage{})

	if db.Dialect().GetName() != "sqlite3" {
		// Foreign keys must be defined manually
		db.Model(&models.SuperUser{}).AddForeignKey("role_id", "roles(id)", "RESTRICT", "RESTRICT")
		db.Model(&models.SuperUser{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")
		db.Model(&models.Healer{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")
		db.Model(&models.HealerAvailability{}).AddForeignKey("healer_id", "healers(id)", "CASCADE", "RESTRICT")
		
		db.Model(&models.Treatment{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")

		db.Model(&models.PersonSchedule{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")
		db.Model(&models.PersonSchedule{}).AddForeignKey("schedule_id", "schedules(id)", "CASCADE", "RESTRICT")

		db.Model(&models.ScheduleHealer{}).AddForeignKey("healer_id", "healers(id)", "RESTRICT", "RESTRICT")
		db.Model(&models.ScheduleHealer{}).AddForeignKey("schedule_id", "schedules(id)", "CASCADE", "RESTRICT")

		db.Model(&models.TreatmentHealer{}).AddForeignKey("healer_id", "healers(id)", "RESTRICT", "RESTRICT")
		db.Model(&models.TreatmentHealer{}).AddForeignKey("treatment_id", "treatments(id)", "CASCADE", "RESTRICT")

		db.Model(&models.ScheduleMeditation{}).AddForeignKey("schedule_id", "schedules(id)", "CASCADE", "RESTRICT")
		db.Model(&models.ScheduleMeditation{}).AddForeignKey("meditation_id", "meditations(id)", "CASCADE", "RESTRICT")

		db.Model(&models.Document{}).AddForeignKey("person_id", "persons(id)", "RESTRICT", "RESTRICT")
	}
}

// CleanupAuditLogs removes audit logs older than 2 years
func CleanupAuditLogs(db *gorm.DB) {
	if db == nil {
		return
	}
	twoYearsAgo := time.Now().AddDate(-2, 0, 0)
	db.Where("created_at < ?", twoYearsAgo).Delete(&models.AuditLog{})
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
