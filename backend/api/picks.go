package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/julienschmidt/httprouter"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"net/http"
	"sort"
	"strings"
	"time"
)

func (app *application) picksCollection() *mongo.Collection {
	return app.dbClient.Database("NFL-Pickems").Collection("UserPicks")
}

// userYearFilter matches a user's picks for a season, including documents written before
// picks got their own composite _id (those use the user id as _id).
func userYearFilter(userID, year string) bson.D {
	return bson.D{
		{Key: "year", Value: year},
		{Key: "$or", Value: bson.A{
			bson.D{{Key: "userId", Value: userID}},
			bson.D{{Key: "_id", Value: userID}},
		}},
	}
}

func (app *application) lockinPicks(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	user := app.requireUser(w, r)
	if user == nil {
		return
	}

	year := ps.ByName("year")
	if st := app.lockinState(year, time.Now()); !st.Open {
		writeError(w, http.StatusForbidden, fmt.Sprintf("Picks for the %s season closed on %s.", year, st.Deadline.Format("Jan 2, 2006 15:04 MST")))
		return
	}
	var inputPicks []UserGuess
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&inputPicks); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid picks.")
		return
	}
	if len(inputPicks) != 32 {
		writeError(w, http.StatusBadRequest, "You need to pick all 32 teams.")
		return
	}

	collection := app.picksCollection()

	//confirm there are no picks for that year
	count, err := collection.CountDocuments(context.TODO(), userYearFilter(user.Id, year))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Could not check your existing picks.")
		return
	}
	if count > 0 {
		writeError(w, http.StatusBadRequest, "You already locked in your picks for this year!")
		return
	}

	userPicks := UserPicks{
		Id:     user.Id + ":" + year,
		UserID: user.Id,
		Year:   year,
		Picks:  inputPicks,
	}
	res, err := collection.InsertOne(context.TODO(), userPicks)
	if mongo.IsDuplicateKeyError(err) {
		writeError(w, http.StatusBadRequest, "You already locked in your picks for this year!")
		return
	}
	if err != nil {
		app.logger.Printf("lockin picks: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not save your picks. Please try again.")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (app *application) getPicks(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	user := app.requireUser(w, r)
	if user == nil {
		return
	}

	var data []UserPicks
	cursor, err := app.picksCollection().Find(context.TODO(), userYearFilter(user.Id, ps.ByName("year")))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Could not load your picks.")
		return
	}
	if err = cursor.All(context.TODO(), &data); err != nil {
		writeError(w, http.StatusInternalServerError, "Could not load your picks.")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusNotFound, "data not found")
		return
	}
	writeJSON(w, http.StatusOK, data[0])
}

func (app *application) picksStandings(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	var userPicks []UserPicks
	var userProfile []UserProfile
	var seasonStandings []SeasonStandings
	year := ps.ByName("year")
	filter := bson.D{}

	collection := app.dbClient.Database("NFL-Pickems").Collection("UserProfile")
	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Bruh Error"})
		return
	}
	if err = cursor.All(context.TODO(), &userProfile); err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Bruh Error"})
		return
	}

	filterByYear := bson.D{{"year", year}}

	collectionTwo := app.dbClient.Database("NFL-Pickems").Collection("UserPicks")
	cursorTwo, errTwo := collectionTwo.Find(context.TODO(), filterByYear)
	if errTwo != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Bruh Error"})
		return
	}
	if errTwo = cursorTwo.All(context.TODO(), &userPicks); errTwo != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Bruh Error"})
		return
	}

	collectionThree := app.dbClient.Database("NFL-Pickems").Collection("Season Standings")
	cursorThree, errThree := collectionThree.Find(context.TODO(), filterByYear)
	if errThree != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Bruh Error"})
		return
	}
	if errThree = cursorThree.All(context.TODO(), &seasonStandings); errThree != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Bruh Error"})
		return
	}

	if len(seasonStandings) == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "no standings for that year"})
		return
	}
	output := app.calcLeaderBoard(userPicks, userProfile, seasonStandings[0])

	// Add playoff bracket points (none until a user has locked in a bracket).
	var playoffPicks []PlayoffPicks
	if cur, err := app.dbClient.Database("NFL-Pickems").Collection("PlayoffPicks").Find(context.TODO(), filterByYear); err == nil {
		cur.All(context.TODO(), &playoffPicks)
	}
	results, _ := app.loadPlayoffResults(context.TODO(), year)
	output = addPlayoffScores(output, playoffPicks, results)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(output)

}

func (app *application) calcLeaderBoard(userPicks []UserPicks, userProfiles []UserProfile, seasonStandings SeasonStandings) []LeaderBoard {

	var output []LeaderBoard

	for _, user := range userProfiles {
		score := 0

		// Find the user's picks
		for _, picks := range userPicks {
			if picks.owner() == user.Id { // Match user ID to their picks
				// Compare each pick with the actual standings
				for _, pick := range picks.Picks {
					for _, team := range seasonStandings.Teams {
						// Normalize and compare team name, division, and ranking
						if (strings.ToLower(strings.TrimSpace(team.Team)) == strings.ToLower(strings.TrimSpace(pick.Team))) && pick.DivisionRank == team.DivisionRank {
							score += 1
						}

					}
				}
			}
		}

		// Create leaderboard entry
		entry := LeaderBoard{
			Id:           user.Id,
			Name:         user.Name,
			Picture:      user.ProfilePic,
			Score:        score,
			RegularScore: score,
		}

		// Append to output slice
		output = append(output, entry)
	}
	sort.Slice(output, func(i, j int) bool {
		return output[i].Score > output[j].Score // Highest scores first
	})
	return output

}
