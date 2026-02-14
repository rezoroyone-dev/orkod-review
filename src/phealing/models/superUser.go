package models

// SuperUser is the database table
type SuperUser struct {
	//gorm.Model
	ID        uint32 `json:"id"       gorm:"primary_key;AUTO_INCREMENT"`
	UserName  string `json:"userName" gorm:"column:user_name;unique"`
	PassWord  string `json:"passWord" gorm:"pass_word"`
	FirstName string `json:"firstName" gorm:"column:first_name;unique_index:uq_firstName_lastName;not null"`
	LastName  string `json:"lastName"  gorm:"column:last_name;unique_index:uq_firstName_lastName;not null"`
}

// TableName sets the table name
func (SuperUser) TableName() string {
	return "super_users"
}
