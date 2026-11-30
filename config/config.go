package config

import (
	"encoding/binary"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/sys/windows"
	"gopkg.in/natefinch/lumberjack.v2"
	"gopkg.in/yaml.v3"
)

const (
	windowsCodePageANSI                = 0
	defaultLogFile                     = "logs/sap-gui-mcp.log"
	defaultAuditLogFile                = "logs/mcp-audit.log"
	defaultAuditResultDir              = "logs/audit-results"
	defaultAuditResultMaxFiles         = 100
	defaultAuditResultMaxAgeDays       = 7
	defaultExportRootDir               = "exports"
	defaultServerMode                  = "readonly"
	defaultLogLevel                    = "info"
	defaultComTaskTimeoutSeconds       = 20
	defaultBusyGuardReadTTLMillis      = 200
	defaultBusyGuardUncertainTTLSecond = 10
	defaultWorkerRequestTimeoutSeconds = 25
	defaultWorkerStartupTimeoutSeconds = 5
	defaultWorkerLogDir                = "logs/workers"
	defaultLogMaxSize                  = 100
	defaultLogMaxAge                   = 7
	defaultLogBackups                  = 3
	defaultSmartDispatchEnabled        = true
	defaultSmartDispatchQuickTimeout   = 3
)

var (
	config     *Config
	configOnce sync.Once
	configErr  error
	mu         sync.RWMutex
)

// GetConfig 获取 SAP 配置，单例且线程安全。
func GetConfig() (*Config, error) {
	mu.Lock()
	defer mu.Unlock()

	configOnce.Do(func() {
		config, configErr = loadConfig()
	})

	return config, configErr
}

func loadConfig() (*Config, error) {
	if envPath := strings.TrimSpace(os.Getenv("SAP_CONFIG_PATH")); envPath != "" {
		return loadConfigPath(envPath)
	}

	exePath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("failed to get executable path: %w", err)
	}
	exeDir := filepath.Dir(exePath)

	configPaths := []string{
		filepath.Join(exeDir, "config.yaml"),
		filepath.Join(exeDir, "config.yml"),
		filepath.Join(exeDir, "sap-config.yaml"),
		filepath.Join(exeDir, "sap_config.yaml"),
		"config.yaml",
		"config.yml",
		"sap-config.yaml",
		"sap_config.yaml",
	}

	var lastErr error
	for _, configPath := range configPaths {
		if _, err := os.Stat(configPath); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			lastErr = fmt.Errorf("failed to stat config file %s: %w", configPath, err)
			continue
		}
		cfg, err := loadConfigPath(configPath)
		if err != nil {
			lastErr = err
			continue
		}
		return cfg, nil
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("no config file found in any of the expected locations: %v", configPaths)
}

func loadConfigPath(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}
	data, err = decodeConfigData(data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode config file %s: %w", configPath, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", configPath, err)
	}
	if err := resolveConfiguredPasswords(&cfg); err != nil {
		return nil, fmt.Errorf("failed to resolve configured credentials for %s: %w", configPath, err)
	}
	cfg.auditLogEnabledSet = yamlMappingHasKey(data, "auditLogEnabled")

	configBaseDir := filepath.Dir(configPath)
	if absConfigPath, err := filepath.Abs(configPath); err == nil {
		configBaseDir = filepath.Dir(absConfigPath)
	}
	if err := applyDefaultsAndNormalize(&cfg, configBaseDir); err != nil {
		return nil, fmt.Errorf("failed to normalize config file %s: %w", configPath, err)
	}
	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("config validation failed for %s: %w", configPath, err)
	}
	if err := initLogger(&cfg); err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	return &cfg, nil
}

func resolveConfiguredPasswords(cfg *Config) error {
	for i := range cfg.SapSystem {
		envName := strings.TrimSpace(cfg.SapSystem[i].PasswordEnv)
		if envName == "" {
			continue
		}
		value, ok := os.LookupEnv(envName)
		if !ok || value == "" {
			return fmt.Errorf("SAP system %s references missing environment variable %s", cfg.SapSystem[i].SID, envName)
		}
		cfg.SapSystem[i].Password = value
	}
	return nil
}

func decodeConfigData(data []byte) ([]byte, error) {
	if text, ok := decodeUTF16BOM(data); ok {
		return []byte(sanitizeConfigText(text)), nil
	}
	if text, ok := decodeLikelyUTF16(data); ok {
		return []byte(sanitizeConfigText(text)), nil
	}
	if len(data) >= 3 && data[0] == 0xef && data[1] == 0xbb && data[2] == 0xbf {
		data = data[3:]
	}
	if utf8.Valid(data) {
		return []byte(sanitizeConfigText(string(data))), nil
	}
	text, err := decodeWindowsANSI(data)
	if err != nil {
		return nil, fmt.Errorf("config file is not valid UTF-8 and Windows ANSI fallback failed: %w", err)
	}
	return []byte(sanitizeConfigText(text)), nil
}

func decodeUTF16BOM(data []byte) (string, bool) {
	if len(data) < 2 {
		return "", false
	}

	var order binary.ByteOrder
	switch {
	case data[0] == 0xff && data[1] == 0xfe:
		order = binary.LittleEndian
	case data[0] == 0xfe && data[1] == 0xff:
		order = binary.BigEndian
	default:
		return "", false
	}

	data = data[2:]
	if len(data)%2 != 0 {
		data = data[:len(data)-1]
	}
	chars := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		chars = append(chars, order.Uint16(data[i:i+2]))
	}
	return string(utf16.Decode(chars)), true
}

func decodeLikelyUTF16(data []byte) (string, bool) {
	if len(data) < 4 {
		return "", false
	}

	sampleLen := len(data)
	if sampleLen > 4096 {
		sampleLen = 4096
	}
	evenNULs := 0
	oddNULs := 0
	for i := 0; i < sampleLen; i++ {
		if data[i] != 0 {
			continue
		}
		if i%2 == 0 {
			evenNULs++
		}
		if i%2 == 1 {
			oddNULs++
		}
	}

	pairs := sampleLen / 2
	if pairs == 0 {
		return "", false
	}

	var order binary.ByteOrder
	switch {
	case oddNULs > pairs/4 && oddNULs > evenNULs*4:
		order = binary.LittleEndian
	case evenNULs > pairs/4 && evenNULs > oddNULs*4:
		order = binary.BigEndian
	default:
		return "", false
	}

	if len(data)%2 != 0 {
		data = data[:len(data)-1]
	}
	chars := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		chars = append(chars, order.Uint16(data[i:i+2]))
	}
	return string(utf16.Decode(chars)), true
}

func sanitizeConfigText(text string) string {
	text = strings.TrimPrefix(text, "\ufeff")
	return strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', '\t':
			return r
		}
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, text)
}

func decodeWindowsANSI(data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}

	size, err := windows.MultiByteToWideChar(windowsCodePageANSI, 0, &data[0], int32(len(data)), nil, 0)
	if err != nil {
		return "", err
	}
	if size == 0 {
		return "", nil
	}
	wide := make([]uint16, size)
	if _, err := windows.MultiByteToWideChar(windowsCodePageANSI, 0, &data[0], int32(len(data)), &wide[0], size); err != nil {
		return "", err
	}
	return string(utf16.Decode(wide)), nil
}

func applyDefaultsAndNormalize(cfg *Config, baseDir string) error {
	if cfg.ServerMode == "" {
		cfg.ServerMode = defaultServerMode
	}
	cfg.ServerMode = strings.ToLower(strings.TrimSpace(cfg.ServerMode))
	if cfg.ServerMode != "readonly" && cfg.ServerMode != "full" {
		return fmt.Errorf("serverMode must be readonly or full")
	}
	if cfg.ExportRootDir == "" {
		cfg.ExportRootDir = defaultExportRootDir
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = defaultLogLevel
	}
	if cfg.LogMaxSize <= 0 {
		cfg.LogMaxSize = defaultLogMaxSize
	}
	if cfg.LogMaxBackups <= 0 {
		cfg.LogMaxBackups = defaultLogBackups
	}
	if cfg.LogMaxAge <= 0 {
		cfg.LogMaxAge = defaultLogMaxAge
	}
	if cfg.LogFile == "" {
		cfg.LogFile = defaultLogFile
	}
	if cfg.AuditLogFile == "" {
		cfg.AuditLogFile = defaultAuditLogFile
	}
	if cfg.AuditResultDir == "" {
		cfg.AuditResultDir = defaultAuditResultDir
	}
	if cfg.AuditResultMaxFiles <= 0 {
		cfg.AuditResultMaxFiles = defaultAuditResultMaxFiles
	}
	if cfg.AuditResultMaxAgeDays <= 0 {
		cfg.AuditResultMaxAgeDays = defaultAuditResultMaxAgeDays
	}
	if cfg.ComTaskTimeoutSeconds <= 0 {
		cfg.ComTaskTimeoutSeconds = defaultComTaskTimeoutSeconds
	}
	if cfg.BusyGuardReadTTLMillis <= 0 {
		cfg.BusyGuardReadTTLMillis = defaultBusyGuardReadTTLMillis
	}
	if cfg.BusyGuardUncertainTTLSecond <= 0 {
		cfg.BusyGuardUncertainTTLSecond = defaultBusyGuardUncertainTTLSecond
	}
	if cfg.WorkerRequestTimeoutSeconds <= 0 {
		cfg.WorkerRequestTimeoutSeconds = defaultWorkerRequestTimeoutSeconds
	}
	if cfg.WorkerStartupTimeoutSeconds <= 0 {
		cfg.WorkerStartupTimeoutSeconds = defaultWorkerStartupTimeoutSeconds
	}
	if cfg.WorkerLogDir == "" {
		cfg.WorkerLogDir = defaultWorkerLogDir
	}
	if !cfg.auditLogEnabledSet {
		cfg.AuditLogEnabled = true
	}
	if cfg.AuditLogLevel == "" {
		cfg.AuditLogLevel = cfg.LogLevel
	}

	// Smart dispatch defaults - enable by default
	if cfg.SmartDispatch.QuickTimeoutSeconds <= 0 {
		cfg.SmartDispatch.QuickTimeoutSeconds = defaultSmartDispatchQuickTimeout
	}
	// Default enabled for backward compatibility
	cfg.SmartDispatch.Enabled = true

	var err error
	cfg.LogFile, err = normalizeLogPath(cfg.LogFile, baseDir)
	if err != nil {
		return fmt.Errorf("normalize logFile: %w", err)
	}
	cfg.AuditLogFile, err = normalizeLogPath(cfg.AuditLogFile, baseDir)
	if err != nil {
		return fmt.Errorf("normalize auditLogFile: %w", err)
	}
	cfg.AuditResultDir, err = normalizeDirPath(cfg.AuditResultDir, baseDir)
	if err != nil {
		return fmt.Errorf("normalize auditResultDir: %w", err)
	}
	cfg.WorkerLogDir, err = normalizeDirPath(cfg.WorkerLogDir, baseDir)
	if err != nil {
		return fmt.Errorf("normalize workerLogDir: %w", err)
	}
	cfg.ExportRootDir, err = normalizeDirPath(cfg.ExportRootDir, baseDir)
	if err != nil {
		return fmt.Errorf("normalize exportRootDir: %w", err)
	}

	return nil
}

func yamlMappingHasKey(data []byte, key string) bool {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return false
	}
	if len(root.Content) == 0 {
		return false
	}
	node := root.Content[0]
	if node.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return true
		}
	}
	return false
}

func normalizeLogPath(path string, baseDir string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path is empty")
	}

	absPath := path
	if !filepath.IsAbs(path) {
		if baseDir == "" {
			var err error
			baseDir, err = os.Getwd()
			if err != nil {
				return "", err
			}
		}
		absPath = filepath.Join(baseDir, path)
	}

	var err error
	absPath, err = filepath.Abs(absPath)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o700); err != nil {
		return "", err
	}
	return absPath, nil
}

func normalizeDirPath(path string, baseDir string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path is empty")
	}

	absPath := path
	if !filepath.IsAbs(path) {
		if baseDir == "" {
			var err error
			baseDir, err = os.Getwd()
			if err != nil {
				return "", err
			}
		}
		absPath = filepath.Join(baseDir, path)
	}

	var err error
	absPath, err = filepath.Abs(absPath)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(absPath, 0o700); err != nil {
		return "", err
	}
	return absPath, nil
}

// ParseLogLevel 将字符串日志级别转换为 slog.Level
func ParseLogLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// EnsureWritableFile fails startup when a log target cannot be opened. The
// probe file is closed immediately; the rotating writer owns the long-lived
// handle after startup.
func EnsureWritableFile(path string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("log file path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create log directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open log file %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close log file probe %s: %w", path, err)
	}
	if err := SecurePath(path, false); err != nil {
		return err
	}
	return nil
}

func initLogger(cfg *Config) error {
	if err := EnsureWritableFile(cfg.LogFile); err != nil {
		return err
	}
	level := ParseLogLevel(cfg.LogLevel)

	logWriter := &lumberjack.Logger{
		Filename:   cfg.LogFile,
		MaxSize:    cfg.LogMaxSize,
		MaxBackups: cfg.LogMaxBackups,
		MaxAge:     cfg.LogMaxAge,
		Compress:   true,
	}

	handler := slog.NewTextHandler(logWriter, &slog.HandlerOptions{
		Level: level,
	})
	slog.SetDefault(slog.New(handler))

	slog.Info("logger initialized",
		"log_file", cfg.LogFile,
		"audit_log_file", cfg.AuditLogFile,
		"log_level", cfg.LogLevel,
		"audit_log_enabled", cfg.AuditLogEnabled,
	)

	return nil
}

func validateConfig(cfg *Config) error {
	if cfg.SapGuiPath == "" {
		return fmt.Errorf("guiPath is required")
	}
	if cfg.SapShcutPath == "" {
		return fmt.Errorf("shcutPath is required")
	}
	if len(cfg.SapSystem) == 0 {
		return fmt.Errorf("at least one SAP system configuration is required")
	}

	for i, system := range cfg.SapSystem {
		if system.SID == "" {
			return fmt.Errorf("SID is required for SAP system at index %d", i)
		}
		if system.ConnName == "" {
			return fmt.Errorf("connName is required for SAP system %s", system.SID)
		}
		if system.User == "" {
			return fmt.Errorf("user is required for SAP system %s", system.SID)
		}
		if system.Password == "" {
			return fmt.Errorf("password is required for SAP system %s", system.SID)
		}
	}

	return nil
}

// GetSapSystemBySID 根据 SID 精确获取 SAP 系统配置。
// 登录目标不允许子串或前缀匹配；找不到时必须失败，避免误登录。
func GetSapSystemBySID(sid string) (*SapSystem, error) {
	cfg, err := GetConfig()
	if err != nil {
		return nil, err
	}

	mu.RLock()
	defer mu.RUnlock()

	searchSID := strings.ToUpper(strings.TrimSpace(sid))
	if searchSID == "" {
		return nil, fmt.Errorf("SAP system SID is required")
	}
	for i := range cfg.SapSystem {
		if strings.EqualFold(strings.TrimSpace(cfg.SapSystem[i].SID), searchSID) {
			return &cfg.SapSystem[i], nil
		}
	}

	return nil, fmt.Errorf("SAP system with SID '%s' not found", sid)
}

// GetDefaultSapSystem 获取默认 SAP 系统配置。
func GetDefaultSapSystem() (*SapSystem, error) {
	cfg, err := GetConfig()
	if err != nil {
		return nil, err
	}

	mu.RLock()
	defer mu.RUnlock()

	if len(cfg.SapSystem) == 0 {
		return nil, fmt.Errorf("no SAP systems configured")
	}

	return &cfg.SapSystem[0], nil
}
