# NFL Pickems

Predict the final divisional standings for all 32 NFL teams, lock in your picks before the season, and compete on a leaderboard as the real standings come in. You score one point for every team you place in the correct division rank.

![Frontend](misc/Frontend.gif)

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
| `LOCKIN_DEADLINES` | Optional. Per-season pick deadlines, `2026=2026-09-10T20:20:00-04:00,...`. Seasons without an entry never close |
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

Each entry is `<season>=<RFC 3339 time>`; use an explicit offset or `Z`. The API rejects lock-ins after the deadline with a 403, and `GET /v1/lockin/status/:year` reports `{year, deadline, open}`. The My Picks screen shows a countdown while open and a "closed" message afterwards. A season with no entry has **no deadline** and stays open, so set one for each new season. A malformed value stops the server at startup rather than leaving a season silently open. Times are enforced against the server's clock.

## Scraping standings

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
```

If you ever need to enter a season by hand, `import_csv.py` loads a CSV in the format of `season_template.csv` (`python import_csv.py file.csv 2026 [--dry-run]`).

## Demo data

`scraping/seed_fake_users.py` adds 10 fake players with picks for a season, so the leaderboard has something to show. They use `@example.test` emails, have no password or Google link (nobody can sign in as them), and are flagged `fake` in the database.

```bash
python seed_fake_users.py 2026   # add them (standings for that season must already be loaded)
python seed_fake_users.py --remove   # delete every fake user and their picks
```

## Playoff data (for the playoff picks feature)

The playoff picks page is not built yet. ESPN's public API (the same one used for standings) has what it needs:

- **Who is in the bracket:** the standings call (`/apis/v2/sports/football/nfl/standings?season=YYYY&level=3`) returns a `playoffSeed` per team. Seeds 1 to 7 in each conference are the playoff teams; higher numbers are eliminated or not yet clinched. The field is final once the regular season ends.
- **Bracket shape:** fixed by seed. The 1 seed has a bye, and the wild card round is 2 v 7, 3 v 6 and 4 v 5; the remaining rounds are reseeded, so the pairings after round one depend on results.
- **Actual results (for scoring):** the scoreboard call (`/apis/site/v2/sports/football/nfl/scoreboard?dates=YYYY&seasontype=3&week=N`) lists postseason games with teams, winners and the round name (`notes[0].headline`, for example "AFC Wild Card Playoffs"). Postseason week 1 is wild card (6 games), 2 divisional (4), 3 conference championships (2) and 5 the Super Bowl (1); week 4 is the Pro Bowl and has no playoff games. These calls were checked against the 2025 season; they are unofficial and can change without notice.
