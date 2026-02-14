package auth

import (
	"PranicServer/logger"
	"PranicServer/models"
	"log"

	"github.com/jinzhu/gorm"
)

// SeedAdminUser ensures a default admin user exists
func SeedAdminUser(db *gorm.DB, adminPassword string) {
	var superUser models.SuperUser
	err := db.Table("super_users").First(&superUser).Error
	if err != nil && !gorm.IsRecordNotFoundError(err) {
		panic(err)
	}

	if superUser.ID <= 0 {
		superUser.ID = 1
		superUser.UserName = "admin"
		superUser.PassWord = adminPassword
		if superUser.PassWord == "" {
			superUser.PassWord = "R8g9f6T@21/N" // Fallback for backward compatibility
		}
		superUser.FirstName = "Admin"
		superUser.LastName = "Admin"
		pass, err := GenerateHashFromPassword(superUser.PassWord)
		if err != nil {
			log.Fatalln("Error generating default user password, after initial database setup", err)
		}
		superUser.PassWord = pass
		err = db.Save(&superUser).Error
		logger.CatchError(err)
	}
}
