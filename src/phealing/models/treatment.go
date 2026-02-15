package models

import (
	"time"
)

// Treatment is the database table
type Treatment struct {
	// gorm.Model
	ID         uint32    `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	PersonID   uint32    `json:"personID" gorm:"column:person_id"`
	Healers    []Healer  `json:"healers" gorm:"many2many:treatments_healers;REFERENCES treatments_healers(treatment_id)"`
	Nature     uint32    `json:"nature" gorm:"required;Not Null"` // treatment nature de soin, description
	Diagnostic uint32    `json:"diagnostic" gorm:"required;Not Null"`
	Status     string    `json:"status" gorm:"required;Not Null"` // closed open inprogress
	Comment    string    `json:"comment"`
	StartDate  time.Time `json:"startDate" gorm:"column:start_date;required;Not Null"`
	StartTime  string    `json:"startTime" gorm:"column:start_time;required;Not Null"`
	TotalCost  float32   `json:"totalCost" gorm:"column:total_cost;required;Not Null"`
	Payed      float32   `json:"payed" gorm:"required;Not Null"`
	Mode       string    `json:"mode"`
}

// TreatmentHealer join table for the manytomany relation between Healer and Treatment tables
type TreatmentHealer struct {
	HealerID    uint32 `json:"healerID"    gorm:"column:healer_id;not null"`
	TreatmentID uint32 `json:"treatmentID" gorm:"column:treatment_id;not null"`
}

// TableName sets the table name
func (TreatmentHealer) TableName() string {
	return "treatments_healers"
}
