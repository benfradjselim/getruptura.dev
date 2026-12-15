package incidents

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Config is the service configuration, read from the environment by
// cmd/survey-api. Secrets (EXPORT_TOKEN, SMTP_PASSWORD) live only in the
// environment file on the server, never in this repository.
type Config struct {
	Listen      string
	DBPath      string
	ExportToken string
	Origins     []string
	RateLimit   int
	RateWindow  time.Duration
	SMTP        SMTPNotifier
}

// ConfigFrom reads the configuration through getenv (os.Getenv in main).
func ConfigFrom(getenv func(string) string) (Config, error) {
	get := func(key, fallback string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return fallback
	}
	limit, err := strconv.Atoi(get("RATE_LIMIT", "20"))
	if err != nil || limit < 1 {
		return Config{}, fmt.Errorf("RATE_LIMIT: want a positive number, got %q", get("RATE_LIMIT", ""))
	}
	window, err := time.ParseDuration(get("RATE_WINDOW", "10m"))
	if err != nil || window <= 0 {
		return Config{}, fmt.Errorf("RATE_WINDOW: want a duration like 10m, got %q", get("RATE_WINDOW", ""))
	}
	c := Config{
		Listen:      get("LISTEN_ADDR", "127.0.0.1:8081"),
		DBPath:      get("DB_PATH", "/var/lib/ruptura-survey/responses.db"),
		ExportToken: get("EXPORT_TOKEN", ""),
		Origins:     strings.Split(get("ALLOWED_ORIGINS", "https://getruptura.dev"), ","),
		RateLimit:   limit,
		RateWindow:  window,
		SMTP: SMTPNotifier{
			Host: get("SMTP_HOST", "smtp.gmail.com"), Port: get("SMTP_PORT", "587"),
			User: get("SMTP_USER", ""), Password: get("SMTP_PASSWORD", ""),
			To: get("NOTIFY_TO", "contact@getruptura.dev"),
		},
	}
	c.SMTP.From = get("NOTIFY_FROM", c.SMTP.User)
	if len(c.ExportToken) < 32 {
		return Config{}, errors.New("EXPORT_TOKEN: set a random token of at least 32 characters")
	}
	if c.SMTP.Password != "" && c.SMTP.User == "" {
		return Config{}, errors.New("SMTP_USER is needed with SMTP_PASSWORD")
	}
	return c, nil
}

// Notifier returns the SMTP notifier, or the log when no password is set.
func (c Config) Notifier() Notifier {
	if c.SMTP.Password == "" {
		return LogNotifier{}
	}
	return c.SMTP
}
