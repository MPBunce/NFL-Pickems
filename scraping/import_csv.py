"""Load one season's standings from a CSV into MongoDB (same document shape as season.py).

Usage:
    python import_csv.py standings_2026.csv 2026            # validate and write
    python import_csv.py standings_2026.csv 2026 --dry-run  # validate only

CSV columns (see season_template.csv):
    team,wins,losses,ties,division,division_rank
Team names must be full names ("Kansas City Chiefs") and divisions like "AFC East".
Needs MONGO_URI in scraping/.env (or the environment).
"""
import csv
import os
import sys

from dotenv import load_dotenv
from pymongo import MongoClient

DIVISIONS = [f"{c} {d}" for c in ("AFC", "NFC") for d in ("East", "North", "South", "West")]


def load(path, year):
    teams = []
    with open(path, newline="", encoding="utf-8-sig") as f:
        for n, row in enumerate(csv.DictReader(f), start=2):
            try:
                teams.append({
                    "team": row["team"].strip(),
                    "wins": int(row["wins"]),
                    "losses": int(row["losses"]),
                    "ties": int(row["ties"] or 0),
                    "division": row["division"].strip(),
                    "division_rank": int(row["division_rank"]),
                    "year": year,
                })
            except (KeyError, ValueError, AttributeError) as e:
                sys.exit(f"Row {n}: bad or missing value ({e!r}): {row}")
    return teams


def validate(teams):
    problems = []
    if len(teams) != 32:
        problems.append(f"expected 32 teams, found {len(teams)}")
    names = [t["team"] for t in teams]
    for dup in {n for n in names if names.count(n) > 1}:
        problems.append(f"duplicate team: {dup}")
    for d in DIVISIONS:
        ranks = sorted(t["division_rank"] for t in teams if t["division"] == d)
        if ranks != [1, 2, 3, 4]:
            problems.append(f"{d}: division_rank values are {ranks}, expected [1, 2, 3, 4]")
    for t in teams:
        if t["division"] not in DIVISIONS:
            problems.append(f"{t['team']}: unknown division {t['division']!r}")
    return problems


def main():
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    if len(args) != 2:
        sys.exit(__doc__)
    path, year = args[0], str(args[1])
    teams = load(path, year)
    problems = validate(teams)
    if problems:
        sys.exit("Not importing:\n  " + "\n  ".join(problems))
    print(f"{len(teams)} teams look valid for {year}.")
    if "--dry-run" in sys.argv:
        return

    load_dotenv()
    client = MongoClient(str(os.getenv("MONGO_URI")))
    table = client["NFL-Pickems"]["Season Standings"]
    data = {"year": year, "teams": teams}
    if table.count_documents({"year": year}) > 0:
        table.update_one({"year": year}, {"$set": data})
        print(f"Updated existing {year} standings.")
    else:
        table.insert_one(data)
        print(f"Inserted new {year} standings.")


if __name__ == "__main__":
    main()
