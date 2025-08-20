package sujok

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Phone     string `json:"phone"`
	Ime       string `json:"ime"`

	// PaymentDone    bool   `json:"paymentDone"`
	// PaymentDate    string `json:"paymentDate"`
	StartDate      string `json:"startDate"`
	ExpirationDate string `json:"expirationDate"`
}

func EncryptUser(user User) User {
	user.Ime = AESEncrypt(user.Ime)
	user.StartDate = AESEncrypt(user.StartDate)
	user.ExpirationDate = AESEncrypt(user.ExpirationDate)
	return user
}

func DecryptUser(user User) User {
	user.Ime = AESDecrypt(user.Ime)
	user.StartDate = AESDecrypt(user.StartDate)
	user.ExpirationDate = AESDecrypt(user.ExpirationDate)
	return user
}
