# NFL Pickems

Predict the final divisional standings for all 32 NFL teams, lock in your picks before the season, and compete on a leaderboard as the real standings come in. You score one point for every team you place in the correct division rank.

![NFL standings](misc/standings.png)

## Screenshots

| | |
|---|---|
| **Make your picks.** Drag or use the arrows, then lock in. | **Your picks, scored.** Green and red against the real standings. |
| ![Lock-in](misc/lock-in.png) | ![My picks](misc/my-picks.png) |
| **Playoff bracket.** Pick every game, scored per round. | **Leaderboard.** Season, playoff and total points. |
| ![Playoff bracket](misc/playoffs.png) | ![Leaderboard](misc/leaderboard.png) |

## How it works

1. Sign in with Google, or create an account with an email and password.
2. On **My Picks**, drag the teams in each division into the order you expect them to finish, then lock in. See [Locking in picks](#locking-in-picks) for exactly what that means.
3. Follow the real **NFL Standings** and see how you're doing on the **Leaderboard**.
4. Use the season dropdown in the navbar to look back at previous seasons.

## Project layout

| Directory   | What it is                                        |
|-------------|---------------------------------------------------|
| `frontend/` | Vue 3, Pinia, Vue Router, Tailwind CSS (Vite)     |
| `backend/`  | Go JSON API backed by MongoDB                     |
| `scraping/` | Python scripts that load standings into MongoDB (and seed demo data) |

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
| `LOCKIN_DEADLINES` | Optional. Pick deadlines, `2026=2026-09-09T20:20:00-04:00,playoffs-2026=2027-01-16T12:00:00-05:00`. Use `<year>` for division picks and `playoffs-<year>` for the bracket; anything without an entry never closes |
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
| GET    | `/v1/lockin/status/:year`    | No   | `{year, deadline, open}`: whether picks are still open |
| GET    | `/v1/playoffs/:year/bracket` | No   | Playoff field (once final), actual results so far, deadline, round points |
| GET    | `/v1/playoffs/:year/picks`   | Yes  | The user's locked playoff bracket and its score     |
| POST   | `/v1/playoffs/:year/picks`   | Yes  | `{rounds}`: lock in a playoff bracket (one per user and season) |
| GET    | `/v1/user`                   | Yes  | Returns the user's profile                          |
| GET    | `/v1/get/picks/:year`        | Yes  | The signed-in user's picks for a season             |
| POST   | `/v1/lockin/picks/:year`     | Yes  | Lock in 32 picks for a season (one submission per year) |
| GET    | `/v1/leaderboard/:year`      | No   | Scores for all users                                |

MongoDB database `NFL-Pickems`, collections: `UserProfile`, `UserPicks`, `Season Standings`.

## Locking in picks

Locking in is **per user, per season, and permanent**:

- You submit all 32 picks at once (4 teams ranked in each of the 8 divisions). The API stores them and rejects any second submission for the same user and season, so picks can't be edited afterwards.
- The frontend only shows the lock-in screen for the current season, which is the `VITE_YEAR` value the frontend was built with. For earlier seasons it shows your saved picks, or a note that you didn't lock any in.
- To start a new season: load its standings (see below), then set `VITE_YEAR` to the new year and rebuild or redeploy the frontend.
- Picks are stored with the id `<userId>:<year>`, so the same user can lock in every season. (Older rows keyed by user id alone are still read.)

**Deadline.** Set `LOCKIN_DEADLINES` on the backend to close picks for a season at a specific time, for example the first kickoff:

```
LOCKIN_DEADLINES=2026=2026-09-10T20:20:00-04:00,2027=2027-09-09T20:20:00-04:00
```

Each entry is `<season>=<RFC 3339 time>`; use an explicit offset or `Z`. The API rejects lock-ins after the deadline with a 403, and `GET /v1/lockin/status/:year` reports `{year, deadline, open}`. The My Picks screen shows a countdown while open and a "closed" message afterwards. The values above are the 2026 deadlines: division picks close at the Sept 9 opener (8:20 PM ET) and the playoff bracket at noon ET on Jan 16, 2027, before the first wild card game (the regular season ends Jan 10, so the bracket is open for about a week). Dates come from ESPN's schedule, so re-check the wild card kickoff once the NFL sets times. A season with no entry has **no deadline** and stays open, so set one for each new season. A malformed value stops the server at startup rather than leaving a season silently open. Times are enforced against the server's clock.

## Scraping standings

All scraping is done by the Python scripts in `scraping/`. The Go API never fetches external data; it only reads what the scripts store in MongoDB.

Standings come from ESPN's public standings API via `scraping/season_espn.py`. It needs no API key, groups teams by division, and works for past and current seasons. Run it periodically during the season to keep standings current. The endpoint is unofficial and undocumented, so check `--dry-run` output if standings ever look wrong.

`scraping/season.py` (pro-football-reference.com) is the old scraper. That site now blocks automated requests with a Cloudflare check, so it no longer works; it is kept only for reference.

Environment variables (e.g. in `scraping/.env`):

- `YEAR`: season to load (or pass it as an argument)
- `MONGO_URI`: MongoDB connection string

```bash
cd scraping
pip install -r requirements.txt
python season_espn.py 2026 --dry-run   # fetch and print only
python season_espn.py 2026             # fetch and save to MongoDB
python playoffs_espn.py 2026 --dry-run # playoff winners so far (see Playoff picks)
```

If you ever need to enter a season by hand, `import_csv.py` loads a CSV in the format of `season_template.csv` (`python import_csv.py file.csv 2026 [--dry-run]`).

## Demo data

`scraping/seed_fake_users.py` adds 10 fake players with picks for a season, so the leaderboard has something to show. They use `@example.test` emails, have no password or Google link (nobody can sign in as them), and are flagged `fake` in the database.

```bash
python seed_fake_users.py 2026   # add them (standings for that season must already be loaded)
python seed_fake_users.py --remove   # delete every fake user and their picks
```

## Playoff picks

After the regular season ends, **Playoff Picks** lets users fill in a bracket: they pick the winner of every game, and each later round is built from their own picks using NFL reseeding (the 1 seed plays the lowest remaining seed). A complete bracket is 13 picks (6 wild card, 4 divisional, 2 conference, 1 Super Bowl). Like division picks, a bracket is locked once submitted.

- **Scoring:** each pick that correctly names a team that won in that round scores, wherever it came from in your bracket: Wild Card 1, Divisional 2, Conference Championship 4, Super Bowl 8 (change `playoffRoundPoints` in `backend/api/playoffs.go`). Playoff points are added to the leaderboard total, which also shows the season and playoff parts separately.
- **When it opens:** the bracket is available once every team has played 17 games and each conference has seeds 1 to 7 in the stored standings. Before that the API reports `ready: false`, because stored seeds are only projections mid-season.
- **Deadline:** `playoffs-<year>` in `LOCKIN_DEADLINES`, enforced the same way as division picks.
- **Validation:** the API rejects a bracket whose rounds don't follow from each other.

Data comes from ESPN's public API, loaded by Python scripts in `scraping/` (the Go API only reads what they store):

1. `python season_espn.py <year>` stores standings, including each playoff team's conference seed (`playoff_seed`, 1 to 7). Run it after the regular season ends so the field is final.
2. `python playoffs_espn.py <year>` stores the winners of each completed round (collection `Playoff Results`). Run it after each round to update scores.

The calls behind these (verified against the 2025 season; unofficial, so they could change without notice) are `/apis/v2/sports/football/nfl/standings?season=YYYY&level=3` for seeds and `/apis/site/v2/sports/football/nfl/scoreboard?dates=YYYY&seasontype=3&week=N` for results. Postseason weeks are 1 wild card, 2 divisional, 3 conference championships and 5 Super Bowl (week 4 is the Pro Bowl).

To try playoff picks before the 2026 playoffs, load a finished season (`python season_espn.py 2025` then `python playoffs_espn.py 2025`) and set `VITE_YEAR=2025` in `frontend/.env.local`.
