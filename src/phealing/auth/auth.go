package auth

import (
	"PranicServer/database"
	"PranicServer/models"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var db *gorm.DB

// Permission cache to avoid DB lookups on every request
var (
	permissionCache = struct {
		data    map[string][]string // token -> permissions
		expires map[string]time.Time // token -> expiry time
		mu      sync.RWMutex
	}{
		data:    make(map[string][]string),
		expires: make(map[string]time.Time),
	}
	cacheTTL = time.Hour // Cache permissions for 1 hour
)

// cleanupPermissionCache removes expired entries from the cache
func cleanupPermissionCache() {
	permissionCache.mu.Lock()
	defer permissionCache.mu.Unlock()

	now := time.Now()
	for token, expiry := range permissionCache.expires {
		if now.After(expiry) {
			delete(permissionCache.data, token)
			delete(permissionCache.expires, token)
		}
	}
}

func init() {
	// Initialize database connection
	if db == nil {
		db = database.GetConnection()
	}

	// Start periodic cache cleanup every 10 minutes
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			cleanupPermissionCache()
		}
	}()
}

// Result   struct
type Result struct {
	Success bool
	Text    string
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

// BearerAuth is a middleware that validates a JWT Bearer token.
// It replaces the old per-request Basic Auth to avoid bcrypt DB lookups on every call.
func BearerAuth() fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized: expected Bearer token"})
		}

		user, err := ValidateJWTToken(parts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized: invalid or expired token"})
		}

		// Store validated user in context for downstream handlers
		c.Locals("user", user)
		return c.Next()
	}
}

// BasicAuth and BasicAuthEmptyRealm are kept for the legacy SMS desktop-app route only.
func basicAuthForRealm(callback func(fiber.Ctx, string, string, string) Result, realm string) fiber.Handler {
	var realmHeader string
	if realm != "" {
		realmHeader = "Basic realm=" + strconv.Quote(realm)
	}

	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			if realmHeader != "" {
				c.Set("WWW-Authenticate", realmHeader)
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Basic" {
			if realmHeader != "" {
				c.Set("WWW-Authenticate", realmHeader)
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		payload, _ := base64.StdEncoding.DecodeString(parts[1])
		pair := strings.SplitN(string(payload), ":", 2)

		if len(pair) != 2 {
			if realmHeader != "" {
				c.Set("WWW-Authenticate", realmHeader)
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}
		res := callback(c, realm, pair[0], pair[1])
		if !res.Success {
			if realmHeader != "" {
				c.Set("WWW-Authenticate", realmHeader)
			}
			if res.Text != "" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": res.Text})
			} else {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
			}
		}
		return c.Next()
	}
}

// BasicAuth wraps basicAuthForRealm with an empty realm
func BasicAuth(callback func(fiber.Ctx, string, string, string) Result) fiber.Handler {
	return basicAuthForRealm(callback, "")
}

// BasicAuthEmptyRealm is kept for the legacy SMS desktop-app route only
func BasicAuthEmptyRealm(context fiber.Ctx, realm, userName, passWord string) Result {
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

// getCachedPermissions retrieves cached permissions for a token
func getCachedPermissions(token string) ([]string, bool) {
	permissionCache.mu.RLock()
	defer permissionCache.mu.RUnlock()

	perms, ok := permissionCache.data[token]
	return perms, ok
}

// setCachedPermissions stores permissions in cache
func setCachedPermissions(token string, permissions []string) {
	permissionCache.mu.Lock()
	defer permissionCache.mu.Unlock()

	permissionCache.data[token] = permissions
}

// InvalidateUserPermissionCache removes cached permissions for a specific token
func InvalidateUserPermissionCache(token string) {
	permissionCache.mu.Lock()
	defer permissionCache.mu.Unlock()

	delete(permissionCache.data, token)
	delete(permissionCache.expires, token)
}

// InvalidateAllPermissionCache clears the entire permission cache
// Call this when roles or permissions are modified globally
func InvalidateAllPermissionCache() {
	permissionCache.mu.Lock()
	defer permissionCache.mu.Unlock()

	permissionCache.data = make(map[string][]string)
	permissionCache.expires = make(map[string]time.Time)
}

// extractPermissions extracts permission names from user roles
func extractPermissions(superUser *models.SuperUser) []string {
	var permissions []string
	for _, role := range superUser.Roles {
		if role.Name == "admin" {
			// Admin has all permissions
			return []string{"admin"}
		}
		for _, p := range role.Permissions {
			permissions = append(permissions, p.Name)
		}
	}
	return permissions
}

// checkPermissionCached checks if user has a specific permission using cache
func checkPermissionCached(token string, userID uint32, permission string) (bool, error) {
	// Try to get from cache
	perms, ok := getCachedPermissions(token)

	if !ok {
		// Cache miss - load from DB
		var superUser models.SuperUser
		if err := db.Preload("Roles.Permissions").Where("id = ?", userID).First(&superUser).Error; err != nil {
			return false, err
		}

		// Extract and cache permissions
		perms = extractPermissions(&superUser)
		setCachedPermissions(token, perms)
	}

	// Check if user has the permission
	for _, p := range perms {
		if p == "admin" || p == permission {
			return true, nil
		}
	}

	return false, nil
}

// PermissionMiddleware validates a Bearer JWT token and optionally checks for a specific permission.
// Uses JWT validation with permission caching to minimize DB lookups.
func PermissionMiddleware(permission string) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		authParts := strings.SplitN(authHeader, " ", 2)
		if len(authParts) != 2 || authParts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized: expected Bearer token"})
		}

		token := authParts[1]
		superUser, err := ValidateJWTToken(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized: invalid or expired token"})
		}

		// Store user in context
		c.Locals("user", superUser)

		// Check permission if required (uses cache)
		if permission != "" {
			hasPermission, err := checkPermissionCached(token, superUser.ID, permission)
			if err != nil {
				log.Println("Error checking permissions:", err)
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
			}

			if !hasPermission {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Forbidden: missing permission " + permission})
			}
		}

		return c.Next()
	}
}

// getJWTSecret returns the JWT signing secret from environment variable
func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("FATAL: JWT_SECRET environment variable is not set. Server cannot start without a secure JWT secret.")
	}
	return []byte(secret)
}

// CreateJWTToken creates a JWT token for a user
func CreateJWTToken(user *models.SuperUser) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["username"] = user.UserName
	claims["exp"] = time.Now().Add(time.Hour * 24).Unix()

	return token.SignedString(getJWTSecret())
}

// ValidateJWTToken validates a JWT token
func ValidateJWTToken(tokenString string) (*models.SuperUser, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return getJWTSecret(), nil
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

// Authenticate ... checks if user name and password are correct and returns a JWT token
func Authenticate(c fiber.Ctx) error {
	db := database.GetConnection()
	if db == nil {
		log.Println("ERROR: Can not access database, please try again later")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "ERROR: Can not access database, please try again later",
		})
	}

	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Authorization header missing"})
	}

	authParts := strings.SplitN(authHeader, " ", 2)
	if len(authParts) != 2 || authParts[0] != "Basic" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid authorization header format. Expected Basic Auth."})
	}

	payload, err := base64.StdEncoding.DecodeString(authParts[1])
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid base64 encoding in authorization header"})
	}

	pair := strings.SplitN(string(payload), ":", 2)
	if len(pair) != 2 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid username or password format"})
	}

	userName := pair[0]
	passWord := pair[1]

	// First fetch user without preloads to validate password
	var superUser models.SuperUser
	err = db.Where("user_name = ?", userName).First(&superUser).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid username or password"})
		}
		log.Println("Error querying super user:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error during authentication"})
	}

	err = bcrypt.CompareHashAndPassword([]byte(superUser.PassWord), []byte(passWord))
	if err != nil {
		log.Println("Password does not match user password:", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid username or password"})
	}

	// Reload with roles and person so the frontend can do role-based UI filtering and display user name
	if err := db.Preload("Roles").Preload("Person").Where("id = ?", superUser.ID).First(&superUser).Error; err != nil {
		log.Println("Error preloading roles/person for user:", err)
		// Non-fatal — continue without roles rather than failing login
	}

	// Generate Refresh Token
	refreshToken, err := GenerateRefreshToken()
	if err != nil {
		log.Println("Error creating refresh token:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create refresh token"})
	}

	// Save refresh token to database
	// We need to update the record in the database.
	// Note: We must use the ID to update the correct record.
	if err := db.Model(&models.SuperUser{}).Where("id = ?", superUser.ID).Update("refresh_token", refreshToken).Error; err != nil {
		log.Println("Error saving refresh token:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save refresh token"})
	}

	// Strip password hash before sending to client
	superUser.PassWord = ""
	superUser.RefreshToken = refreshToken

	token, err := CreateJWTToken(&superUser)
	if err != nil {
		log.Println("Error creating JWT token:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create authentication token"})
	}

	return c.JSON(fiber.Map{"token": token, "user": superUser})
}

// GenerateRefreshToken creates a random string for refresh token
func GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// RefreshToken handles token refresh requests
func RefreshToken(c fiber.Ctx) error {
	type RefreshRequest struct {
		RefreshToken string `json:"refreshToken"`
	}

	var req RefreshRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Refresh token is required"})
	}

	var superUser models.SuperUser
	// Find user by refresh token
	if err := db.Where("refresh_token = ?", req.RefreshToken).First(&superUser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid refresh token"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
	}

	// Generate new JWT token
	token, err := CreateJWTToken(&superUser)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create token"})
	}

	// Optionally rotate refresh token here for extra security
	// newRefreshToken, _ := GenerateRefreshToken()
	// db.Model(&superUser).Update("refresh_token", newRefreshToken)

	return c.JSON(fiber.Map{"token": token})
}
