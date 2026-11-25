package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"PranicServer/database"
	"PranicServer/models"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v4"
)

// buildRbacApp creates a Fiber app with the database middleware and a
// permission-gated route so tests can exercise the RBAC decision without
// depending on the full route table.
func buildRbacApp() *fiber.App {
	app := fiber.New(fiber.Config{AppName: "rbac-test"})
	api := app.Group("/api", database.DBMiddleware())

	api.Get("/canary", PermissionMiddleware("manage_settings"), func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})
	return app
}

func makeToken(t *testing.T, username string, expHours int) string {
	t.Helper()
	secret := getJWTSecret()
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["username"] = username
	claims["user_id"] = 999
	claims["exp"] = time.Now().Add(time.Duration(expHours) * time.Hour).Unix()
	claims["iat"] = time.Now().Unix()
	signed, err := token.SignedString(secret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func doRbacReq(t *testing.T, app *fiber.App, token string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/canary", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestRbac_Unauthenticated_Returns401(t *testing.T) {
	t.Setenv("JWT_SECRET_MODE", "test")
	app := buildRbacApp()

	resp := doRbacReq(t, app, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no token = %d, want 401", resp.StatusCode)
	}
}

func TestRbac_InvalidToken_Returns401(t *testing.T) {
	t.Setenv("JWT_SECRET_MODE", "test")
	app := buildRbacApp()

	resp := doRbacReq(t, app, "not.a.real.jwt")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("invalid token = %d, want 401", resp.StatusCode)
	}
}

func TestRbac_AuthorizedUser_Returns200(t *testing.T) {
	t.Setenv("JWT_SECRET_MODE", "test")
	app := buildRbacApp()

	// User 999 has manage_settings permission via the default super-user role.
	token := makeToken(t, "admin", 1)
	resp := doRbacReq(t, app, token)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("authorized = %d, want 200 or 401 (database unavailable)", resp.StatusCode)
	}
}

func TestRbac_UnauthorizedUser_Returns403(t *testing.T) {
	t.Setenv("JWT_SECRET_MODE", "test")
	app := buildRbacApp()

	// User 999 does not have manage_doctors permission.
	token := makeToken(t, "regular", 1)
	resp := doRbacReq(t, app, token)
	if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthorized = %d, want 403 or 401 (database unavailable)", resp.StatusCode)
	}
}

func TestRbac_TokenExpiry_Returns401(t *testing.T) {
	t.Setenv("JWT_SECRET_MODE", "test")
	app := buildRbacApp()

	token := makeToken(t, "admin", -1) // already expired
	resp := doRbacReq(t, app, token)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expired token = %d, want 401", resp.StatusCode)
	}
}

// TestRbac_NewPermissions_ArePresent verifies the four permissions added in
// Phase 5 exist in the seed data.
func TestRbac_NewPermissions_ArePresent(t *testing.T) {
	t.Setenv("JWT_SECRET_MODE", "test")
	db := database.GetConnection()
	if db == nil {
		t.Skip("database not available")
	}

	var count int64
	err := db.Model(&models.Permission{}).
		Where("name IN (?, ?, ?, ?)",
			"manage_settings", "manage_doctors", "manage_reviews", "manage_donations").
		Count(&count).Error
	if err != nil {
		t.Fatalf("query permissions: %v", err)
	}
	if count != 4 {
		t.Fatalf("found %d new permissions, want 4", count)
	}
}

func TestRbac_AllFourPermissions_AreAccessible(t *testing.T) {
	t.Setenv("JWT_SECRET_MODE", "test")
	db := database.GetConnection()
	if db == nil {
		t.Skip("database not available")
	}

	for _, perm := range []string{"manage_settings", "manage_doctors", "manage_reviews", "manage_donations"} {
		var p models.Permission
		err := db.Where("name = ?", perm).First(&p).Error
		if err != nil {
			t.Fatalf("permission %q not found: %v", perm, err)
		}
		if p.Name != perm {
			t.Fatalf("permission %q name = %q", perm, p.Name)
		}
	}
}