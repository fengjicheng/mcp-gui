package config

import "strings"

// Config 主配置结构体
type Config struct {
	ServerMode                  string              `yaml:"serverMode"`
	ExportRootDir               string              `yaml:"exportRootDir"`
	LogFile                     string              `yaml:"logFile"`
	LogLevel                    string              `yaml:"logLevel"`
	AuditLogEnabled             bool                `yaml:"auditLogEnabled"`
	AuditLogFile                string              `yaml:"auditLogFile"`
	AuditLogLevel               string              `yaml:"auditLogLevel"`
	AuditResultDir              string              `yaml:"auditResultDir"`
	AuditContentEnabled         bool                `yaml:"auditContentEnabled"`
	AuditResultMaxFiles         int                 `yaml:"auditResultMaxFiles"`
	AuditResultMaxAgeDays       int                 `yaml:"auditResultMaxAgeDays"`
	ComTaskTimeoutSeconds       int                 `yaml:"comTaskTimeoutSeconds"`
	BusyGuardReadTTLMillis      int                 `yaml:"busyGuardReadTtlMillis"`
	BusyGuardUncertainTTLSecond int                 `yaml:"busyGuardUncertainTtlSeconds"`
	WorkerRequestTimeoutSeconds int                 `yaml:"workerRequestTimeoutSeconds"`
	WorkerStartupTimeoutSeconds int                 `yaml:"workerStartupTimeoutSeconds"`
	WorkerLogDir                string              `yaml:"workerLogDir"`
	SapGuiPath                  string              `yaml:"sapGuiPath"`
	SapShcutPath                string              `yaml:"sapShcutPath"`
	LogMaxSize                  int                 `yaml:"logMaxSize"`
	LogMaxBackups               int                 `yaml:"logMaxBackups"`
	LogMaxAge                   int                 `yaml:"logMaxAge"`
	SapSystem                   []SapSystem         `yaml:"sapSystem"`
	SmartDispatch               SmartDispatchConfig `yaml:"smartDispatch"`
	auditLogEnabledSet          bool
}

// SmartDispatchConfig 智能调度配置
type SmartDispatchConfig struct {
	Enabled              bool     `yaml:"enabled"`
	QuickTimeoutSeconds  int      `yaml:"quickTimeoutSeconds"`
	EnabledForOperations []string `yaml:"enabledForOperations"`
}

// SapSystem SAP 系统配置结构体
type SapSystem struct {
	SID         string `yaml:"sid"`
	Description string `yaml:"description"`
	ConnName    string `yaml:"connName"`
	Mandt       string `yaml:"mandt"`
	User        string `yaml:"user"`
	Password    string `yaml:"password"`
	PasswordEnv string `yaml:"passwordEnv"`
	Language    string `yaml:"language"`
}

// IsReadOnly reports whether the server must reject write-capable tools.
func (c *Config) IsReadOnly() bool {
	return c == nil || strings.EqualFold(strings.TrimSpace(c.ServerMode), "readonly")
}
