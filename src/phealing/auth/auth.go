package auth

import (
	"PranicServer/database"
	"PranicServer/models"
	"encoding/base64"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/jwt/v3"
	"github.com/golang-jwt/jwt/v4"
	"github.com/jinzhu/gorm"
	"golang.org/x/crypto/bcrypt"
)

var db *gorm.DB

// Result   struct
type Result struct {
	Success bool
	Text    string
}

func init() {
	if db == nil {
		db = database.GetConnection()
	}
}

// IsValidAuthentication checks if the token is valid
func IsValidAuthentication(token string) (bool, *models.SuperUser, error) {
	if token == "" {
		return false, nil, errors.New("token is empty")
	}
	user, err := ValidateJWTToken(token)
	if err != nil {
		return false, nil, err
	}
	return true, user, nil
}

// basicAuthForRealm Calls the callback function with (realm, user, password) if it returns true, then the user is authenticated, otherwise request is rejected with 401 header
func basicAuthForRealm(callback func(*fiber.Ctx, string, string, string) Result, realm string) fiber.Handler {
	if realm == "" {
		realm = "Authorization Required"
	}
	realmHeader := "Basic realm=" + strconv.Quote(realm)

	return func(c *fiber.Ctx) error {
		// Search user in the slice of allowed credentials
		auth := strings.SplitN(c.Get("Authorization"), " ", 2)

		if len(auth) != 2 || auth[0] != "Basic" {
			c.Set("WWW-Authenticate", realmHeader)
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		payload, _ := base64.StdEncoding.DecodeString(auth[1])
		pair := strings.SplitN(string(payload), ":", 2)

		if len(pair) != 2 {
			c.Set("WWW-Authenticate", realmHeader)
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		res := callback(c, realm, pair[0], pair[1])
		if !res.Success {
			c.Set("WWW-Authenticate", realmHeader)
			if res.Text != "" {
				return c.Status(fiber.StatusUnauthorized).SendString(res.Text)
			} else {
				return c.SendStatus(fiber.StatusUnauthorized)
			}
		}
		return c.Next()
	}
}

//BasicAuth Makes BasicAuth function for empty realm
func BasicAuth(callback func(*fiber.Ctx, string, string, string) Result) fiber.Handler {
	return basicAuthForRealm(callback, "")
}

//BasicAuthEmptyRealm Makes BasicAuth function for empty realm
func BasicAuthEmptyRealm(context *fiber.Ctx, realm, userName, passWord string) Result {

	var superUser models.SuperUser
	err := db.Where("user_name = ?", userName).First(&superUser).Error
	if err != nil {
		return Result{Success: false}
	}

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

// JWTMiddleware creates a Fiber JWT middleware
func JWTMiddleware() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: []byte("secret key"),
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"code":    fiber.StatusUnauthorized,
				"message": "Unauthorized",
			})
		},
	})
}

// CreateJWTToken creates a JWT token for a user
func CreateJWTToken(user *models.SuperUser) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["username"] = user.UserName
	claims["exp"] = time.Now().Add(time.Hour * 24).Unix()

	return token.SignedString([]byte("secret key"))
}

// ValidateJWTToken validates a JWT token
func ValidateJWTToken(tokenString string) (*models.SuperUser, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("secret key"), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		username := claims["username"].(string)
		var superUser models.SuperUser
		db.Where("user_name = ?", username).First(&superUser)
		return &superUser, nil
	}

	return nil, err
}

// Authenticate ... checks if user name and password are correct and returns the superUser or error
func Authenticate(c *fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not access database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	reqToken := c.Get("Authorization")

	isOK, superUser, err := IsValidAuthentication(reqToken)
	if err != nil || !isOK {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"error": err.Error()})
	}

	// Check the license (assuming license.IsLicenseOK is accessible and relevant here)
	// This part might need adjustment based on how licensing is handled.
	// For now, I'll keep it as it was in the original models/superUser.go Authenticate.
	// if !license.IsLicenseOK {
	// 	log.Println("License is expired, Please contact us to renew the license")
	// 	err := errors.New("License Expired")
	// 	return c.Status(580).JSON(fiber.Map{"error": err.Error()})
	// }

	// setting a blank password as client already knows the password
	superUser.PassWord = ""

	return c.JSON(superUser)
}
