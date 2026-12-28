package main

import (
	"fmt"
	"reflect"
	"testing"
)

// The real 2025 playoff field and results (ESPN).
var field2025 = playoffField{
	"AFC": {{1, "Denver Broncos"}, {2, "New England Patriots"}, {3, "Jacksonville Jaguars"}, {4, "Pittsburgh Steelers"},
		{5, "Houston Texans"}, {6, "Buffalo Bills"}, {7, "Los Angeles Chargers"}},
	"NFC": {{1, "Seattle Seahawks"}, {2, "Chicago Bears"}, {3, "Philadelphia Eagles"}, {4, "Carolina Panthers"},
		{5, "Los Angeles Rams"}, {6, "San Francisco 49ers"}, {7, "Green Bay Packers"}},
}

func actual2025() map[string][]string {
	return map[string][]string{
		"wildcard":   {"Los Angeles Rams", "Chicago Bears", "Buffalo Bills", "San Francisco 49ers", "New England Patriots", "Houston Texans"},
		"divisional": {"Denver Broncos", "Seattle Seahawks", "New England Patriots", "Los Angeles Rams"},
		"conference": {"New England Patriots", "Seattle Seahawks"},
		"superbowl":  {"Seattle Seahawks"},
	}
}

func copyRounds(m map[string][]string) map[string][]string {
	out := map[string][]string{}
	for k, v := range m {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func TestValidateBracketAcceptsTheRealBracket(t *testing.T) {
	if err := validateBracket(field2025, actual2025()); err != nil {
		t.Fatal(err)
	}
	// A different but consistent bracket: all chalk (higher seeds win).
	chalk := map[string][]string{
		"wildcard":   {"New England Patriots", "Jacksonville Jaguars", "Pittsburgh Steelers", "Chicago Bears", "Philadelphia Eagles", "Carolina Panthers"},
		"divisional": {"Denver Broncos", "New England Patriots", "Seattle Seahawks", "Chicago Bears"},
		"conference": {"Denver Broncos", "Seattle Seahawks"},
		"superbowl":  {"Denver Broncos"},
	}
	if err := validateBracket(field2025, chalk); err != nil {
		t.Fatalf("chalk bracket rejected: %v", err)
	}
}

func TestValidateBracketRejectsInconsistentPicks(t *testing.T) {
	cases := map[string]func(r map[string][]string){
		"both teams of one wild card game": func(r map[string][]string) { r["wildcard"][4] = "Los Angeles Chargers" }, // NE and LAC
		"divisional winner already eliminated": func(r map[string][]string) {
			// user picked Buffalo to win the wild card, so Jacksonville can't play in round two
			r["divisional"][0] = "Jacksonville Jaguars"
		},
		"conference champ not a finalist":  func(r map[string][]string) { r["conference"][0] = "Denver Broncos" }, // NE vs HOU finalists... DEN is not one? DEN is a finalist, see below
		"super bowl winner not a champion": func(r map[string][]string) { r["superbowl"][0] = "Denver Broncos" },
		"too few wild card picks":          func(r map[string][]string) { r["wildcard"] = r["wildcard"][:5] },
		"team from outside the field":      func(r map[string][]string) { r["wildcard"][0] = "Dallas Cowboys" },
		"duplicate pick":                   func(r map[string][]string) { r["wildcard"][1] = r["wildcard"][0] },
	}
	// "conference champ not a finalist" needs a team that is really out: use a wild card loser.
	cases["conference champ not a finalist"] = func(r map[string][]string) { r["conference"][0] = "Jacksonville Jaguars" }

	for name, mutate := range cases {
		r := copyRounds(actual2025())
		mutate(r)
		if err := validateBracket(field2025, r); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if err := validateBracket(field2025, nil); err == nil {
		t.Error("empty picks accepted")
	}
}

func TestScorePlayoffs(t *testing.T) {
	results := &PlayoffResults{Year: "2025", Rounds: actual2025()}
	perfect := PlayoffPicks{Rounds: actual2025()}
	if got := scorePlayoffs(perfect, results); got != 6*1+4*2+2*4+8 {
		t.Fatalf("perfect bracket scored %d", got)
	}
	// Right Super Bowl winner, wrong everything else that can be wrong in a consistent bracket
	chalk := PlayoffPicks{Rounds: map[string][]string{
		"wildcard":   {"New England Patriots", "Jacksonville Jaguars", "Pittsburgh Steelers", "Chicago Bears", "Philadelphia Eagles", "Carolina Panthers"},
		"divisional": {"Denver Broncos", "New England Patriots", "Seattle Seahawks", "Chicago Bears"},
		"conference": {"Denver Broncos", "Seattle Seahawks"},
		"superbowl":  {"Seattle Seahawks"},
	}}
	// wildcard: NE, CHI correct (2) ; divisional: DEN, NE, SEA correct (6) ; conference: SEA (4) ; superbowl: SEA (8)
	if got := scorePlayoffs(chalk, results); got != 2+6+4+8 {
		t.Fatalf("chalk bracket scored %d", got)
	}
	if scorePlayoffs(perfect, nil) != 0 {
		t.Fatal("no results yet should score 0")
	}
}

func TestAddPlayoffScoresReordersLeaderboard(t *testing.T) {
	board := []LeaderBoard{
		{Id: "a", Name: "A", RegularScore: 20, Score: 20},
		{Id: "b", Name: "B", RegularScore: 10, Score: 10},
	}
	results := &PlayoffResults{Rounds: actual2025()}
	got := addPlayoffScores(board, []PlayoffPicks{{UserID: "b", Rounds: actual2025()}}, results)
	if got[0].Id != "b" || got[0].Score != 40 || got[0].PlayoffScore != 30 || got[1].Score != 20 {
		t.Fatalf("unexpected leaderboard: %+v", got)
	}
}

func standings2025(games int) []TeamData {
	var teams []TeamData
	confs := map[string][]seedTeam{"AFC": field2025["AFC"], "NFC": field2025["NFC"]}
	n := 0
	for conf, seeds := range confs {
		for _, s := range seeds {
			teams = append(teams, TeamData{Team: s.Team, Division: conf + " East", PlayoffSeed: s.Seed, Wins: games, Losses: 0})
			n++
		}
		for i := 0; i < 9; i++ {
			teams = append(teams, TeamData{Team: fmt.Sprintf("%s filler %d", conf, i), Division: conf + " West", Wins: 0, Losses: games})
		}
	}
	return teams
}

func TestBuildPlayoffField(t *testing.T) {
	f, ready := buildPlayoffField(standings2025(17))
	if !ready || !reflect.DeepEqual(f, field2025) {
		t.Fatalf("complete season should be ready and match: %v %v", ready, f)
	}
	if _, ready := buildPlayoffField(standings2025(15)); ready {
		t.Fatal("a season still in progress must not be ready (seeds are projections)")
	}
	if _, ready := buildPlayoffField(standings2025(17)[:30]); ready {
		t.Fatal("incomplete standings must not be ready")
	}
	broken := standings2025(17)
	broken[0].PlayoffSeed = 0 // drop one seed
	if _, ready := buildPlayoffField(broken); ready {
		t.Fatal("a conference without seeds 1-7 must not be ready")
	}
}
