package models

// SuperUser is the database table
type SuperUser struct {
	ID           uint32 `json:"id"            gorm:"primaryKey;autoIncrement"`
	UserName     string `json:"userName"      gorm:"column:user_name;uniqueIndex"`
	PassWord     string `json:"passWord"      gorm:"column:pass_word"`
	RefreshToken string `json:"refreshToken"  gorm:"column:refresh_token"`
	Roles        []Role `json:"roles"         gorm:"many2many:user_roles"`
	PersonID     uint32 `json:"personID"      gorm:"column:person_id;index"`
	Person       Person `json:"person"`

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
