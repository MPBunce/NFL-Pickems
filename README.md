# NFL Pickems

Predict the final divisional standings for all 32 NFL teams, lock in your picks before the season, and compete on a leaderboard as the real standings come in. You score one point for every team you place in the correct division rank.

![Frontend](misc/Frontend.gif)

## How it works

1. Sign in with Google.
2. On **My Picks**, drag the teams in each division into the order you expect them to finish, then lock in. Picks are locked once submitted and can only be made for the current season (`VITE_YEAR`).
3. Follow the real **NFL Standings** and see how you're doing on the **Leaderboard**.
4. Use the season dropdown in the navbar to look back at previous seasons.

## Project layout

| Directory   | What it is                                        |
|-------------|---------------------------------------------------|
| `frontend/` | Vue 3, Pinia, Vue Router, Tailwind CSS (Vite)     |
| `backend/`  | Go JSON API backed by MongoDB                     |
| `scraping/` | Python script that loads standings into MongoDB   |

## Prerequisites

- Node 18+
- Go (see `backend/go.mod`)
- Python 3
- A MongoDB database
- A Google OAuth **Web** client ID ([Google Cloud Console](https://console.cloud.google.com/apis/credentials)). Add `http://localhost:5173` as an authorized JavaScript origin for local development.

## Frontend

Environment variables (e.g. in `frontend/.env`):

| Variable                | Description                                           |
|-------------------------|-------------------------------------------------------|
| `VITE_GOOGLE_CLIENT_ID` | Google OAuth client ID                                |
| `VITE_API_URL`          | Base URL of the API, e.g. `http://localhost:4000`     |
| `VITE_YEAR`             | Current season, e.g. `2026`. Picks can be locked in only for this season |

```bash
cd frontend
npm install
npm run dev
```

## Backend

Environment variables:

| Variable           | Description                                                                 |
|--------------------|-----------------------------------------------------------------------------|
| `GOOGLE_CLIENT_ID` | **Required.** Google ID tokens are verified against this audience. Must match `VITE_GOOGLE_CLIENT_ID`; without it every authenticated request returns 401 |
| `JWT_SECRET`       | Optional, 32+ random characters. Signs session tokens for email+password sign-in; without it only Google sign-in works |
| `CORS_ORIGINS`     | Optional, comma separated list of allowed origins. Defaults to the local Vite dev server |

Flags: `-db` (MongoDB URI), `-port` (default `4000`), `-env` (default `development`).

```bash
cd backend
GOOGLE_CLIENT_ID=your-client-id go run ./api -db="mongodb+srv://..."
```

### API

Authenticated routes expect `Authorization: Bearer <token>`, where the token is either a session token from the auth routes below or a Google ID token (verified server side: signature, expiry and audience).

Accounts: users can sign in with Google or with email + password. Signing in with Google using an email that already has an account links Google to that account, so picks stay together. Because email addresses from password sign-ups aren't verified, linking Google to such an account also removes its password (otherwise someone could pre-register another person's email); the owner can add a new one with `POST /v1/auth/password` while signed in. Registering never adds a password to an existing account. Login attempts are rate limited per IP and email.

| Method | Route                        | Auth | Description                                         |
|--------|------------------------------|------|-----------------------------------------------------|
| GET    | `/`                          | No   | Health check                                        |
| GET    | `/v1/seasons`                | No   | Standings for every stored season                   |
| GET    | `/v1/seasons/:year`          | No   | Standings for one season                            |
| POST   | `/v1/auth/register`          | No   | `{email, password, name}` creates an account, returns `{token, user}` |
| POST   | `/v1/auth/login`             | No   | `{email, password}` returns `{token, user}`         |
| POST   | `/v1/auth/google`            | No   | `{credential}` (Google ID token) signs in, links or creates the account, returns `{token, user}` |
| POST   | `/v1/auth/password`          | Yes  | `{currentPassword, newPassword}` adds or changes the password |
| GET    | `/v1/user`                   | Yes  | Returns the user's profile                          |
| GET    | `/v1/get/picks/:year`        | Yes  | The signed-in user's picks for a season             |
| POST   | `/v1/lockin/picks/:year`     | Yes  | Lock in 32 picks for a season (one submission per year) |
| GET    | `/v1/leaderboard/:year`      | No   | Scores for all users                                |

MongoDB database `NFL-Pickems`, collections: `UserProfile`, `UserPicks`, `Season Standings`.

## Scraping standings

`scraping/season.py` uses Beautiful Soup to read standings from pro-football-reference.com and writes them to MongoDB. Run it periodically during the season to keep standings current.

Environment variables (e.g. in `scraping/.env`):

- `YEAR`: season to scrape
- `MONGO_URI`: MongoDB connection string

```bash
cd scraping
pip install -r requirements.txt
python season.py
```
