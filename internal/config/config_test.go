package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/caarlos0/env/v11"
)

// A Maildir is the intake instead of a mailbox, so IMAP credentials are not
// required when one is configured.
func TestValidateMaildirNeedsNoIMAP(t *testing.T) {
	cfg := &Config{Maildir: MaildirConfig{Path: "/srv/mail/dmarc/Maildir"}}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("a configured Maildir must validate without IMAP settings, got %v", err)
	}

	if err := (&Config{}).Validate(); err == nil {
		t.Fatal("want an error when neither a Maildir nor an IMAP host is configured")
	}
}

func TestMaildirPathFromEnv(t *testing.T) {
	t.Setenv("MAILDIR_PATH", "/srv/mail/dmarc/Maildir")

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Maildir.Path != "/srv/mail/dmarc/Maildir" {
		t.Fatalf("want MAILDIR_PATH in the config, got %q", cfg.Maildir.Path)
	}
}

func TestMaildirDeadletterBoxFromEnv(t *testing.T) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Maildir.DeadletterMailbox != "DEADLETTER" {
		t.Fatalf("want the IMAP_DEADLETTER_BOX default, got %q", cfg.Maildir.DeadletterMailbox)
	}

	t.Setenv("IMAP_DEADLETTER_BOX", "BROKEN")
	if err := env.Parse(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Maildir.DeadletterMailbox != "BROKEN" {
		t.Fatalf("want IMAP_DEADLETTER_BOX in the config, got %q", cfg.Maildir.DeadletterMailbox)
	}
}

// The dashboard serves the domains and sending hosts collected from the
// mailbox, so it stays on the machine that runs it unless an operator says
// otherwise. The container images set SERVER_HOST because the port mapping
// reaches the interface, not loopback.
func TestServerHostDefaultsToLoopback(t *testing.T) {
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "db.sqlite"))
	t.Setenv("SERVER_HOST", "")

	cfg, err := Load(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Host != DefaultServerHost {
		t.Fatalf("want the %s default, got %q", DefaultServerHost, cfg.Server.Host)
	}
}

func TestServerHostFromEnv(t *testing.T) {
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "db.sqlite"))
	t.Setenv("SERVER_HOST", "0.0.0.0")

	cfg, err := Load(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Fatalf("want SERVER_HOST to win over the default, got %q", cfg.Server.Host)
	}
}

// MAX_REPORT_SIZE_MB raises or lowers the report size cap, and a value of zero
// or less keeps the 16 MB default instead of rejecting every report.
func TestMaxReportSizeFromEnv(t *testing.T) {
	cases := map[string]struct {
		envValue string
		wantMB   int
	}{
		"unset":    {"", 16},
		"raised":   {"64", 64},
		"lowered":  {"4", 4},
		"zero":     {"0", 16},
		"negative": {"-8", 16},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "db.sqlite"))
			t.Setenv("MAX_REPORT_SIZE_MB", tc.envValue)
			if tc.envValue == "" {
				if err := os.Unsetenv("MAX_REPORT_SIZE_MB"); err != nil {
					t.Fatal(err)
				}
			}

			cfg, err := Load(filepath.Join(t.TempDir(), "absent.json"))
			if err != nil {
				t.Fatal(err)
			}
			if cfg.MaxReportSizeMB != tc.wantMB {
				t.Fatalf("want %d MB, got %d", tc.wantMB, cfg.MaxReportSizeMB)
			}
			if wantBytes := int64(tc.wantMB) * 1024 * 1024; cfg.MaxReportSizeBytes() != wantBytes {
				t.Fatalf("want %d bytes, got %d", wantBytes, cfg.MaxReportSizeBytes())
			}
		})
	}
}

// The config file overrides MAX_REPORT_SIZE_MB like any other key, and the
// generated sample leaves the key out so the environment still reaches it.
func TestMaxReportSizeFromConfigFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATABASE_PATH", filepath.Join(dir, "db.sqlite"))
	t.Setenv("MAX_REPORT_SIZE_MB", "32")

	filePath := filepath.Join(dir, "set.json")
	if err := os.WriteFile(filePath, []byte(`{"max_report_size_mb": 64}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(filePath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxReportSizeMB != 64 {
		t.Fatalf("want the file's 64 MB over the environment's 32, got %d", cfg.MaxReportSizeMB)
	}

	samplePath := filepath.Join(dir, "sample.json")
	if err := GenerateSample(samplePath); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(samplePath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxReportSizeMB != 32 {
		t.Fatalf("want MAX_REPORT_SIZE_MB to reach the generated sample, got %d", cfg.MaxReportSizeMB)
	}
}

// GenerateSample writes a file an operator copies, and the file overrides the
// environment. Pinning the address there would beat SERVER_HOST in silence, so
// the sample leaves the key out and the default still comes from Load.
func TestGenerateSampleLeavesHostToTheEnvironment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := GenerateSample(path); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var sample struct {
		Server map[string]any `json:"server"`
	}
	if err := json.Unmarshal(data, &sample); err != nil {
		t.Fatal(err)
	}
	if _, ok := sample.Server["host"]; ok {
		t.Fatalf("a sample that names the host would override SERVER_HOST, got:\n%s", data)
	}

	t.Setenv("DATABASE_PATH", filepath.Join(dir, "db.sqlite"))
	t.Setenv("SERVER_HOST", "0.0.0.0")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Fatalf("want SERVER_HOST to reach the generated sample, got %q", cfg.Server.Host)
	}
}

// The sample leaves server.cors_allowed_origins out for the same reason: an
// empty string in the file would beat CORS_ALLOWED_ORIGINS in silence.
func TestGenerateSampleLeavesCORSOriginsToTheEnvironment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := GenerateSample(path); err != nil {
		t.Fatal(err)
	}

	t.Setenv("DATABASE_PATH", filepath.Join(dir, "db.sqlite"))
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://dash.example.com")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.CORSAllowedOrigins != "https://dash.example.com" {
		t.Fatalf("want CORS_ALLOWED_ORIGINS to reach the generated sample, got %q", cfg.Server.CORSAllowedOrigins)
	}
}

// The sample leaves imap.timeout_seconds out for the same reason: a zero in
// the file would beat IMAP_TIMEOUT_SECONDS in silence.
func TestGenerateSampleLeavesIMAPTimeoutToTheEnvironment(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := GenerateSample(path); err != nil {
		t.Fatal(err)
	}

	t.Setenv("DATABASE_PATH", filepath.Join(dir, "db.sqlite"))
	t.Setenv("IMAP_TIMEOUT_SECONDS", "120")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IMAP.TimeoutSeconds != 120 {
		t.Fatalf("want IMAP_TIMEOUT_SECONDS to reach the generated sample, got %d", cfg.IMAP.TimeoutSeconds)
	}
}
