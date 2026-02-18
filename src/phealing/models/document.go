package models

import (
	"time"
)

// Document is the database table
type Document struct {
	ID        uint32    `json:"id" gorm:"primaryKey;autoIncrement"`
	FileName  string    `json:"fileName" gorm:"column:file_name"`
	PersonID  uint32    `json:"personID" gorm:"column:person_id;not null"`
	Path      string    `json:"path"`
	CreatedOn time.Time `json:"createdOn" gorm:"column:created_on;default:current_timestamp"`
}
