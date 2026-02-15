package models

import (
	"time"
)

// HealerAvailability represents the working hours or slots for a healer
type HealerAvailability struct {
	ID        uint32    `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	HealerID  uint32    `json:"healerID" gorm:"column:healer_id;not null;REFERENCES healers(id)"`
	DayOfWeek int       `json:"dayOfWeek" gorm:"column:day_of_week;not null"` // 0-6 (Sunday-Saturday)
	StartTime string    `json:"startTime" gorm:"column:start_time;not null"`   // e.g., "09:00"
	EndTime   string    `json:"endTime" gorm:"column:end_time;not null"`       // e.g., "17:00"
	IsActive  bool      `json:"isActive" gorm:"column:is_active;not null;DEFAULT:true"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TableName sets the table name
func (HealerAvailability) TableName() string {
	return "healer_availabilities"
}
