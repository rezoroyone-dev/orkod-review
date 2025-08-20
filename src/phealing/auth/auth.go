package auth

import (
	"PranicServer/database"
	"PranicServer/models"
	"encoding/base64"
	"log"
	"strconv"
	"strings"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"golang.org/x/crypto/bcrypt"
)

var db *gorm.DB
var authMiddleware *jwt.GinJWTMiddleware

// Result   struct
type Result struct {
	Success bool
	Text    string
}

func init() {
	if db == nil {
		db = database.GetConnection()
	}

	authMiddleware = prepareJWTAuth()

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

	var superUser models.SuperUser
	/*
		// Generate "passwordHash" to store from user password
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
		if err != nil {
			// TODO: Properly handle error
			log.Println(err)
			return Result{Success: false}
		}

		log.Println("PasswordHash => ", passwordHash)
	*/
	//err := db.Where("user_name = ? AND password = ?", user, passwordHash).First(&superUser).Error
	err := db.Where("user_name = ?", userName).First(&superUser).Error
	if err != nil {
		return Result{Success: false}
	}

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
	err = bcrypt.CompareHashAndPassword([]byte(superUser.PassWord), []byte(passWord))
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

func prepareJWTAuth() *jwt.GinJWTMiddleware {

	var identityKey = "id"
	// the jwt middleware
	authMiddleware, err := jwt.New(&jwt.GinJWTMiddleware{
		Realm:       "test zone",
		Key:         []byte("secret key"),
		Timeout:     time.Hour, // time.Hour
		MaxRefresh:  time.Hour, // time.Hour
		IdentityKey: identityKey,
		PayloadFunc: func(data interface{}) jwt.MapClaims {
			if v, ok := data.(*models.SuperUser); ok {
				return jwt.MapClaims{
					identityKey: v.UserName,
				}
			}
			return jwt.MapClaims{}
		},
		IdentityHandler: func(c *gin.Context) interface{} {
			claims := jwt.ExtractClaims(c)
			return &models.SuperUser{
				UserName: claims[identityKey].(string),
			}
		},
		Authenticator: func(c *gin.Context) (interface{}, error) {
			var loginVals models.SuperUser
			if err := c.ShouldBind(&loginVals); err != nil {
				return "", jwt.ErrMissingLoginValues
			}
			userID := loginVals.UserName
			password := loginVals.PassWord

			if (userID == "admin" && password == "admin") || (userID == "test" && password == "test") {
				return &models.SuperUser{
					UserName:  userID,
					LastName:  "Bo-Yi",
					FirstName: "Wu",
				}, nil
			}

			return nil, jwt.ErrFailedAuthentication
		},
		Authorizator: func(data interface{}, c *gin.Context) bool {
			if v, ok := data.(*models.SuperUser); ok && v.UserName == "admin" {
				return true
			}

			return false
		},
		Unauthorized: func(c *gin.Context, code int, message string) {
			c.JSON(code, gin.H{
				"code":    code,
				"message": message,
			})
		},
		// TokenLookup is a string in the form of "<source>:<name>" that is used
		// to extract token from the request.
		// Optional. Default value "header:Authorization".
		// Possible values:
		// - "header:<name>"
		// - "query:<name>"
		// - "cookie:<name>"
		// - "param:<name>"
		TokenLookup: "header: Authorization, query: token, cookie: jwt",
		// TokenLookup: "query:token",
		// TokenLookup: "cookie:token",

		// TokenHeadName is a string in the header. Default value is "Bearer"
		TokenHeadName: "Bearer",

		// TimeFunc provides the current time. You can override it to use another time value. This is useful for testing or if your server uses a different time zone than your tokens.
		TimeFunc: time.Now,
	})
	if err != nil {
		log.Fatal("JWT Error:" + err.Error())
	}

	// When you use jwt.New(), the function is already automatically called for checking,
	// which means you don't need to call it again.
	errInit := authMiddleware.MiddlewareInit()

	if errInit != nil {
		log.Fatal("authMiddleware.MiddlewareInit() Error:" + errInit.Error())
	}

	return authMiddleware
}
