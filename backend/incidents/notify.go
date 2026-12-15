package incidents

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// Notifier tells the team that a response arrived.
type Notifier interface {
	Notify(ctx context.Context, id int64, r Response) error
}

// LogNotifier writes the subject to the log; used when no SMTP password is set.
type LogNotifier struct{}

func (LogNotifier) Notify(_ context.Context, id int64, r Response) error {
	log.Printf("notify: %s", Subject(id, r))
	return nil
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

// Message builds the RFC 5322 message. Only the subject and body carry
// answer text; the subject holds validated codes only.
func Message(from, to string, id int64, r Response, now time.Time) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: Ruptura survey <%s>\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", to)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", Subject(id, r)))
	fmt.Fprintf(&b, "Date: %s\r\n", now.Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	// Browsers send \r\n in text areas: normalise to \n, then to CRLF.
	b.WriteString(strings.ReplaceAll(strings.ReplaceAll(Body(id, r), "\r\n", "\n"), "\n", "\r\n"))
	return []byte(b.String())
}

// SMTPNotifier sends the notification through an SMTP server with STARTTLS
// (Gmail with an app password).
type SMTPNotifier struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
	To       string
	// Insecure skips STARTTLS, for a local test server only.
	Insecure bool
}

const smtpTimeout = 20 * time.Second

func (n SMTPNotifier) Notify(ctx context.Context, id int64, r Response) error {
	deadline := time.Now().Add(smtpTimeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	conn, err := (&net.Dialer{Deadline: deadline}).DialContext(ctx, "tcp", net.JoinHostPort(n.Host, n.Port))
	if err != nil {
		return fmt.Errorf("smtp dial: %w", err)
	}
	if err := conn.SetDeadline(deadline); err != nil {
		conn.Close()
		return fmt.Errorf("smtp deadline: %w", err)
	}
	c, err := smtp.NewClient(conn, n.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("smtp hello: %w", err)
	}
	defer c.Close()
	if !n.Insecure {
		if err := c.StartTLS(&tls.Config{ServerName: n.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}
	if n.Password != "" {
		if err := c.Auth(smtp.PlainAuth("", n.User, n.Password, n.Host)); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}
	if err := c.Mail(n.From); err != nil {
		return fmt.Errorf("smtp from: %w", err)
	}
	if err := c.Rcpt(n.To); err != nil {
		return fmt.Errorf("smtp to: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := w.Write(Message(n.From, n.To, id, r, time.Now())); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return c.Quit()
}
