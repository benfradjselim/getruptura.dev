package incidents

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// Notifier tells the team that a response arrived.
type Notifier interface {
	Notify(ctx context.Context, id int64, r Response) error
}

// LogNotifier writes the subject to the log; used when no e-mail key is set.
type LogNotifier struct{}

func (LogNotifier) Notify(_ context.Context, id int64, r Response) error {
	log.Printf("notify: %s", Subject(id, r))
	return nil
}

const temURL = "https://api.scaleway.com/transactional-email/v1alpha1/regions/fr-par/emails" // Paris

// TEMNotifier sends the notification through Scaleway Transactional Email.
type TEMNotifier struct {
	SecretKey string
	ProjectID string
	From      string
	To        string
	Client    *http.Client
	// URL overrides the API address in tests.
	URL string
}

// Subject puts a requested call first, so it stands out in the inbox.
func Subject(id int64, r Response) string {
	prefix := ""
	if r.WantsCall {
		prefix = "[20 min call] "
	}
	ref := r.Ref
	if ref == "" {
		ref = "none"
	}
	return fmt.Sprintf("%sIncident survey #%d (%s, %s, ref %s)", prefix, id, r.Lang, r.Country, ref)
}

// Body lists every answer in plain text.
func Body(id int64, r Response) string {
	var b strings.Builder
	if r.WantsCall {
		fmt.Fprintf(&b, "ACCEPTS A 20-MINUTE CALL: %s\n\n", r.Email)
	}
	lines := [][2]string{
		{"Response", fmt.Sprint(id)}, {"Language", r.Lang}, {"Ref", r.Ref}, {"Sector", r.Sector}, {"Country", r.Country},
		{"Platforms", strings.Join(r.Platforms, ", ")}, {"Clusters", r.Clusters}, {"Where", r.Scope},
		{"Discovered by", r.Discovered}, {"Start to detection", r.DetectDelay}, {"Detection to fix", r.ResolveDelay},
		{"Warning signs", r.WarningSigns}, {"Which signs", r.WarningDetail},
		{"Wants results", fmt.Sprint(r.WantsResults)}, {"Wants a call", fmt.Sprint(r.WantsCall)}, {"E-mail", r.Email},
	}
	for _, l := range lines {
		fmt.Fprintf(&b, "%s: %s\n", l[0], l[1])
	}
	fmt.Fprintf(&b, "\nIncident:\n%s\n\nHow it was fixed:\n%s\n\nWhat would have helped:\n%s\n", r.Incident, r.Resolution, r.Helped)
	return b.String()
}

func (n TEMNotifier) Notify(ctx context.Context, id int64, r Response) error {
	payload, err := json.Marshal(map[string]any{
		"from":       map[string]string{"email": n.From, "name": "Ruptura survey"},
		"to":         []map[string]string{{"email": n.To}},
		"subject":    Subject(id, r),
		"text":       Body(id, r),
		"project_id": n.ProjectID,
	})
	if err != nil {
		return fmt.Errorf("encode e-mail: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.endpoint(), bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build e-mail request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Auth-Token", n.SecretKey)
	client := n.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send e-mail: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("send e-mail: status %d: %s", resp.StatusCode, msg)
	}
	return nil
}

func (n TEMNotifier) endpoint() string {
	if n.URL != "" {
		return n.URL
	}
	return temURL
}
