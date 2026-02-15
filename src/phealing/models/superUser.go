package models

// SuperUser is the database table
type SuperUser struct {
	//gorm.Model
	ID        uint32   `json:"id"       gorm:"primary_key;AUTO_INCREMENT"`
	UserName  string   `json:"userName" gorm:"column:user_name;unique"`
	PassWord  string   `json:"passWord" gorm:"pass_word"`
	Roles     []Role   `json:"roles"     gorm:"many2many:user_roles"`
	PersonID  uint32   `json:"personID"  gorm:"column:person_id"`
	Person    Person   `json:"person"`

	// Virtual fields for API requests - not stored in super_users table
	FirstName string   `json:"firstName" gorm:"-"`
	LastName  string   `json:"lastName"  gorm:"-"`
	Role      Role     `json:"role"      gorm:"-"`
	RoleIDs   []uint32 `json:"roleIDs"   gorm:"-"`
}

// TableName sets the table name
func (SuperUser) TableName() string {
	return "super_users"
}
