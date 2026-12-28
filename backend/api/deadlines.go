package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
)

// parseDeadlines reads LOCKIN_DEADLINES: comma separated "<year>=<RFC 3339 time>" pairs, for example
//
//	2026=2026-09-10T20:20:00-04:00,2027=2027-09-09T20:20:00-04:00
//
// A season with no entry has no deadline. Malformed input is an error so a typo can't silently
// leave a season open.
func parseDeadlines(spec string) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	for _, pair := range strings.Split(spec, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		year, value, ok := strings.Cut(pair, "=")
		year, value = strings.TrimSpace(year), strings.TrimSpace(value)
		if !ok || year == "" || value == "" {
			return nil, fmt.Errorf("bad LOCKIN_DEADLINES entry %q (want <year>=<RFC 3339 time>)", pair)
		}
		t, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return nil, fmt.Errorf("bad LOCKIN_DEADLINES time for %s: %w", year, err)
		}
		out[year] = t.UTC()
	}
	return out, nil
}

type lockinStatus struct {
	Year     string     `json:"year"`
	Deadline *time.Time `json:"deadline"` // null when the season has no deadline
	Open     bool       `json:"open"`
}

func (app *application) lockinState(year string, now time.Time) lockinStatus {
	st := lockinStatus{Year: year, Open: true}
	if d, ok := app.deadlines[year]; ok {
		st.Deadline = &d
		st.Open = now.Before(d)
	}
	return st
}

// lockinStatusHandler tells the frontend whether picks are still open for a season.
func (app *application) lockinStatusHandler(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	writeJSON(w, http.StatusOK, app.lockinState(ps.ByName("year"), time.Now()))
}
