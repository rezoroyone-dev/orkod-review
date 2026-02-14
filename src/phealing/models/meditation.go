package models

// Meditation is the database table
type Meditation struct {
	//gorm.Model
	ID        int        `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	Name      string     `json:"name" gorm:"column:name;unique_index:uq_meditation_name;not null"`
	Path      string     `json:"path" gorm:"column:path;unique_index:uq_meditation_path"`
	MedType   int        `json:"medType" gorm:"column:med_type;default:0"` // can be 0 => LINK or 1 => FILE
	Comment   string     `json:"comment"`
	Schedules []Schedule `json:"schedules" gorm:"many2many:schedules_meditations"`
}

// TableName sets the table name
func (Meditation) TableName() string {
	return "meditations"
}
