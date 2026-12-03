package zenagenda_test

import (
	"Agenda/auth"
	"Agenda/config"
	"Agenda/models"
	"Agenda/utils"
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// ---- Configuration validation ----

func TestConfigParamsHasRequiredFields(t *testing.T) {
	params := config.GetConfigParams()
	if params == nil {
		t.Fatal("configParams must be initialized")
	}

	if params.HTTPPort == "" {
		t.Error("HttpPort must be set")
	}
	if params.AdminUser == "" {
		t.Error("AdminUser must be set")
	}
	if params.AdminPassword == "" {
		t.Error("AdminPassword must be set")
	}
	if params.AppRoot == "" {
		t.Error("AppRoot must be set")
	}
}

func TestGetDataRootPathSeparator(t *testing.T) {
	sep := utils.GetPathSeparator()
	if sep == "" {
		t.Error("path separator must not be empty")
	}

	params := config.GetConfigParams()
	root := config.GetDataRoot()
	if !strings.Contains(root, params.AppRoot) {
		t.Errorf("data root %q must contain AppRoot %q", root, params.AppRoot)
	}
	if !strings.Contains(root, sep) {
		t.Errorf("data root %q must contain path separator %q", root, sep)
	}
}

// ---- Authentication proxy behavior ----

func TestAuthenticateValidCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/authenticate", models.Authenticate)

	testPassword := getTestAdminPassword()
	credentials := base64.StdEncoding.EncodeToString([]byte("admin:" + testPassword))
	req := httptest.NewRequest(http.MethodPost, "/authenticate", nil)
	req.Header.Set("Authorization", "Basic "+credentials)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("valid credentials should return 200, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "incorrect") {
		t.Errorf("valid credentials should not return 'incorrect' error, got %q", w.Body.String())
	}
}

// getTestAdminPassword returns the test admin password from environment or a
// test-specific fallback. Never returns the historically exposed production
// credential phealing_test_admin_pass_2026.
func getTestAdminPassword() string {
	if pw := os.Getenv("ZENAGENDA_TEST_PASSWORD"); pw != "" {
		return pw
	}
	return "test_zenagenda_admin_2026"
}

func TestAuthenticateMissingAuthHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/authenticate", models.Authenticate)

	req := httptest.NewRequest(http.MethodPost, "/authenticate", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("missing auth header returns 200 with error body, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "invalid authentication request header") {
		t.Errorf("expected 'invalid authentication request header' in body, got %q", w.Body.String())
	}
}

func TestAuthenticateInvalidCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/authenticate", models.Authenticate)

	credentials := base64.StdEncoding.EncodeToString([]byte("wrong:wrong"))
	req := httptest.NewRequest(http.MethodPost, "/authenticate", nil)
	req.Header.Set("Authorization", "Basic "+credentials)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("invalid credentials returns 200 with error body, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "incorrect") {
		t.Errorf("expected 'incorrect' in body, got %q", w.Body.String())
	}
}

// ---- Request validation ----

func TestGenerateAgendaMissingBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/generateAgenda", models.GenerateAgenda)

	req := httptest.NewRequest(http.MethodPost, "/generateAgenda", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("missing JSON body should return 400, got %d", w.Code)
	}
}

func TestGenerateAgendaInvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/generateAgenda", models.GenerateAgenda)

	req := httptest.NewRequest(http.MethodPost, "/generateAgenda", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("invalid JSON should return 400, got %d", w.Code)
	}
}

// ---- Error handling ----

func TestIsValidAuthenticationMalformedHeader(t *testing.T) {
	isOK, _, err := models.IsValidAuthentication("no-space-here")
	if isOK {
		t.Error("malformed header should not be OK")
	}
	if err == nil {
		t.Error("malformed header should return error")
	}
	if !strings.Contains(err.Error(), "invalid authentication request header") {
		t.Errorf("expected 'invalid authentication request header', got %q", err.Error())
	}
}

func TestIsValidAuthenticationBadBase64(t *testing.T) {
	isOK, _, err := models.IsValidAuthentication("Basic !!!notbase64!!!")
	if isOK {
		t.Error("bad base64 should not be OK")
	}
	if err == nil {
		t.Error("bad base64 should return error")
	}
}

func TestBasicAuthMissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))
	router.GET("/protected", func(c *gin.Context) {
		c.String(http.StatusOK, "protected")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("missing auth header should return 401, got %d", w.Code)
	}
}

func TestBasicAuthInvalidCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(auth.BasicAuth(auth.BasicAuthEmptyRealm))
	router.GET("/protected", func(c *gin.Context) {
		c.String(http.StatusOK, "protected")
	})

	credentials := base64.StdEncoding.EncodeToString([]byte("wrong:wrong"))
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Basic "+credentials)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("invalid credentials should return 401, got %d", w.Code)
	}
}

// ---- Credential handling ----

func TestGenerateHashFromPassword(t *testing.T) {
	hash, err := auth.GenerateHashFromPassword("test_password_123")
	if err != nil {
		t.Fatalf("GenerateHashFromPassword failed: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty")
	}
	if hash == "test_password_123" {
		t.Error("hash should not be plaintext")
	}
	if !strings.HasPrefix(hash, "$2a$") {
		t.Errorf("hash should use bcrypt $2a$ prefix, got %q", hash)
	}
}

func TestGenerateHashFromPasswordEmpty(t *testing.T) {
	// bcrypt accepts empty password and returns a valid hash
	hash, err := auth.GenerateHashFromPassword("")
	if err != nil {
		t.Fatalf("GenerateHashFromPassword('') failed: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty even for empty password")
	}
	if !strings.HasPrefix(hash, "$2a$") {
		t.Errorf("hash should use bcrypt $2a$ prefix, got %q", hash)
	}
}

// ---- PDF generation ----

func TestGenerateAgendaMissingCycleDaysAsset(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/generateAgenda", models.GenerateAgenda)

	// Save and override the asset path to a non-existent file
	originalPath := config.GetDataRoot() + utils.GetPathSeparator() + "assets/cycleDays.json"
	models.SetDaysCycleFileName("/nonexistent/path/cycleDays.json")
	defer models.SetDaysCycleFileName(originalPath)

	body := `{"birthDate":"01-01-1990","year":2026,"language":"en"}`
	req := httptest.NewRequest(http.MethodPost, "/generateAgenda", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Must return a controlled error, not a panic or crash
	if w.Code == http.StatusOK {
		t.Error("missing cycleDays.json should not return 200 OK")
	}
	if w.Code != http.StatusInternalServerError {
		t.Errorf("missing cycleDays.json should return 500, got %d", w.Code)
	}
}

func TestGenerateAgendaValidCycleDaysAsset(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/generateAgenda", models.GenerateAgenda)

	// Save and override the asset path to the test fixture
	originalPath := config.GetDataRoot() + utils.GetPathSeparator() + "assets/cycleDays.json"
	models.SetDaysCycleFileName("/app/zenagenda_test/testdata/cycleDays.json")
	defer models.SetDaysCycleFileName(originalPath)

	body := `{"birthDate":"01-01-1990","year":2026,"language":"en"}`
	req := httptest.NewRequest(http.MethodPost, "/generateAgenda", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Must return 200 with a valid PDF
	if w.Code != http.StatusOK {
		t.Fatalf("valid cycleDays.json should return 200, got %d", w.Code)
	}

	bodyBytes := w.Body.Bytes()
	if len(bodyBytes) == 0 {
		t.Error("PDF response body must not be empty")
	}

	// Verify PDF signature
	pdfSignature := []byte("%PDF")
	if !bytes.HasPrefix(bodyBytes, pdfSignature) {
		t.Errorf("response body must start with PDF signature '%s', got first 10 bytes: %q", pdfSignature, bodyBytes[:min(10, len(bodyBytes))])
	}

	// Verify reasonable PDF size (at least a few hundred bytes for a minimal PDF)
	if len(bodyBytes) < 500 {
		t.Errorf("PDF body seems too small (%d bytes), expected a valid multi-page PDF", len(bodyBytes))
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
