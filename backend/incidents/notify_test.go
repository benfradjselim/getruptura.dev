package incidents

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTEMNotifierSendsTheMail(t *testing.T) {
	var got map[string]any
	var token string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token = r.Header.Get("X-Auth-Token")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
	}))
	defer api.Close()
	n := TEMNotifier{SecretKey: "k", ProjectID: "p", From: "survey@getruptura.dev", To: "contact@getruptura.dev", URL: api.URL}
	r, _ := Parse(validForm())
	r.WantsCall, r.Email = true, "sre@example.org"

	if err := n.Notify(context.Background(), 7, r); err != nil {
		t.Fatal(err)
	}

	if token != "k" || got["project_id"] != "p" || !strings.HasPrefix(got["subject"].(string), "[20 min call] Incident survey #7") {
		t.Errorf("token %q, payload %v", token, got)
	}
	if body := got["text"].(string); !strings.HasPrefix(body, "ACCEPTS A 20-MINUTE CALL: sre@example.org") || !strings.Contains(body, "etcd ran out of space") {
		t.Errorf("body %q", body)
	}
}

func TestTEMNotifierReportsAPIErrors(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "domain not verified", http.StatusForbidden)
	}))
	defer api.Close()
	r, _ := Parse(validForm())

	err := TEMNotifier{URL: api.URL}.Notify(context.Background(), 1, r)

	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("got %v", err)
	}
}
