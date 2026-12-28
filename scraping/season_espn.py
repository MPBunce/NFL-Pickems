"""Load a season's division standings from ESPN's public standings API into MongoDB.

Replaces season.py, which scraped pro-football-reference.com and is now blocked by Cloudflare.

Usage:
    python season_espn.py 2026             # fetch and upsert the season
    python season_espn.py 2026 --dry-run   # fetch and print only, no database access
    YEAR=2026 python season_espn.py        # year can also come from YEAR / scraping/.env

The endpoint is public and needs no key, but it is unofficial and undocumented, so its shape can
change without notice. Needs MONGO_URI in scraping/.env unless --dry-run is used.
"""
import os
import sys

import requests
from dotenv import load_dotenv

URL = "https://site.api.espn.com/apis/v2/sports/football/nfl/standings"


def stat(entry, name, default=0):
    for s in entry["stats"]:
        if s["name"] == name:
            return s.get("value", default)
    return default


def fetch(year):
    # level=3 groups teams by division instead of only by conference
    resp = requests.get(URL, params={"season": year, "level": 3}, timeout=30, headers={"User-Agent": "nfl-pickems"})
    resp.raise_for_status()
    data = resp.json()

    teams = []
    for conference in data["children"]:
        for division in conference["children"]:
            entries = division["standings"]["entries"]
            # ESPN does not list a division in rank order. The NFL ranks teams by win percentage
            # first; playoffSeed (the conference ranking) settles ties between equal records.
            entries.sort(key=lambda e: (-stat(e, "winPercent"), stat(e, "playoffSeed", 99) or 99))
            for rank, e in enumerate(entries, start=1):
                seed = int(stat(e, "playoffSeed", 0) or 0)
                teams.append({
                    "team": e["team"]["displayName"],
                    "wins": int(stat(e, "wins")),
                    "losses": int(stat(e, "losses")),
                    "ties": int(stat(e, "ties")),
                    "division": division["name"],
                    "division_rank": rank,
                    # Conference seed 1-7 for playoff teams, 0 otherwise. Only meaningful (final) once
                    # the regular season is over; before that it is ESPN's projection.
                    "playoff_seed": seed if 1 <= seed <= 7 else 0,
                    "year": str(year),
                })
    if len(teams) != 32:
        sys.exit(f"Expected 32 teams from ESPN for {year}, got {len(teams)}.")
    return teams


def main():
    load_dotenv()
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    year = args[0] if args else os.getenv("YEAR")
    if not year:
        sys.exit(__doc__)
    year = str(year)

    teams = fetch(year)
    for t in teams:
        print(f"{t['division']:<10} {t['division_rank']}  {t['team']:<24} {t['wins']}-{t['losses']}-{t['ties']}  seed {t['playoff_seed'] or '-'}")
    if "--dry-run" in sys.argv:
        return

    from pymongo import MongoClient

    table = MongoClient(str(os.getenv("MONGO_URI")))["NFL-Pickems"]["Season Standings"]
    data = {"year": year, "teams": teams}
    if table.count_documents({"year": year}) > 0:
        table.update_one({"year": year}, {"$set": data})
        print(f"\nUpdated {year} standings.")
    else:
        table.insert_one(data)
        print(f"\nInserted {year} standings.")


if __name__ == "__main__":
    main()
