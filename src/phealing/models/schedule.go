package models

import (
	"time"
)

// Schedule is the database table
type Schedule struct {
	// gorm.Model
	ID              uint32           `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	Healers         []Healer         `json:"healers" gorm:"many2many:schedules_healers;REFERENCES schedules_healers(schedule_id)"`
	CalendarID      uint32           `json:"calendarID,string" gorm:"column:calendar_id;DEFAULT:1"`
	CenterID        int              `json:"centerID" gorm:"column:center_id;REFERENCES centers(id);DEFAULT:-1"`
	Center          Center           `json:"center"`
	StartDate       time.Time        `json:"start" gorm:"column:start_date;type:timestamptz;not null"`
	EndDate         time.Time        `json:"end" gorm:"column:end_date;type:timestamptz;not null"`
	Title           string           `json:"title" gorm:"not null"`
	Busy            bool             `json:"busy" gorm:"DEFAULT:false"`
	IsLocal         bool             `json:"isLocal" gorm:"column:is_local;not null"`
	Category        string           `json:"category" gorm:"DEFAULT:'time'"`
	DueDateClass    string           `json:"dueDateClass" gorm:"column:due_date_class"`
	Guide           uint32           `json:"guide"  gorm:"DEFAULT:0"`
	Attendees       []Person         `json:"attendees" gorm:"many2many:persons_schedules;REFERENCES persons_schedules(schedule_id);not null"`
	Meditations     []Meditation     `json:"meditations" gorm:"many2many:schedules_meditations;REFERENCES schedules_meditations(schedule_id)"`
	SicknessNatures []SicknessNature `json:"sicknessNatures" gorm:"many2many:schedules_sickness_natures;REFERENCES schedules_sickness_natures(schedule_id)"`
	BgColor         string           `json:"bgColor"  gorm:"column:bg_color;DEFAULT:'green'"`
	Color           string           `json:"color"  gorm:"column:color;DEFAULT:'white'"`
}

// SchedulesBgColors represents the background colors for schedules
var SchedulesBgColors []string = []string{"red", "blue", "green", "magenta", "orange", "purple", "black"}

// ScheduleHealer join table for the manytomany relation between Healer and Schedule tables
type ScheduleHealer struct {
	HealerID   uint32 `json:"healerID"   gorm:"column:healer_id;not null"`
	ScheduleID uint32 `json:"scheduleID" gorm:"column:schedule_id;not null"`
}

// TableName sets the table name
func (ScheduleHealer) TableName() string {
	return "schedules_healers"
}

// PersonSchedule join table for the manytomany relation between Person and Schedule tables
type PersonSchedule struct {
	PersonID   uint32 `json:"personID"   gorm:"column:person_id;not null"`
	ScheduleID uint32 `json:"scheduleID" gorm:"column:schedule_id;not null"`
}

// TableName sets the table name
func (PersonSchedule) TableName() string {
	return "persons_schedules"
}

// ScheduleMeditation join table for the manytomany relation between Schedule and Meditation tables
type ScheduleMeditation struct {
	ScheduleID   uint32 `json:"scheduleID" gorm:"column:schedule_id;not null"`
	MeditationID uint32 `json:"meditationID"   gorm:"column:meditation_id;not null"`
}

// TableName sets the table name
func (ScheduleMeditation) TableName() string {
	return "schedules_meditations"
}

// ScheduleSicknessNature join table for the manytomany relation between Schedule and SicknessNature tables
type ScheduleSicknessNature struct {
	SicknessNatureID uint32 `json:"sicknessNatureID"   gorm:"column:sickness_nature_id;not null"`
	ScheduleID       uint32 `json:"scheduleID" gorm:"column:schedule_id;not null"`
}

// TableName sets the table name
func (ScheduleSicknessNature) TableName() string {
	return "schedules_sickness_natures"
}
