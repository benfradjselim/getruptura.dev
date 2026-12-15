package incidents

import "testing"

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

const token = "0123456789abcdef0123456789abcdef"

func TestConfigDefaults(t *testing.T) {
	c, err := ConfigFrom(envOf(map[string]string{"EXPORT_TOKEN": token}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != "127.0.0.1:8081" || c.RateLimit != 20 || c.RateWindow.Minutes() != 10 || c.Origins[0] != "https://getruptura.dev" {
		t.Errorf("defaults %+v", c)
	}
	if _, ok := c.Notifier().(LogNotifier); !ok {
		t.Error("no password should log instead of mailing")
	}
}

func TestConfigSMTP(t *testing.T) {
	c, err := ConfigFrom(envOf(map[string]string{"EXPORT_TOKEN": token, "SMTP_USER": "me@gmail.com", "SMTP_PASSWORD": "app pass",
		"ALLOWED_ORIGINS": "https://getruptura.dev,https://survey-preview.getruptura.dev"}))
	if err != nil {
		t.Fatal(err)
	}
	n, ok := c.Notifier().(SMTPNotifier)
	if !ok || n.From != "me@gmail.com" || n.Host != "smtp.gmail.com" || n.Port != "587" || len(c.Origins) != 2 {
		t.Errorf("smtp %+v origins %v", n, c.Origins)
	}
}

func TestConfigRejects(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"short token":       {"EXPORT_TOKEN": "short"},
		"bad limit":         {"EXPORT_TOKEN": token, "RATE_LIMIT": "0"},
		"bad window":        {"EXPORT_TOKEN": token, "RATE_WINDOW": "soon"},
		"password, no user": {"EXPORT_TOKEN": token, "SMTP_PASSWORD": "x"},
	} {
		if _, err := ConfigFrom(envOf(env)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
