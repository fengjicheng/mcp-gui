package config

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestExplicitAuditLogDisabledIsPreserved(t *testing.T) {
	const data = "auditLogEnabled: false\n"
	var cfg Config
	if err := yaml.Unmarshal([]byte(data), &cfg); err != nil {
		t.Fatalf("unmarshal config: %v", err)
	}
	recordExplicitConfigKeys(&cfg, []byte(data))
	if err := applyDefaultsAndNormalize(&cfg, t.TempDir()); err != nil {
		t.Fatalf("normalize config: %v", err)
	}
	if cfg.AuditLogEnabled {
		t.Error("AuditLogEnabled = true, want explicit false")
	}
}

func TestLogRetentionDefaultsRespectExplicitZero(t *testing.T) {
	tests := []struct {
		name        string
		yaml        string
		wantBackups int
		wantMaxAge  int
	}{
		{name: "omitted", yaml: "{}", wantBackups: 3, wantMaxAge: 7},
		{name: "explicit zero", yaml: "logMaxBackups: 0\nlogMaxAge: 0\n", wantBackups: 0, wantMaxAge: 0},
		{name: "zero backups only", yaml: "logMaxBackups: 0\n", wantBackups: 0, wantMaxAge: 7},
		{name: "zero age only", yaml: "logMaxAge: 0\n", wantBackups: 3, wantMaxAge: 0},
		{name: "explicit values", yaml: "logMaxBackups: 9\nlogMaxAge: 11\n", wantBackups: 9, wantMaxAge: 11},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cfg Config
			if err := yaml.Unmarshal([]byte(tt.yaml), &cfg); err != nil {
				t.Fatalf("unmarshal config: %v", err)
			}
			recordExplicitConfigKeys(&cfg, []byte(tt.yaml))
			if err := applyDefaultsAndNormalize(&cfg, t.TempDir()); err != nil {
				t.Fatalf("normalize config: %v", err)
			}
			if cfg.LogMaxBackups != tt.wantBackups {
				t.Errorf("LogMaxBackups = %d, want %d", cfg.LogMaxBackups, tt.wantBackups)
			}
			if cfg.LogMaxAge != tt.wantMaxAge {
				t.Errorf("LogMaxAge = %d, want %d", cfg.LogMaxAge, tt.wantMaxAge)
			}
		})
	}
}
