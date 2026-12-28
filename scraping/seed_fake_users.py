"""Create (or remove) fake users with picks, for demos and local testing.

Usage:
    python seed_fake_users.py 2026            # add 10 fake users with 2026 picks
    python seed_fake_users.py --remove        # delete every fake user and their picks

Fake users are marked with fake=true and use @example.test emails, have no password and no
Google link, so nobody can sign in as them. Their picks start from the stored standings for the
season and are shuffled a different amount per user, so the leaderboard shows a spread of scores.
Needs MONGO_URI in scraping/.env and the season's standings to already be in the database.
"""
import os
import random
import sys

from bson import ObjectId
from dotenv import load_dotenv
from pymongo import MongoClient

NAMES = [
    "Alex Rivera", "Sam Chen", "Jordan Lee", "Taylor Brooks", "Morgan Patel",
    "Casey Nguyen", "Riley Johnson", "Jamie Okafor", "Drew Martinez", "Avery Kim",
]


def connect():
    load_dotenv()
    return MongoClient(str(os.getenv("MONGO_URI")), serverSelectionTimeoutMS=15000)["NFL-Pickems"]


def remove(db):
    users = db["UserProfile"].delete_many({"fake": True}).deleted_count
    picks = db["UserPicks"].delete_many({"fake": True}).deleted_count
    print(f"Removed {users} fake users and {picks} fake picks.")


def make_picks(division_teams, year, rng, mistakes):
    """Actual order per division, with `mistakes` random swaps spread over random divisions."""
    orders = {d: [t["team"] for t in sorted(ts, key=lambda t: t["division_rank"])] for d, ts in division_teams.items()}
    divisions = list(orders)
    for _ in range(mistakes):
        order = orders[rng.choice(divisions)]
        i, j = rng.sample(range(len(order)), 2)
        order[i], order[j] = order[j], order[i]
    return [
        {"team": team, "division": d, "division_rank": rank, "year": year}
        for d, order in orders.items()
        for rank, team in enumerate(order, start=1)
    ]


def seed(db, year):
    standings = db["Season Standings"].find_one({"year": year})
    if not standings:
        sys.exit(f"No standings for {year} in the database; import them first.")
    division_teams = {}
    for t in standings["teams"]:
        division_teams.setdefault(t["division"].strip(), []).append(t)
    if len(division_teams) != 8 or any(len(v) != 4 for v in division_teams.values()):
        sys.exit("Standings don't have 8 divisions of 4 teams.")

    rng = random.Random(2026)
    created = 0
    for n, name in enumerate(NAMES):
        email = f"fake{n + 1}@example.test"
        user = db["UserProfile"].find_one({"email": email})
        if user is None:
            user = {
                "_id": str(ObjectId()),
                "email": email,
                "name": name,
                "profilePic": "",
                "emailVerified": False,
                "fake": True,
            }
            db["UserProfile"].insert_one(user)
            created += 1
        elif not user.get("fake"):
            sys.exit(f"{email} belongs to a real user; aborting.")

        # Spread of skill: user 0 is nearly perfect, the last one is close to random.
        picks = make_picks(division_teams, year, rng, mistakes=2 + n * 2)
        db["UserPicks"].replace_one(
            {"_id": f"{user['_id']}:{year}"},
            {"_id": f"{user['_id']}:{year}", "userId": user["_id"], "year": year, "picks": picks, "fake": True},
            upsert=True,
        )
    print(f"{created} new fake users; picks for {year} written for all {len(NAMES)}.")


def main():
    args = sys.argv[1:]
    db = connect()
    if args == ["--remove"]:
        remove(db)
    elif len(args) == 1 and args[0].isdigit():
        seed(db, args[0])
    else:
        sys.exit(__doc__)


if __name__ == "__main__":
    main()
