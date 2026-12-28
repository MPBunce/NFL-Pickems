package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// Playoff picks are a bracket: the user picks the winner of every game, round by round, with each
// round's games determined by their own earlier picks (NFL reseeding: the 1 seed plays the lowest
// remaining seed). They score points for every team they correctly picked to win in a round,
// regardless of which path got it there.

const regularSeasonGames = 17

var playoffRounds = []string{"wildcard", "divisional", "conference", "superbowl"}

// playoffRoundSize is how many winners a complete bracket has per round (both conferences).
var playoffRoundSize = map[string]int{"wildcard": 6, "divisional": 4, "conference": 2, "superbowl": 1}

// playoffRoundPoints is what each correctly picked winner is worth; later rounds are worth more.
var playoffRoundPoints = map[string]int{"wildcard": 1, "divisional": 2, "conference": 4, "superbowl": 8}

type seedTeam struct {
	Seed int    `json:"seed"`
	Team string `json:"team"`
}

// playoffField holds each conference's seeds 1-7, ordered by seed.
type playoffField map[string][]seedTeam

type PlayoffPicks struct {
	Id     string              `json:"id" bson:"_id,omitempty"`
	UserID string              `json:"-" bson:"userId"`
	Year   string              `json:"year" bson:"year"`
	Rounds map[string][]string `json:"rounds" bson:"rounds"`
}

type PlayoffResults struct {
	Year   string              `json:"year" bson:"year"`
	Rounds map[string][]string `json:"rounds" bson:"rounds"`
}

// buildPlayoffField derives the playoff field from stored standings. It is only "ready" once every
// team has played a full regular season and each conference has exactly seeds 1 to 7, because
// before that the stored seeds are projections.
func buildPlayoffField(teams []TeamData) (playoffField, bool) {
	if len(teams) != 32 {
		return nil, false
	}
	field := playoffField{"AFC": nil, "NFC": nil}
	for _, t := range teams {
		if t.Wins+t.Losses+t.Ties != regularSeasonGames {
			return nil, false
		}
		conf, _, _ := strings.Cut(strings.TrimSpace(t.Division), " ")
		if _, ok := field[conf]; !ok {
			return nil, false
		}
		if t.PlayoffSeed >= 1 && t.PlayoffSeed <= 7 {
			field[conf] = append(field[conf], seedTeam{Seed: t.PlayoffSeed, Team: t.Team})
		}
	}
	for conf, seeds := range field {
		sort.Slice(seeds, func(i, j int) bool { return seeds[i].Seed < seeds[j].Seed })
		if len(seeds) != 7 {
			return nil, false
		}
		for i, s := range seeds {
			if s.Seed != i+1 {
				return nil, false
			}
		}
		field[conf] = seeds
	}
	return field, true
}

// exactlyOne returns which of a or b appears in picked, requiring that exactly one does.
func exactlyOne(picked []string, a, b string) (string, error) {
	var found []string
	for _, p := range picked {
		if p == a || p == b {
			found = append(found, p)
		}
	}
	if len(found) != 1 {
		return "", fmt.Errorf("pick exactly one winner of %s vs %s", a, b)
	}
	return found[0], nil
}

// validateBracket checks that rounds describes one complete, internally consistent bracket for field.
func validateBracket(field playoffField, rounds map[string][]string) error {
	for _, r := range playoffRounds {
		if len(rounds[r]) != playoffRoundSize[r] {
			return fmt.Errorf("the %s round needs %d picks", r, playoffRoundSize[r])
		}
	}
	var champions []string
	for _, conf := range []string{"AFC", "NFC"} {
		seeds := field[conf]
		seedOf := map[string]int{}
		for _, s := range seeds {
			seedOf[s.Team] = s.Seed
		}
		teamAt := func(seed int) string { return seeds[seed-1].Team }
		only := func(round string) []string {
			var out []string
			for _, t := range rounds[round] {
				if _, ok := seedOf[t]; ok {
					out = append(out, t)
				}
			}
			return out
		}

		wc := only("wildcard")
		if len(wc) != 3 {
			return fmt.Errorf("pick three wild card winners in the %s", conf)
		}
		alive := []string{teamAt(1)}
		for _, pair := range [][2]int{{2, 7}, {3, 6}, {4, 5}} {
			w, err := exactlyOne(wc, teamAt(pair[0]), teamAt(pair[1]))
			if err != nil {
				return err
			}
			alive = append(alive, w)
		}
		sort.Slice(alive, func(i, j int) bool { return seedOf[alive[i]] < seedOf[alive[j]] })

		div := only("divisional")
		if len(div) != 2 {
			return fmt.Errorf("pick two divisional winners in the %s", conf)
		}
		var finalists []string
		for _, pair := range [][2]string{{alive[0], alive[3]}, {alive[1], alive[2]}} {
			w, err := exactlyOne(div, pair[0], pair[1])
			if err != nil {
				return err
			}
			finalists = append(finalists, w)
		}

		cf := only("conference")
		if len(cf) != 1 {
			return fmt.Errorf("pick one %s champion", conf)
		}
		champ, err := exactlyOne(cf, finalists[0], finalists[1])
		if err != nil {
			return err
		}
		champions = append(champions, champ)
	}

	if _, err := exactlyOne(rounds["superbowl"], champions[0], champions[1]); err != nil {
		return errors.New("pick the Super Bowl winner from your two conference champions")
	}
	return nil
}

// scorePlayoffs counts, per round, the picked winners that really won, weighted by round.
func scorePlayoffs(p PlayoffPicks, results *PlayoffResults) int {
	if results == nil {
		return 0
	}
	score := 0
	for _, round := range playoffRounds {
		actual := map[string]bool{}
		for _, t := range results.Rounds[round] {
			actual[t] = true
		}
		for _, t := range p.Rounds[round] {
			if actual[t] {
				score += playoffRoundPoints[round]
			}
		}
	}
	return score
}

// addPlayoffScores adds each user's playoff points to the leaderboard and re-sorts it.
func addPlayoffScores(board []LeaderBoard, picks []PlayoffPicks, results *PlayoffResults) []LeaderBoard {
	byUser := map[string]int{}
	for _, p := range picks {
		byUser[p.UserID] = scorePlayoffs(p, results)
	}
	for i := range board {
		board[i].PlayoffScore = byUser[board[i].Id]
		board[i].Score = board[i].RegularScore + board[i].PlayoffScore
	}
	sort.SliceStable(board, func(i, j int) bool { return board[i].Score > board[j].Score })
	return board
}

func playoffDeadlineKey(year string) string { return "playoffs-" + year }

func (app *application) playoffPicksFilter(userID, year string) bson.D {
	return bson.D{{Key: "_id", Value: userID + ":playoffs:" + year}}
}

func (app *application) loadPlayoffResults(ctx context.Context, year string) (*PlayoffResults, error) {
	var res PlayoffResults
	err := app.dbClient.Database("NFL-Pickems").Collection("Playoff Results").FindOne(ctx, bson.D{{Key: "year", Value: year}}).Decode(&res)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (app *application) loadPlayoffField(ctx context.Context, year string) (playoffField, bool, error) {
	var doc SeasonStandings
	err := app.dbClient.Database("NFL-Pickems").Collection("Season Standings").FindOne(ctx, bson.D{{Key: "year", Value: year}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	field, ready := buildPlayoffField(doc.Teams)
	return field, ready, nil
}

// playoffBracket is public: the playoff field (once final), actual results so far and the deadline.
func (app *application) playoffBracket(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	year := ps.ByName("year")
	field, ready, err := app.loadPlayoffField(r.Context(), year)
	if err != nil {
		app.logger.Printf("playoff field: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not load the playoff field.")
		return
	}
	results, err := app.loadPlayoffResults(r.Context(), year)
	if err != nil {
		app.logger.Printf("playoff results: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not load playoff results.")
		return
	}
	st := app.lockinState(playoffDeadlineKey(year), time.Now())
	out := map[string]any{
		"year":     year,
		"ready":    ready,
		"deadline": st.Deadline,
		"open":     st.Open,
		"points":   playoffRoundPoints,
	}
	if ready {
		out["field"] = field
	}
	if results != nil {
		out["results"] = results.Rounds
	}
	writeJSON(w, http.StatusOK, out)
}

func (app *application) getPlayoffPicks(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	user := app.requireUser(w, r)
	if user == nil {
		return
	}
	year := ps.ByName("year")
	var picks PlayoffPicks
	err := app.dbClient.Database("NFL-Pickems").Collection("PlayoffPicks").FindOne(r.Context(), app.playoffPicksFilter(user.Id, year)).Decode(&picks)
	if errors.Is(err, mongo.ErrNoDocuments) {
		writeError(w, http.StatusNotFound, "no playoff picks")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Could not load your playoff picks.")
		return
	}
	results, _ := app.loadPlayoffResults(r.Context(), year)
	writeJSON(w, http.StatusOK, map[string]any{
		"year":   picks.Year,
		"rounds": picks.Rounds,
		"score":  scorePlayoffs(picks, results),
	})
}

func (app *application) lockinPlayoffPicks(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	user := app.requireUser(w, r)
	if user == nil {
		return
	}
	year := ps.ByName("year")
	if st := app.lockinState(playoffDeadlineKey(year), time.Now()); !st.Open {
		writeError(w, http.StatusForbidden, fmt.Sprintf("Playoff picks for %s closed on %s.", year, st.Deadline.Format("Jan 2, 2006 15:04 MST")))
		return
	}

	var body struct {
		Rounds map[string][]string `json:"rounds"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	field, ready, err := app.loadPlayoffField(r.Context(), year)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Could not load the playoff field.")
		return
	}
	if !ready {
		writeError(w, http.StatusConflict, "The playoff field isn't set yet. Check back after the regular season ends.")
		return
	}
	if err := validateBracket(field, body.Rounds); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid bracket: "+err.Error()+".")
		return
	}

	doc := PlayoffPicks{Id: user.Id + ":playoffs:" + year, UserID: user.Id, Year: year, Rounds: body.Rounds}
	_, err = app.dbClient.Database("NFL-Pickems").Collection("PlayoffPicks").InsertOne(r.Context(), doc)
	if mongo.IsDuplicateKeyError(err) {
		writeError(w, http.StatusBadRequest, "You already locked in your playoff picks for this year!")
		return
	}
	if err != nil {
		app.logger.Printf("lockin playoff picks: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not save your picks. Please try again.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"year": year, "rounds": doc.Rounds})
}
