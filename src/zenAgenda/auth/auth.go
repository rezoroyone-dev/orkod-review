package auth

import (
	"Agenda/models"
	"encoding/base64"
	"log"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Result   struct
type Result struct {
	Success bool
	Text    string
}

// basicAuthForRealm Calls the callback function with (realm, user, password) if it returns true, then the user is authenticated, otherwise request is rejected with 401 header
// Example usage:
// 	r := gin.Default()
//	r.Use(auth.BasicAuth(func(context *gin.Context, realm, user, pass string) bool {
//		ok := user == "something" && pass == "something else"
//		return AuthResult{Success: ok, Text: "not authorized"}
//	}))
//
// You are also passed the context so you can do c.Set() stuff, for example:
//	r := gin.Default()
//	r.Use(auth.BasicAuth(func(context *gin.Context, realm, user, pass string) AuthResult {
//		user := db.FindUser(user, pass)
//		if user != nil {
//			c.Set("user", user)
//			return auth.AuthResult{Success:true}
//		}
//		return auth.AuthResult{Success:false}
//	}))
//
func basicAuthForRealm(callback func(*gin.Context, string, string, string) Result, realm string) gin.HandlerFunc {
	if realm == "" {
		realm = "Authorization Required"
	}
	realm = "Basic realm=" + strconv.Quote(realm)

	return func(c *gin.Context) {
		// Search user in the slice of allowed credentials

		auth := strings.SplitN(c.GetHeader("Authorization"), " ", 2)

		if len(auth) != 2 || auth[0] != "Basic" {
			c.Header("WWW-Authenticate", realm)
			c.AbortWithStatus(401)
			return
		}

		payload, _ := base64.StdEncoding.DecodeString(auth[1])
		pair := strings.SplitN(string(payload), ":", 2)

		if len(pair) != 2 {
			c.Header("WWW-Authenticate", realm)
			c.AbortWithStatus(401)
			return
		}
		res := callback(c, realm, pair[0], pair[1])
		if !res.Success {
			c.Header("WWW-Authenticate", realm)
			if res.Text != "" {
				c.String(401, res.Text)
			} else {
				c.Status(401)
				c.Writer.WriteHeaderNow()
			}

			c.Abort()
			return
		}
	}
}

//BasicAuth Makes BasicAuth function for empty realm
func BasicAuth(callback func(*gin.Context, string, string, string) Result) gin.HandlerFunc {
	return basicAuthForRealm(callback, "")
}

//BasicAuthEmptyRealm Makes BasicAuth function for empty realm
func BasicAuthEmptyRealm(context *gin.Context, realm, userName, passWord string) Result {

	if userName != models.ActiveUser.UserName {
		// TODO: Properly handle error
		log.Println("incorrect user name or password")
		return Result{Success: false}
	}

	// var superUser models.SuperUser

	// Generate "passwordHash" to store from user password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(models.ActiveUser.PassWord), bcrypt.DefaultCost)
	if err != nil {
		// TODO: Properly handle error
		log.Println(err)
		return Result{Success: false}
	}

	// log.Println("PasswordHash => ", passwordHash)

	//err := db.Where("user_name = ? AND password = ?", user, passwordHash).First(&superUser).Error
	// err := db.Where("user_name = ?", userName).First(&superUser).Error
	// if err != nil {
	// return Result{Success: false}
	// }

	/*

		  userPassword1 := "some user-provided password"

		    // Generate "hash" to store from user password
		    hash, err := bcrypt.GenerateFromPassword([]byte(userPassword1), bcrypt.DefaultCost)
		    if err != nil {
		        // TODO: Properly handle error
		        log.Fatal(err)
		    }
		    fmt.Println("Hash to store:", string(hash))
		    // Store this "hash" somewhere, e.g. in your database

		    // After a while, the user wants to log in and you need to check the password he entered
		    userPassword2 := "some user-provided password"
			hashFromDatabase := hash

	*/

	// Comparing the password with the hash
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(passWord))
	if err != nil {
		log.Println(err)
		return Result{Success: false}
	}
	return Result{Success: true}
}

// GenerateHashFromPassword generates a "hash" to store in database from user password
func GenerateHashFromPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
