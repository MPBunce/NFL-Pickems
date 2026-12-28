package main

import (
	"testing"
	"time"
)

func TestParseDeadlines(t *testing.T) {
	got, err := parseDeadlines("2026=2026-09-10T20:20:00-04:00, 2027=2027-09-09T00:20:00Z")
	if err != nil || len(got) != 2 {
		t.Fatalf("%v %v", err, got)
	}
	if !got["2026"].Equal(time.Date(2026, 9, 11, 0, 20, 0, 0, time.UTC)) {
		t.Fatalf("offset not honoured: %v", got["2026"])
	}
	if m, err := parseDeadlines(""); err != nil || len(m) != 0 {
		t.Fatalf("empty spec should mean no deadlines: %v %v", m, err)
	}
	for _, bad := range []string{"2026", "2026=", "=2026-09-10T00:00:00Z", "2026=tomorrow", "2026=2026-09-10"} {
		if _, err := parseDeadlines(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestLockinStateAndEnforcement(t *testing.T) {
	app := testApp(newMemStore())
	now := time.Now()
	app.deadlines = map[string]time.Time{
		"2020": now.Add(-time.Hour),
		"2099": now.Add(time.Hour),
	}
	h := app.routes()

	if st := app.lockinState("2020", now); st.Open || st.Deadline == nil {
		t.Fatalf("past deadline should be closed: %+v", st)
	}
	if st := app.lockinState("2099", now); !st.Open {
		t.Fatalf("future deadline should be open: %+v", st)
	}
	if st := app.lockinState("2031", now); !st.Open || st.Deadline != nil {
		t.Fatalf("no deadline configured should be open: %+v", st)
	}

	rec, out := call(t, h, "GET", "/v1/lockin/status/2020", "", nil)
	if rec.Code != 200 || out["open"] != false || out["deadline"] == nil {
		t.Fatalf("status endpoint: %d %v", rec.Code, out)
	}

	// A closed season rejects lock-in with 403 before touching the database
	// (the test app has no database client, so reaching it would panic).
	_, reg := call(t, h, "POST", "/v1/auth/register", "", map[string]string{"email": "d@example.com", "password": "deadline pw 1"})
	token, _ := reg["token"].(string)
	rec, out = call(t, h, "POST", "/v1/lockin/picks/2020", token, []any{})
	if rec.Code != 403 {
		t.Fatalf("expected 403 after the deadline, got %d %v", rec.Code, out)
	}
	if rec, _ = call(t, h, "POST", "/v1/lockin/picks/2020", "", []any{}); rec.Code != 401 {
		t.Fatalf("anonymous should still be 401, got %d", rec.Code)
	}
}
