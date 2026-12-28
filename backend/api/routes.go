package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() *httprouter.Router {

	router := httprouter.New()

	//Health Check Routes
	router.HandlerFunc(http.MethodGet, "/", app.healthcheckHandler)

	//Season Routes
	router.GET("/v1/seasons", app.allSeasonStandings)
	router.GET("/v1/seasons/:year", app.seasonStandings)

	//Auth
	router.POST("/v1/auth/register", app.register)
	router.POST("/v1/auth/login", app.login)
	router.POST("/v1/auth/google", app.googleAuth)
	router.POST("/v1/auth/password", app.setPassword)

	//User Profile
	router.GET("/v1/user", app.getUser)

	//Picks
	router.GET("/v1/get/picks/:year", app.getPicks)
	router.POST("/v1/lockin/picks/:year", app.lockinPicks)
	router.GET("/v1/lockin/status/:year", app.lockinStatusHandler)

	//Playoffs
	router.GET("/v1/playoffs/:year/bracket", app.playoffBracket)
	router.GET("/v1/playoffs/:year/picks", app.getPlayoffPicks)
	router.POST("/v1/playoffs/:year/picks", app.lockinPlayoffPicks)

	//Leaderboard
	router.GET("/v1/leaderboard/:year", app.picksStandings)

	return router
}
