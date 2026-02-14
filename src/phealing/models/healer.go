package models

// Healer is the database table
type Healer struct {
	//gorm.Model
	ID        uint32     `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	PersonID  uint32     `json:"personID" gorm:"column:person_id;unique;not null;foreignkey:PersonID;association_foreignkey:ID" sql:"FOREIGN KEY PersonID REFERENCES persons(id) ON UPDATE RESTRICT ON DELETE RESTRICT;"`
	Level     Level      `json:"level" gorm:"column:level;not null;DEFAULT:1"`
	Schedules []Schedule `json:"schedules" gorm:"column:schedules;foreignkey:HealerID;association_foreignkey:ID"`
}
