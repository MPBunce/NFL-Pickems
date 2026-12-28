"""Load the winners of each completed playoff round from ESPN's public scoreboard into MongoDB.

Usage:
    python playoffs_espn.py 2025             # fetch and upsert
    python playoffs_espn.py 2025 --dry-run   # fetch and print only, no database access

Stores one document per season in the "Playoff Results" collection:
    {"year": "2025", "rounds": {"wildcard": [...], "divisional": [...], "conference": [...], "superbowl": [...]}}
where each list holds the names of the teams that WON a game in that round. Run it again as rounds
finish. Postseason weeks on ESPN: 1 wild card, 2 divisional, 3 conference championships,
5 Super Bowl (week 4 is the Pro Bowl). Needs MONGO_URI in scraping/.env unless --dry-run is used.
"""
import os
import sys

import requests
from dotenv import load_dotenv

URL = "https://site.api.espn.com/apis/site/v2/sports/football/nfl/scoreboard"
WEEKS = (1, 2, 3, 5)


def round_of(headline):
    h = (headline or "").lower()
    if "super bowl" in h:
        return "superbowl"
    if "wild card" in h:
        return "wildcard"
    if "divisional" in h:
        return "divisional"
    if "championship" in h:
        return "conference"
    return None


def fetch(year):
    rounds = {"wildcard": [], "divisional": [], "conference": [], "superbowl": []}
    for week in WEEKS:
        resp = requests.get(URL, params={"dates": year, "seasontype": 3, "week": week}, timeout=30,
                            headers={"User-Agent": "nfl-pickems"})
        resp.raise_for_status()
        for event in resp.json().get("events", []):
            comp = event["competitions"][0]
            if not event["status"]["type"].get("completed"):
                continue
            headline = (comp.get("notes") or [{}])[0].get("headline")
            name = round_of(headline)
            if name is None:
                continue
            for c in comp["competitors"]:
                if c.get("winner"):
                    rounds[name].append(c["team"]["displayName"])
    return rounds


def main():
    load_dotenv()
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    year = args[0] if args else os.getenv("YEAR")
    if not year:
        sys.exit(__doc__)
    year = str(year)

    rounds = fetch(year)
    for name, winners in rounds.items():
        print(f"{name:<11} ({len(winners)}): {', '.join(winners)}")
    if "--dry-run" in sys.argv:
        return

    from pymongo import MongoClient

    table = MongoClient(str(os.getenv("MONGO_URI")))["NFL-Pickems"]["Playoff Results"]
    table.update_one({"year": year}, {"$set": {"year": year, "rounds": rounds}}, upsert=True)
    print(f"\nSaved playoff results for {year}.")


if __name__ == "__main__":
    main()
