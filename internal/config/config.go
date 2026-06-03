package config

import (
	"bufio"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gitlab.com/homelab/meldbox/internal/auth"
)

type Config struct {
	Addr              string
	BaseURL           string
	DataDir           string
	SQLitePath        string
	MaxPasteBytes     int64
	DefaultTTL        time.Duration
	MaxTTL            time.Duration
	DefaultVisibility string
	IDLength          int
	UIUsername        string
	UIPasswordHash    string
	SessionSecret     string
	SessionTTL        time.Duration
	CookieSecure      bool
	APIKeys           []auth.APIKey
	EnableMetrics     bool
	RateLimitEnabled  bool
	RateLimitRPS      float64
	LogLevel          string
	LogFormat         string
	CleanupInterval   time.Duration
	WriteKeyCanDelete bool
}

func Load() (Config, error) {
	dataDir := env("MELDBOX_DATA_DIR", "/var/lib/meldbox")
	cfg := Config{
		Addr:              env("MELDBOX_ADDR", ":8080"),
		BaseURL:           strings.TrimRight(env("MELDBOX_BASE_URL", "http://localhost:8080"), "/"),
		DataDir:           dataDir,
		SQLitePath:        env("MELDBOX_SQLITE_PATH", filepath.Join(dataDir, "meldbox.db")),
		MaxPasteBytes:     int64(envInt("MELDBOX_MAX_PASTE_BYTES", 1048576)),
		DefaultTTL:        envDuration("MELDBOX_DEFAULT_TTL", 0),
		MaxTTL:            envDuration("MELDBOX_MAX_TTL", 0),
		DefaultVisibility: env("MELDBOX_DEFAULT_VISIBILITY", "private"),
		IDLength:          envInt("MELDBOX_ID_LENGTH", 14),
		UIUsername:        env("MELDBOX_UI_USERNAME", "admin"),
		UIPasswordHash:    os.Getenv("MELDBOX_UI_PASSWORD_HASH"),
		SessionSecret:     os.Getenv("MELDBOX_SESSION_SECRET"),
		SessionTTL:        envDuration("MELDBOX_SESSION_TTL", 12*time.Hour),
		CookieSecure:      envBool("MELDBOX_COOKIE_SECURE", false),
		EnableMetrics:     envBool("MELDBOX_ENABLE_METRICS", false),
		RateLimitEnabled:  envBool("MELDBOX_RATE_LIMIT_ENABLED", true),
		RateLimitRPS:      envFloat("MELDBOX_RATE_LIMIT_RPS", 5),
		LogLevel:          env("MELDBOX_LOG_LEVEL", "info"),
		LogFormat:         env("MELDBOX_LOG_FORMAT", "json"),
		CleanupInterval:   envDuration("MELDBOX_CLEANUP_INTERVAL", 5*time.Minute),
		WriteKeyCanDelete: envBool("MELDBOX_WRITE_KEY_CAN_DELETE", false),
	}

	if _, err := url.ParseRequestURI(cfg.BaseURL); err != nil {
		return cfg, fmt.Errorf("MELDBOX_BASE_URL must be absolute: %w", err)
	}
	if cfg.IDLength < 8 {
		return cfg, errors.New("MELDBOX_ID_LENGTH must be at least 8")
	}
	if cfg.MaxPasteBytes < 1 {
		return cfg, errors.New("MELDBOX_MAX_PASTE_BYTES must be positive")
	}
	if cfg.UIPasswordHash == "" {
		return cfg, errors.New("MELDBOX_UI_PASSWORD_HASH is required")
	}
	if cfg.SessionSecret == "" || len(cfg.SessionSecret) < 32 {
		return cfg, errors.New("MELDBOX_SESSION_SECRET must be at least 32 bytes")
	}
	keys, err := loadAPIKeys()
	if err != nil {
		return cfg, err
	}
	cfg.APIKeys = keys
	return cfg, nil
}

func loadAPIKeys() ([]auth.APIKey, error) {
	var keys []auth.APIKey
	for _, role := range []auth.Role{auth.RoleRead, auth.RoleWrite, auth.RoleAdmin} {
		name := "MELDBOX_API_KEY_" + strings.ToUpper(string(role))
		if key := os.Getenv(name); key != "" {
			keys = append(keys, auth.APIKey{Name: strings.ToLower(string(role)), Role: role, Secret: key})
		}
	}
	if path := os.Getenv("MELDBOX_API_KEYS_FILE"); path != "" {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, ":", 3)
			if len(parts) != 3 {
				return nil, fmt.Errorf("invalid API key file line: %q", line)
			}
			keys = append(keys, auth.APIKey{Name: parts[0], Role: auth.Role(parts[1]), Secret: parts[2]})
		}
		if err := scanner.Err(); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envInt(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err == nil {
		return value
	}
	return fallback
}

func envFloat(name string, fallback float64) float64 {
	value, err := strconv.ParseFloat(os.Getenv(name), 64)
	if err == nil {
		return value
	}
	return fallback
}

func envBool(name string, fallback bool) bool {
	value := strings.ToLower(os.Getenv(name))
	switch value {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func envDuration(name string, fallback time.Duration) time.Duration {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return value
}
