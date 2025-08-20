package models

import (
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SuperUser is the database table
type SuperUser struct {
	//gorm.Model
	ID        uint32 `json:"id"       gorm:"primary_key;AUTO_INCREMENT"`
	UserName  string `json:"userName" gorm:"column:user_name;unique"`
	PassWord  string `json:"passWord" gorm:"pass_word"`
	FirstName string `json:"firstName" gorm:"column:first_name;unique_index:uq_firstName_lastName;not null"`
	LastName  string `json:"lastName"  gorm:"column:last_name;unique_index:uq_firstName_lastName;not null"`
}

var ActiveUser SuperUser = SuperUser{
	UserName: "asheq",
	PassWord: "/Jamal@Nabby/",
	// pass, err := auth.GenerateHashFromPassword(superUser.PassWord)
	// if err != nil {
	// 	log.Fatalln("Error generating default user password, after initial database setup", err)
	// 	logger.CatchError(err)
	// }
	// superUser.PassWord = pass
}

// Authenticate ... checks if user name and password are correct and returns the superUser or error
func Authenticate(c *gin.Context) {

	reqToken := c.Request.Header.Get("Authorization")

	isOK, superUser, err := IsValidAuthentication(reqToken)
	if err != nil || !isOK {
		// c.AbortWithStatusJSON(http.StatusUnauthorized, err)
		c.AbortWithStatusJSON(http.StatusOK, err.Error())
		return
	}

	// setting a blank password as client already knows the password
	superUser.PassWord = ""

	c.JSON(200, superUser)

}

// IsValidAuthentication checks if the provided user credentials are valid or not, can be used to check incoming sessipon authorization tokens as well
func IsValidAuthentication(authToken string) (bool, SuperUser, error) {
	splitToken := strings.Split(authToken, " ")
	if len(splitToken) != 2 {
		return false, ActiveUser, errors.New("invalid authentication request header")
	}
	authToken = strings.TrimSpace(splitToken[1])
	// log.Println(reqToken)

	payload, _ := base64.StdEncoding.DecodeString(authToken)
	pair := strings.SplitN(string(payload), ":", 2)

	userName := pair[0]
	password := pair[1]

	if userName == ActiveUser.UserName && password == ActiveUser.PassWord {
		return true, ActiveUser, nil
	} else {
		msg := "user name or password is incorrect"
		log.Println(msg)
		return false, ActiveUser, errors.New(msg)
	}
	// Comparing the password with the hash
	// if err := bcrypt.CompareHashAndPassword([]byte(superUser.PassWord), []byte(password)); err != nil {
	// 	log.Println(err)
	// 	return false, superUser, errors.New("user name or password is incorrect")
	// }
	// return true, superUser, nil
}
