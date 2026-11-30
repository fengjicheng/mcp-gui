package config

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/sys/windows"
)

func resetConfigForTest(cfg *Config, err error) {
	mu.Lock()
	defer mu.Unlock()
	config = cfg
	configErr = err
	configOnce = sync.Once{}
	if cfg != nil || err != nil {
		configOnce.Do(func() {})
	}
}

func TestGetSapSystemBySIDRequiresExactMatch(t *testing.T) {
	resetConfigForTest(&Config{SapSystem: []SapSystem{
		{SID: "R1E", ConnName: "R1E"},
		{SID: "S4H", ConnName: "S4H"},
	}}, nil)
	t.Cleanup(func() { resetConfigForTest(nil, nil) })

	for _, tc := range []struct {
		sid  string
		want string
	}{
		{sid: "r1e", want: "R1E"},
		{sid: "S4H", want: "S4H"},
	} {
		got, err := GetSapSystemBySID(tc.sid)
		if err != nil {
			t.Fatalf("GetSapSystemBySID(%q) returned error: %v", tc.sid, err)
		}
		if got.SID != tc.want {
			t.Fatalf("GetSapSystemBySID(%q) = %q, want %q", tc.sid, got.SID, tc.want)
		}
	}

	for _, sid := range []string{"", "S4", "S", "R1", "S4X"} {
		if got, err := GetSapSystemBySID(sid); err == nil {
			t.Fatalf("GetSapSystemBySID(%q) unexpectedly returned %q", sid, got.SID)
		}
	}
}

func TestSAPConfigPathIsExclusive(t *testing.T) {
	resetConfigForTest(nil, nil)
	t.Cleanup(func() { resetConfigForTest(nil, nil) })

	missing := filepath.Join(t.TempDir(), "missing-config.yaml")
	t.Setenv("SAP_CONFIG_PATH", missing)
	_, err := GetConfig()
	if err == nil {
		t.Fatal("GetConfig succeeded with a missing SAP_CONFIG_PATH")
	}
	if !strings.Contains(err.Error(), missing) {
		t.Fatalf("error %q does not identify SAP_CONFIG_PATH %q", err, missing)
	}
}

func TestSAPConfigPathRejectsInvalidYAML(t *testing.T) {
	resetConfigForTest(nil, nil)
	t.Cleanup(func() { resetConfigForTest(nil, nil) })

	path := filepath.Join(t.TempDir(), "broken.yaml")
	if err := os.WriteFile(path, []byte("sapSystem: ["), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SAP_CONFIG_PATH", path)
	_, err := GetConfig()
	if err == nil {
		t.Fatal("GetConfig succeeded with invalid YAML from SAP_CONFIG_PATH")
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("error %q does not identify SAP_CONFIG_PATH %q", err, path)
	}
}

func TestConfiguredPasswordCanComeFromEnvironment(t *testing.T) {
	t.Setenv("SAP_TEST_PASSWORD", "sentinel-from-env")
	cfg := &Config{SapSystem: []SapSystem{{SID: "R1E", PasswordEnv: "SAP_TEST_PASSWORD"}}}
	if err := resolveConfiguredPasswords(cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.SapSystem[0].Password != "sentinel-from-env" {
		t.Fatalf("resolved password = %q", cfg.SapSystem[0].Password)
	}
}

func TestServerModeDefaultsToReadOnly(t *testing.T) {
	cfg := &Config{}
	if err := applyDefaultsAndNormalize(cfg, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if !cfg.IsReadOnly() {
		t.Fatalf("default server mode = %q, want readonly", cfg.ServerMode)
	}
}

func TestInitLoggerRejectsUnwritablePath(t *testing.T) {
	cfg := &Config{
		LogFile:  t.TempDir(),
		LogLevel: "info",
	}
	if err := initLogger(cfg); err == nil {
		t.Fatal("initLogger accepted a directory as the log file")
	}
}

func TestSecurePathAppliesProtectedDACL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.json")
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SecurePath(path, false); err != nil {
		t.Fatal(err)
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	control, _, err := sd.Control()
	if err != nil {
		t.Fatal(err)
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		t.Fatal("DACL is not protected")
	}
}

func TestPlaintextYAMLPasswordIsRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte("sapGuiPath: \"C:\\\\SAP\\\\saplogon.exe\"\n" +
		"sapShcutPath: \"C:\\\\SAP\\\\sapshcut.exe\"\n" +
		"sapSystem:\n" +
		"  - sid: \"R1E\"\n" +
		"    connName: \"R1E\"\n" +
		"    mandt: \"800\"\n" +
		"    user: \"basis\"\n" +
		"    password: \"plaintext-secret\"\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfigPath(path); err == nil {
		t.Fatal("loadConfigPath accepted plaintext YAML password")
	}
}
