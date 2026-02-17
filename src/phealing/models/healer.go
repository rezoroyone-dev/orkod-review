package models

// Healer is the database table
type Healer struct {
	//gorm.Model
	ID        uint32     `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	PersonID  uint32     `json:"personID" gorm:"column:person_id;unique;not null" sql:"FOREIGN KEY PersonID REFERENCES persons(id) ON UPDATE RESTRICT ON DELETE RESTRICT;"`
	Person    Person     `json:"person" gorm:"foreignkey:PersonID;association_foreignkey:ID"`
	Level     Level      `json:"level" gorm:"column:level;not null;DEFAULT:1"`
	Schedules []Schedule `json:"schedules" gorm:"many2many:schedules_healers"`
}
