package incidents

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Choice values are stable codes; the pages show the labels in each language.
var (
	sectors      = set("bank", "insurance", "telco", "public", "industry", "retail", "software", "other")
	platforms    = set("openshift", "managed", "onprem", "other")
	clusterSizes = set("1-5", "6-20", "21-100", "100+")
	scopes       = set("pod", "node", "namespace", "cluster", "multicluster", "unknown")
	discoveries  = set("monitoring", "internal-user", "customer", "chance", "other")
	detectDelays = set("lt5m", "5-30m", "30m-2h", "gt2h", "unknown")
	fixDelays    = set("lt30m", "30m-2h", "2h-1d", "gt1d")
	warnings     = set("yes", "no", "unknown")
	langs        = set("fr", "en")

	refPattern   = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

const (
	maxLongText  = 4000
	maxShortText = 1000
	maxEmail     = 254
)

// Response is one validated answer to the survey.
type Response struct {
	Lang          string
	Ref           string
	Sector        string
	Country       string
	Platforms     []string
	Clusters      string
	Incident      string
	Scope         string
	Discovered    string
	DetectDelay   string
	ResolveDelay  string
	Resolution    string
	WarningSigns  string
	WarningDetail string
	Helped        string
	WantsResults  bool
	WantsCall     bool
	Email         string
}

// FieldError names a field and what is wrong with it.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func set(values ...string) map[string]bool {
	m := make(map[string]bool, len(values))
	for _, v := range values {
		m[v] = true
	}
	return m
}

// IsSpam reports whether the hidden trap field was filled, which only bots do.
func IsSpam(form url.Values) bool {
	return strings.TrimSpace(form.Get("website")) != ""
}

// Parse validates a submitted form. It returns the response, or the list of
// problems found; nothing outside the known fields is kept.
func Parse(form url.Values) (Response, []FieldError) {
	var errs []FieldError
	choice := func(field string, allowed map[string]bool, required bool) string {
		v := strings.TrimSpace(form.Get(field))
		switch {
		case v == "" && required:
			errs = append(errs, FieldError{field, "required"})
		case v != "" && !allowed[v]:
			errs = append(errs, FieldError{field, "not an allowed value"})
			v = ""
		}
		return v
	}
	text := func(field string, max int, required bool) string {
		v := strings.TrimSpace(form.Get(field))
		switch {
		case v == "" && required:
			errs = append(errs, FieldError{field, "required"})
		case len([]rune(v)) > max:
			errs = append(errs, FieldError{field, "too long"})
			v = ""
		}
		return v
	}
	checked := func(field string) bool { return form.Get(field) == "on" || form.Get(field) == "true" }

	r := Response{
		Lang:         choice("lang", langs, true),
		Sector:       choice("sector", sectors, true),
		Country:      choice("country", countries, true),
		Platforms:    parsePlatforms(form["platform"], &errs),
		Clusters:     choice("clusters", clusterSizes, true),
		Incident:     text("incident", maxLongText, true),
		Scope:        choice("scope", scopes, true),
		Discovered:   choice("discovered", discoveries, true),
		DetectDelay:  choice("detect_delay", detectDelays, true),
		ResolveDelay: choice("resolve_delay", fixDelays, true),
		Resolution:   text("resolution", maxLongText, false),
		WarningSigns: choice("warning_signs", warnings, false),
		Helped:       text("helped", maxLongText, false),
		WantsResults: checked("wants_results"),
		WantsCall:    checked("wants_call"),
	}
	if r.WarningSigns == "yes" {
		r.WarningDetail = text("warning_detail", maxShortText, false)
	}
	if ref := strings.ToLower(strings.TrimSpace(form.Get("ref"))); refPattern.MatchString(ref) {
		r.Ref = ref
	}
	if r.WantsResults || r.WantsCall {
		email := strings.TrimSpace(form.Get("email"))
		if len(email) > maxEmail || !emailPattern.MatchString(email) {
			errs = append(errs, FieldError{"email", "a valid e-mail is needed for what you ticked"})
		} else {
			r.Email = email
		}
	}
	return r, errs
}

func parsePlatforms(values []string, errs *[]FieldError) []string {
	seen := map[string]bool{}
	for _, v := range values {
		if !platforms[v] {
			*errs = append(*errs, FieldError{"platform", "not an allowed value"})
			return nil
		}
		seen[v] = true
	}
	if len(seen) == 0 {
		*errs = append(*errs, FieldError{"platform", "required"})
		return nil
	}
	out := make([]string, 0, len(seen))
	for v := range seen {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
