package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

// getUser returns the signed-in user's profile. For a Google token from a client that predates
// account linking, authenticate also creates or links the profile.
func (app *application) getUser(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	u := app.requireUser(w, r)
	if u == nil {
		return
	}
	writeJSON(w, http.StatusOK, u.public())
}
