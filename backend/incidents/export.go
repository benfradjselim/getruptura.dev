package incidents

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"time"
)

var csvHeader = []string{"id", "created_at", "lang", "ref", "sector", "country", "platforms", "clusters", "incident", "scope",
	"discovered", "detect_delay", "resolve_delay", "resolution", "warning_signs", "warning_detail", "helped",
	"wants_results", "wants_call", "email"}

// WriteCSV writes every response, one row each, with the language and ref
// columns. Cells a spreadsheet would read as a formula are quoted with a
// leading apostrophe.
func WriteCSV(w io.Writer, responses []Stored) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeader); err != nil {
		return fmt.Errorf("write csv header: %w", err)
	}
	for _, s := range responses {
		row := []string{fmt.Sprint(s.ID), s.CreatedAt.UTC().Format(time.RFC3339), s.Lang, s.Ref, s.Sector, s.Country,
			strings.Join(s.Platforms, ";"), s.Clusters, s.Incident, s.Scope, s.Discovered, s.DetectDelay, s.ResolveDelay,
			s.Resolution, s.WarningSigns, s.WarningDetail, s.Helped, fmt.Sprint(s.WantsResults), fmt.Sprint(s.WantsCall), s.Email}
		for i, cell := range row {
			row[i] = safeCell(cell)
		}
		if err := cw.Write(row); err != nil {
			return fmt.Errorf("write csv row %d: %w", s.ID, err)
		}
	}
	cw.Flush()
	return cw.Error()
}

func safeCell(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}
