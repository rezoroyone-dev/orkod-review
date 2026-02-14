package models

import (
	"time"
)

// Document is the database table
type Document struct {
	// gorm.Model
	ID        uint32    `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	FileName  string    `json:"fileName" gorm:"column:file_name"`
	PersonID  uint32    `json:"personID" gorm:"column:person_id;required;Not Null"`
	Path      string    `json:"path"` // file relative path on server
	CreatedOn time.Time `json:"createdOn" gorm:"column:created_on;DEFAULT:current_timestamp"`
}
