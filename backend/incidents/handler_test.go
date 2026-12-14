package incidents

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type memStore struct {
	mu   sync.Mutex
	rows []Stored
	fail bool
}

func (m *memStore) Insert(_ context.Context, r Response) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return 0, errors.New("down")
	}
	id := int64(len(m.rows) + 1)
	m.rows = append(m.rows, Stored{ID: id, CreatedAt: time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC), Response: r})
	return id, nil
}

func (m *memStore) CountSince(context.Context, time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.rows), nil
}

func (m *memStore) All(context.Context) ([]Stored, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Stored(nil), m.rows...), nil
}

func (m *memStore) Delete(_ context.Context, ids []int64, email string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	drop := map[int64]bool{}
	for _, id := range ids {
		drop[id] = true
	}
	var kept []Stored
	for _, r := range m.rows {
		if !drop[r.ID] && (email == "" || !strings.EqualFold(r.Email, email)) {
			kept = append(kept, r)
		}
	}
	n := int64(len(m.rows) - len(kept))
	m.rows = kept
	return n, nil
}

type fakeNotifier struct {
	subjects []string
	fail     bool
}

func (f *fakeNotifier) Notify(_ context.Context, id int64, r Response) error {
	f.subjects = append(f.subjects, Subject(id, r))
	if f.fail {
		return errors.New("smtp down")
	}
	return nil
}

func newServer() (*Server, *memStore, *fakeNotifier) {
	store, notifier := &memStore{}, &fakeNotifier{}
	return &Server{Store: store, Notifier: notifier, Origins: []string{"https://getruptura.dev", "https://preview.example"},
		ExportToken: "secret", RateLimit: 3, RateWindow: 10 * time.Minute, Now: time.Now}, store, notifier
}

func validForm() url.Values {
	return url.Values{
		"lang": {"fr"}, "ref": {"LinkedIn"}, "sector": {"bank"}, "country": {"FR"}, "platform": {"openshift", "onprem"},
		"clusters": {"6-20"}, "incident": {"etcd ran out of space overnight"}, "scope": {"cluster"},
		"discovered": {"customer"}, "detect_delay": {"30m-2h"}, "resolve_delay": {"2h-1d"},
		"warning_signs": {"yes"}, "warning_detail": {"db size growing for a week"},
	}
}

func post(s *Server, path string, form url.Values, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func TestSubmitStoresNotifiesAndRedirects(t *testing.T) {
	s, store, notifier := newServer()

	rec := post(s, "/responses", validForm(), map[string]string{"Origin": "https://getruptura.dev"})

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "https://getruptura.dev/incidents/merci/?ref=linkedin" {
		t.Fatalf("got %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if len(store.rows) != 1 || store.rows[0].Ref != "linkedin" || strings.Join(store.rows[0].Platforms, ",") != "onprem,openshift" {
		t.Fatalf("stored %+v", store.rows)
	}
	if len(notifier.subjects) != 1 || strings.HasPrefix(notifier.subjects[0], "[20 min call]") {
		t.Errorf("subjects %v", notifier.subjects)
	}
}

func TestSubmitJSONFromPreviewOrigin(t *testing.T) {
	s, _, _ := newServer()
	form := validForm()
	form.Set("lang", "en")
	form.Del("ref")

	rec := post(s, "/responses", form, map[string]string{"Origin": "https://preview.example", "Accept": "application/json"})

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"redirect":"https://preview.example/en/incidents/thanks/"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://preview.example" {
		t.Errorf("CORS header %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCallRequestLeadsTheSubject(t *testing.T) {
	s, _, notifier := newServer()
	form := validForm()
	form.Set("wants_call", "on")
	form.Set("email", "sre@example.org")

	post(s, "/responses", form, nil)

	if len(notifier.subjects) != 1 || !strings.HasPrefix(notifier.subjects[0], "[20 min call] ") {
		t.Errorf("subjects %v", notifier.subjects)
	}
}

func TestSubmitRejects(t *testing.T) {
	tests := []struct {
		name   string
		change func(url.Values)
		field  string
	}{
		{"missing incident", func(f url.Values) { f.Del("incident") }, "incident"},
		{"unknown sector", func(f url.Values) { f.Set("sector", "casino") }, "sector"},
		{"unknown country", func(f url.Values) { f.Set("country", "XX") }, "country"},
		{"no platform", func(f url.Values) { f.Del("platform") }, "platform"},
		{"unknown platform", func(f url.Values) { f["platform"] = []string{"nomad"} }, "platform"},
		{"email missing when results wanted", func(f url.Values) { f.Set("wants_results", "on") }, "email"},
		{"bad email", func(f url.Values) { f.Set("wants_call", "on"); f.Set("email", "nope") }, "email"},
		{"incident too long", func(f url.Values) { f.Set("incident", strings.Repeat("a", maxLongText+1)) }, "incident"},
		{"unknown language", func(f url.Values) { f.Set("lang", "de") }, "lang"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, store, _ := newServer()
			form := validForm()
			tt.change(form)

			rec := post(s, "/responses", form, map[string]string{"Accept": "application/json"})

			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"field":"`+tt.field+`"`) {
				t.Errorf("got %d %s", rec.Code, rec.Body)
			}
			if len(store.rows) != 0 {
				t.Errorf("invalid answer stored")
			}
		})
	}
}

func TestEmailDroppedWhenNothingTicked(t *testing.T) {
	r, errs := Parse(func() url.Values { f := validForm(); f.Set("email", "a@b.co"); return f }())
	if len(errs) != 0 || r.Email != "" {
		t.Errorf("email kept without consent: %q %v", r.Email, errs)
	}
}

func TestWarningDetailOnlyWithYes(t *testing.T) {
	f := validForm()
	f.Set("warning_signs", "no")
	r, _ := Parse(f)
	if r.WarningDetail != "" {
		t.Errorf("detail kept with no: %q", r.WarningDetail)
	}
}

func TestHoneypotIsAcceptedButNotStored(t *testing.T) {
	s, store, notifier := newServer()
	form := validForm()
	form.Set("website", "http://spam.example")

	rec := post(s, "/responses", form, nil)

	if rec.Code != http.StatusSeeOther || len(store.rows) != 0 || len(notifier.subjects) != 0 {
		t.Errorf("got %d, %d rows, %d mails", rec.Code, len(store.rows), len(notifier.subjects))
	}
}

func TestRateLimit(t *testing.T) {
	s, store, _ := newServer()
	for i := 0; i < s.RateLimit; i++ {
		post(s, "/responses", validForm(), nil)
	}

	rec := post(s, "/responses", validForm(), nil)

	if rec.Code != http.StatusTooManyRequests || len(store.rows) != s.RateLimit {
		t.Errorf("got %d with %d rows", rec.Code, len(store.rows))
	}
}

func TestNotifyFailureKeepsTheAnswer(t *testing.T) {
	s, store, notifier := newServer()
	notifier.fail = true

	rec := post(s, "/responses", validForm(), nil)

	if rec.Code != http.StatusSeeOther || len(store.rows) != 1 {
		t.Errorf("got %d with %d rows", rec.Code, len(store.rows))
	}
}

func TestStoreFailureIsReported(t *testing.T) {
	s, store, _ := newServer()
	store.fail = true

	rec := post(s, "/responses", validForm(), map[string]string{"Accept": "application/json"})

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("got %d", rec.Code)
	}
}

func TestExportCSV(t *testing.T) {
	s, _, _ := newServer()
	form := validForm()
	form.Set("incident", "=HYPERLINK(\"x\")")
	post(s, "/responses", form, nil)

	req := httptest.NewRequest(http.MethodGet, "/export.csv", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)

	rows, err := csv.NewReader(bytes.NewReader(rec.Body.Bytes())).ReadAll()
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %v err %v", rows, err)
	}
	if rows[0][2] != "lang" || rows[0][3] != "ref" || rows[1][2] != "fr" || rows[1][3] != "linkedin" {
		t.Errorf("lang/ref columns wrong: %v / %v", rows[0], rows[1])
	}
	if rows[1][8] != `'=HYPERLINK("x")` {
		t.Errorf("formula not neutralised: %q", rows[1][8])
	}
}

func TestAdminNeedsToken(t *testing.T) {
	s, _, _ := newServer()
	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/export.csv", nil),
		httptest.NewRequest(http.MethodPost, "/delete", strings.NewReader("ids=1")),
	} {
		req.Header.Set("Authorization", "Bearer wrong")
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: got %d", req.Method, req.URL.Path, rec.Code)
		}
	}
}

func TestDeleteByIDAndEmail(t *testing.T) {
	s, store, _ := newServer()
	post(s, "/responses", validForm(), nil)
	form := validForm()
	form.Set("wants_results", "on")
	form.Set("email", "Me@Example.org")
	post(s, "/responses", form, nil)

	rec := post(s, "/delete", url.Values{"email": {"me@example.org"}, "ids": {"1"}}, map[string]string{"Authorization": "Bearer secret"})

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"deleted":2`) || len(store.rows) != 0 {
		t.Errorf("got %d %s, %d rows left", rec.Code, rec.Body, len(store.rows))
	}
}

func TestPreflightAndUnknownPath(t *testing.T) {
	s, _, _ := newServer()
	req := httptest.NewRequest(http.MethodOptions, "/responses", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("preflight from unknown origin: %d %q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown path: %d", rec.Code)
	}
}
