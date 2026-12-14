// Package incidents receives the answers to the incident survey of
// getruptura.dev/incidents, stores them in PostgreSQL in the EU, sends a
// notification e-mail and exports them as CSV. It keeps no cookie and never
// reads or stores the client address.
package incidents

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const maxBody = 64 << 10

// Server answers the survey endpoints.
type Server struct {
	Store    Store
	Notifier Notifier
	// Origins are the sites allowed to post; the first one is the default
	// target of the thank-you redirect.
	Origins     []string
	ExportToken string
	// RateLimit is the most responses accepted over RateWindow, all senders
	// together: no per-client key is kept.
	RateLimit  int
	RateWindow time.Duration
	Now        func() time.Time
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := s.allowedOrigin(r.Header.Get("Origin"))
	if origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	}
	switch {
	case r.Method == http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost && r.URL.Path == "/responses":
		s.submit(w, r, origin)
	case r.Method == http.MethodGet && r.URL.Path == "/export.csv":
		s.export(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/delete":
		s.delete(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) allowedOrigin(origin string) string {
	for _, o := range s.Origins {
		if origin == o {
			return o
		}
	}
	return ""
}

func (s *Server) submit(w http.ResponseWriter, r *http.Request, origin string) {
	wantsJSON := strings.Contains(r.Header.Get("Accept"), "application/json")
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseForm(); err != nil {
		s.fail(w, wantsJSON, http.StatusBadRequest, []FieldError{{"form", "could not read the form"}})
		return
	}
	if origin == "" && len(s.Origins) > 0 {
		origin = s.Origins[0]
	}
	if IsSpam(r.PostForm) {
		s.done(w, r, wantsJSON, thanksURL(origin, r.PostForm.Get("lang"), r.PostForm.Get("ref")))
		return
	}
	ctx := r.Context()
	n, err := s.Store.CountSince(ctx, s.Now().Add(-s.RateWindow))
	if err != nil {
		log.Printf("submit: %v", err)
		s.fail(w, wantsJSON, http.StatusInternalServerError, []FieldError{{"form", "server error, please try again later"}})
		return
	}
	if n >= s.RateLimit {
		s.fail(w, wantsJSON, http.StatusTooManyRequests, []FieldError{{"form", "too many answers right now, please try again in a few minutes"}})
		return
	}
	resp, errs := Parse(r.PostForm)
	if len(errs) > 0 {
		s.fail(w, wantsJSON, http.StatusBadRequest, errs)
		return
	}
	id, err := s.Store.Insert(ctx, resp)
	if err != nil {
		log.Printf("submit: %v", err)
		s.fail(w, wantsJSON, http.StatusInternalServerError, []FieldError{{"form", "server error, please try again later"}})
		return
	}
	// The answer is saved; a failed e-mail must not lose it or fail the form.
	notifyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	if err := s.Notifier.Notify(notifyCtx, id, resp); err != nil {
		log.Printf("notify response %d: %v", id, err)
	}
	s.done(w, r, wantsJSON, thanksURL(origin, resp.Lang, resp.Ref))
}

func thanksURL(origin, lang, ref string) string {
	path := "/en/incidents/thanks/"
	if lang == "fr" {
		path = "/incidents/merci/"
	}
	if refPattern.MatchString(ref) {
		path += "?ref=" + url.QueryEscape(ref)
	}
	return origin + path
}

func (s *Server) done(w http.ResponseWriter, r *http.Request, wantsJSON bool, next string) {
	if wantsJSON {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "redirect": next})
		return
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Server) fail(w http.ResponseWriter, wantsJSON bool, status int, errs []FieldError) {
	if wantsJSON {
		writeJSON(w, status, map[string]any{"ok": false, "errors": errs})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>Ruptura</title><p>The form could not be sent / Le formulaire n'a pas pu être envoyé:</p><ul>`)
	for _, e := range errs {
		fmt.Fprintf(w, "<li>%s: %s</li>", html.EscapeString(e.Field), html.EscapeString(e.Message))
	}
	fmt.Fprint(w, `</ul><p><a href="javascript:history.back()">Back / Retour</a></p>`)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func (s *Server) authorized(r *http.Request) bool {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	return s.ExportToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(s.ExportToken)) == 1
}

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	all, err := s.Store.All(r.Context())
	if err != nil {
		log.Printf("export: %v", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="incident-survey.csv"`)
	if err := WriteCSV(w, all); err != nil {
		log.Printf("export: %v", err)
	}
}

// delete removes test answers by id, or every answer of one e-mail when a
// participant asks for it.
func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	var ids []int64
	for _, v := range strings.FieldsFunc(r.PostForm.Get("ids"), func(c rune) bool { return c == ',' || c == ' ' }) {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			http.Error(w, "bad id "+v, http.StatusBadRequest)
			return
		}
		ids = append(ids, id)
	}
	email := strings.TrimSpace(r.PostForm.Get("email"))
	if len(ids) == 0 && email == "" {
		http.Error(w, "ids or email needed", http.StatusBadRequest)
		return
	}
	n, err := s.Store.Delete(r.Context(), ids, email)
	if err != nil {
		log.Printf("delete: %v", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"deleted": n})
}
