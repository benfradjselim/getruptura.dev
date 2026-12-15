package incidents

import (
	"bufio"
	"context"
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

// fakeSMTP accepts one message without TLS or auth and returns its data.
func fakeSMTP(t *testing.T) (addr string, got <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	out := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		tp := textproto.NewConn(conn)
		tp.PrintfLine("220 fake")
		for {
			line, err := tp.ReadLine()
			if err != nil {
				return
			}
			switch cmd := strings.ToUpper(strings.Fields(line + " x")[0]); cmd {
			case "EHLO", "HELO":
				tp.PrintfLine("250 fake")
			case "DATA":
				tp.PrintfLine("354 go")
				data, _ := tp.ReadDotLines()
				out <- strings.Join(data, "\n")
				tp.PrintfLine("250 ok")
			case "QUIT":
				tp.PrintfLine("221 bye")
				return
			default:
				tp.PrintfLine("250 ok")
			}
		}
	}()
	return ln.Addr().String(), out
}

func TestSMTPNotifierSendsTheMail(t *testing.T) {
	addr, got := fakeSMTP(t)
	host, port, _ := net.SplitHostPort(addr)
	n := SMTPNotifier{Host: host, Port: port, From: "me@example.org", To: "contact@getruptura.dev", Insecure: true}
	r, _ := Parse(validForm())
	r.WantsCall, r.Email = true, "sre@example.org"
	r.Incident = "line one\n.line starting with a dot"

	if err := n.Notify(context.Background(), 7, r); err != nil {
		t.Fatal(err)
	}

	msg := <-got
	for _, want := range []string{"Subject: [20 min call] Incident survey #7 (fr, FR, ref linkedin)", "To: contact@getruptura.dev",
		"ACCEPTS A 20-MINUTE CALL: sre@example.org", ".line starting with a dot"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
}

func TestSMTPNotifierReportsDialErrors(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	host, port, _ := net.SplitHostPort(addr)
	r, _ := Parse(validForm())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := (SMTPNotifier{Host: host, Port: port, Insecure: true}).Notify(ctx, 1, r); err == nil || !strings.Contains(err.Error(), "dial") {
		t.Errorf("got %v", err)
	}
}

func TestMessageHeaders(t *testing.T) {
	r, _ := Parse(validForm())
	msg := string(Message("me@example.org", "contact@getruptura.dev", 3, r, time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC)))
	head, _, ok := strings.Cut(msg, "\r\n\r\n")
	if !ok || !strings.Contains(head, "Content-Type: text/plain; charset=utf-8") || strings.Contains(head, "etcd ran out") {
		t.Errorf("headers wrong or answer text in headers:\n%s", head)
	}
	r.Incident = "a\r\nb"
	if body := string(Message("f", "t", 3, r, time.Now())); strings.Contains(body, "\r\r\n") {
		t.Error("browser line breaks doubled")
	}
	if _, err := textproto.NewReader(bufio.NewReader(strings.NewReader(msg))).ReadMIMEHeader(); err != nil {
		t.Errorf("headers do not parse: %v", err)
	}
}

func TestLogNotifier(t *testing.T) {
	r, _ := Parse(validForm())
	if err := (LogNotifier{}).Notify(context.Background(), 1, r); err != nil {
		t.Error(err)
	}
}
