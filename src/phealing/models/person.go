package models

// Person is the database table
type Person struct {
	//gorm.Model
	ID        uint32 `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	FirstName string `json:"firstName" gorm:"column:first_name;unique_index:uq_firstName_lastName;not null"`
	LastName  string `json:"lastName" gorm:"column:last_name;unique_index:uq_firstName_lastName;not null"`
	IsStaff   bool   `json:"isStaff" gorm:"column:is_staff;not null"`
	IsActive  bool   `json:"isActive" gorm:"column:is_active;not null"`

	Phone        string     `json:"phone" gorm:"column:phone;not null"`
	Email        string     `json:"email"`
	BloodGroup   string     `json:"bloodGroup" gorm:"column:blood_group"`
	City         string     `json:"city"`
	CivileStatus string     `json:"civilState" gorm:"column:civil_state"`
	BirthDate    string     `json:"birthDate" gorm:"column:birth_date;DEFAULT:''"`
	Address      string     `json:"address"`
	FolderNumber string     `json:"folderNumber" gorm:"column:folder_number"`
	Schedules    []Schedule `json:"schedules" gorm:"many2many:persons_schedules"`
	// PersonsSchedules []PersonSchedule `gorm:"foreignkey:PersonID;association_foreignkey:ID"`
	Treatments []Treatment `gorm:"foreignkey:PersonID;association_foreignkey:ID"`
	//BirthDate    time.Time   	`json:"birthDate,string" gorm:"DEFAULT:''"`
	Weight string `json:"weight"`
	Height string `json:"height"`
}

// TableName sets the table name
func (Person) TableName() string {
	return "persons"
}
