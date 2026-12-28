package main

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SeasonStandings struct {
	ID    primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Year  string             `json:"year" bson:"year"`
	Teams []TeamData         `json:"teams" bson:"teams"`
}

type TeamData struct {
	Team         string `json:"team" bson:"team"`
	Wins         int    `json:"wins" bson:"wins"`
	Losses       int    `json:"losses" bson:"losses"`
	Ties         int    `json:"ties" bson:"ties"`
	Division     string `json:"division" bson:"division"`
	DivisionRank int    `json:"division_rank" bson:"division_rank"`
	PlayoffSeed  int    `json:"playoff_seed" bson:"playoff_seed"`
	Year         string `json:"year" bson:"year"`
}

type UserProfile struct {
	Id            string `json:"id" bson:"_id,omitempty"`
	Email         string `json:"email" bson:"email"`
	Name          string `json:"name" bson:"name"`
	ProfilePic    string `json:"picture" bson:"profilePic"`
	GoogleSub     string `json:"-" bson:"googleSub,omitempty"`
	PasswordHash  string `json:"-" bson:"passwordHash,omitempty"`
	EmailVerified bool   `json:"emailVerified" bson:"emailVerified"`
}

// publicUser is what the API returns about an account; it never includes the password hash.
type publicUser struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Name         string `json:"name"`
	Picture      string `json:"picture"`
	HasPassword  bool   `json:"hasPassword"`
	GoogleLinked bool   `json:"googleLinked"`
}

// UserPicks documents created before multi-year support use the user id as _id, which only
// allows one season per user. New documents use "<userId>:<year>" and record the owner in UserID.
type UserPicks struct {
	Id     string      `json:"id" bson:"_id,omitempty"`
	UserID string      `json:"-" bson:"userId,omitempty"`
	Year   string      `json:"year" bson:"year"`
	Picks  []UserGuess `json:"picks" bson:"picks"`
}

func (p UserPicks) owner() string {
	if p.UserID != "" {
		return p.UserID
	}
	return p.Id
}

type UserGuess struct {
	Team         string `json:"team" bson:"team"`
	Division     string `json:"division" bson:"division"`
	DivisionRank int    `json:"division_rank" bson:"division_rank"`
	Year         string `json:"year" bson:"year"`
}

type LeaderBoard struct {
	Id           string
	Name         string
	Picture      string
	Score        int // RegularScore + PlayoffScore
	RegularScore int
	PlayoffScore int
}
