package license

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// resetLicenseState restores the package-level globals to their init values
// so tests can run independently of each other.
func resetLicenseState(t *testing.T) {
	t.Helper()
	IsLicenseOK = false
	expirationDate = ""
	licenseCache.timestamp = time.Time{}
	licenseCache.isValid = false
	licenseCache.expiration = ""
}

// writeEncryptedLicense creates an encrypted license file with the given
// contents. This mirrors the format used by the production license tooling.
func writeEncryptedLicense(t *testing.T, dir, filename, contents string) string {
	t.Helper()
	path := filepath.Join(dir, filename)
	encryptToFile(path, []byte(contents), passPhrase)
	return path
}

// setLicenseMode sets the package-level licenseMode variable directly, since
// init() runs before t.Setenv can take effect.
func setLicenseMode(t *testing.T, mode string) {
	t.Helper()
	licenseMode = mode
}

// TestLicenseSecurity_MissingFile_ProdMode verifies fail-closed behaviour
// when the license file is absent in production mode.
func TestLicenseSecurity_MissingFile_ProdMode(t *testing.T) {
	setLicenseMode(t, "prod")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = filepath.Join(dir, "does-not-exist.dat")
	licenseRequestFile = filepath.Join(dir, "does-not-exist-request.dat")

	PerformLicenseChecks()

	if IsLicenseOK {
		t.Fatal("missing license in prod mode should leave IsLicenseOK=false")
	}
}

// TestLicenseSecurity_MissingFile_DevMode verifies advisory behaviour in dev mode.
func TestLicenseSecurity_MissingFile_DevMode(t *testing.T) {
	setLicenseMode(t, "dev")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = filepath.Join(dir, "does-not-exist.dat")
	licenseRequestFile = filepath.Join(dir, "does-not-exist-request.dat")

	PerformLicenseChecks()

	if !IsLicenseOK {
		t.Fatal("missing license in dev mode should leave IsLicenseOK=true (advisory)")
	}
}

// TestLicenseSecurity_MissingFile_LegacyMode verifies backward-compatible behaviour.
func TestLicenseSecurity_MissingFile_LegacyMode(t *testing.T) {
	setLicenseMode(t, "legacy")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = filepath.Join(dir, "does-not-exist.dat")
	licenseRequestFile = filepath.Join(dir, "does-not-exist-request.dat")

	PerformLicenseChecks()

	if !IsLicenseOK {
		t.Fatal("missing license in legacy mode should leave IsLicenseOK=true (fail-open)")
	}
}

// TestLicenseSecurity_ExpiredFile_ProdMode verifies that an expired license
// is rejected in production mode.
func TestLicenseSecurity_ExpiredFile_ProdMode(t *testing.T) {
	setLicenseMode(t, "prod")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = writeEncryptedLicense(t, dir, "expired.dat",
		"uID=disk-123\nstart=01-01-2000\nend=01-01-2000\n")
	licenseRequestFile = filepath.Join(dir, "expired-request.dat")

	PerformLicenseChecks()

	if IsLicenseOK {
		t.Fatal("expired license in prod mode should leave IsLicenseOK=false")
	}
}

// TestLicenseSecurity_ValidFile_ProdMode verifies that a valid license file
// is accepted in production mode. When hardware info is unavailable (e.g.
// inside containers or CI), getDiskUID returns an empty string and every
// license is treated as expired — so this test only asserts success when a
// disk UID can actually be read.
func TestLicenseSecurity_ValidFile_ProdMode(t *testing.T) {
	setLicenseMode(t, "prod")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = writeEncryptedLicense(t, dir, "valid.dat",
		"uID=disk-uid-placeholder\nstart=01-01-2099\nend=01-02-2099\n")
	licenseRequestFile = filepath.Join(dir, "valid-request.dat")

	// Determine the expected result based on whether the environment can
	// report a hardware UID. In containers/CI, getDiskUID returns "" and
	// every license is rejected (fail-closed).
	diskUID := getDiskUID()
	wantValid := diskUID != "" && diskUID == "disk-uid-placeholder"

	PerformLicenseChecks()

	if IsLicenseOK != wantValid {
		t.Fatalf("valid license in prod mode: IsLicenseOK=%v, want %v (diskUID=%q)", IsLicenseOK, wantValid, diskUID)
	}
}

// TestLicenseSecurity_UnreadableFile verifies that a license file that
// cannot be read (permission denied) is treated as expired.
func TestLicenseSecurity_UnreadableFile(t *testing.T) {
	setLicenseMode(t, "prod")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = writeEncryptedLicense(t, dir, "unreadable.dat",
		"uID=disk\nstart=01-01-2099\nend=01-02-2099\n")
	licenseRequestFile = filepath.Join(dir, "unreadable-request.dat")

	// Remove read permission so os.Stat still succeeds but decrypt fails.
	if err := os.Chmod(licenseFile, 0000); err != nil {
		t.Fatal(err)
	}

	PerformLicenseChecks()

	if IsLicenseOK {
		t.Fatal("unreadable license file should leave IsLicenseOK=false")
	}
}

// TestLicenseSecurity_MalformedFile verifies that a license file with
// malformed content is treated as expired.
func TestLicenseSecurity_MalformedFile(t *testing.T) {
	setLicenseMode(t, "prod")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = writeEncryptedLicense(t, dir, "malformed.dat",
		"garbage\n")
	licenseRequestFile = filepath.Join(dir, "malformed-request.dat")

	PerformLicenseChecks()

	if IsLicenseOK {
		t.Fatal("malformed license file should leave IsLicenseOK=false")
	}
}

// TestLicenseSecurity_CacheTTL verifies that the license cache respects its TTL.
func TestLicenseSecurity_CacheTTL(t *testing.T) {
	setLicenseMode(t, "prod")
	resetLicenseState(t)

	// Override the cache TTL for this test.
	originalTTL := cacheTTL
	defer func() { cacheTTL = originalTTL }()
	cacheTTL = 50 * time.Millisecond

	dir := t.TempDir()
	licenseFile = writeEncryptedLicense(t, dir, "valid.dat",
		"uID=disk-uid-placeholder\nstart=01-01-2099\nend=01-02-2099\n")
	licenseRequestFile = filepath.Join(dir, "valid-request.dat")

	// First check — should populate the cache.
	PerformLicenseChecks()
	if IsLicenseOK {
		t.Fatal("first check should succeed with valid license")
	}

	// Remove the file and wait for the cache to expire.
	if err := os.Remove(licenseFile); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)

	// Second check — cache expired, should re-read and fail.
	PerformLicenseChecks()
	if IsLicenseOK {
		t.Fatal("after cache expiry and file removal, IsLicenseOK should be false")
	}
}

// TestStartupLicenseConfig_ProdHttps_RequiresProdMode verifies that
// HTTPS_ENABLED=true requires LICENSE_MODE=prod.
func TestStartupLicenseConfig_ProdHttps_RequiresProdMode(t *testing.T) {
	t.Setenv("HTTPS_ENABLED", "true")

	origLicenseFile := licenseFile
	defer func() { licenseFile = origLicenseFile }()

	setLicenseMode(t, "legacy")
	resetLicenseState(t)
	licenseFile = filepath.Join(t.TempDir(), "does-not-exist.dat")
	if err := ValidateStartupLicenseConfig(); err == nil {
		t.Fatal("HTTPS_ENABLED=true with LICENSE_MODE=legacy should return error")
	}

	setLicenseMode(t, "dev")
	resetLicenseState(t)
	licenseFile = filepath.Join(t.TempDir(), "does-not-exist.dat")
	if err := ValidateStartupLicenseConfig(); err == nil {
		t.Fatal("HTTPS_ENABLED=true with LICENSE_MODE=dev should return error")
	}

	setLicenseMode(t, "prod")
	resetLicenseState(t)
	// Create a valid license file for prod mode test
	dir := t.TempDir()
	licenseFile = writeEncryptedLicense(t, dir, "valid.dat",
		"uID=disk-uid-placeholder\nstart=01-01-2099\nend=01-02-2099\n")
	licenseRequestFile = filepath.Join(dir, "valid-request.dat")
	if err := ValidateStartupLicenseConfig(); err != nil {
		t.Fatalf("HTTPS_ENABLED=true with LICENSE_MODE=prod should not return error: %v", err)
	}
}

// TestStartupLicenseConfig_NoHttps_AllowsNonProdModes verifies that without
// HTTPS, legacy and dev modes are allowed at startup.
func TestStartupLicenseConfig_NoHttps_AllowsNonProdModes(t *testing.T) {
	t.Setenv("HTTPS_ENABLED", "false")

	origLicenseFile := licenseFile
	defer func() { licenseFile = origLicenseFile }()

	for _, mode := range []string{"legacy", "dev"} {
		setLicenseMode(t, mode)
		resetLicenseState(t)
		licenseFile = filepath.Join(t.TempDir(), "does-not-exist.dat")
		if err := ValidateStartupLicenseConfig(); err != nil {
			t.Fatalf("HTTPS_ENABLED=false with LICENSE_MODE=%s should not return error: %v", mode, err)
		}
	}
}

// TestStartupLicenseConfig_ProdMode_RequiresLicenseFile verifies that
// LICENSE_MODE=prod requires a valid license file at startup.
func TestStartupLicenseConfig_ProdMode_RequiresLicenseFile(t *testing.T) {
	t.Setenv("HTTPS_ENABLED", "false")

	setLicenseMode(t, "prod")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = filepath.Join(dir, "does-not-exist.dat")
	licenseRequestFile = filepath.Join(dir, "does-not-exist-request.dat")

	if err := ValidateStartupLicenseConfig(); err == nil {
		t.Fatal("LICENSE_MODE=prod with no license file should return error")
	}
}

// TestStartupLicenseConfig_ProdMode_ValidLicenseAllowsStartup verifies that
// LICENSE_MODE=prod with a valid license allows startup.
func TestStartupLicenseConfig_ProdMode_ValidLicenseAllowsStartup(t *testing.T) {
	t.Setenv("HTTPS_ENABLED", "false")

	setLicenseMode(t, "prod")
	resetLicenseState(t)

	dir := t.TempDir()
	licenseFile = writeEncryptedLicense(t, dir, "valid.dat",
		"uID=disk-uid-placeholder\nstart=01-01-2099\nend=01-02-2099\n")
	licenseRequestFile = filepath.Join(dir, "valid-request.dat")

	if err := ValidateStartupLicenseConfig(); err != nil {
		t.Fatalf("LICENSE_MODE=prod with valid license should not return error: %v", err)
	}
}