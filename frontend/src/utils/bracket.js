// Playoff bracket logic. Mirrors the backend (backend/api/playoffs.go): the user picks the winner of
// each game, and later rounds are built from their own earlier picks using NFL reseeding.

export const CONFS = ['AFC', 'NFC']
export const ROUNDS = ['wildcard', 'divisional', 'conference', 'superbowl']
export const ROUND_LABELS = {
    wildcard: 'Wild Card',
    divisional: 'Divisional',
    conference: 'Conference Championship',
    superbowl: 'Super Bowl',
}
const WC_PAIRS = [[2, 7], [3, 6], [4, 5]]

// A game is { id, round, a, b } where a and b are { seed, team }.
const winnerTeam = (game, winners) => {
    const name = game && winners[game.id]
    if (!name) return null
    return game.a.team === name ? game.a : game.b.team === name ? game.b : null
}

export function buildBracket(field, winners) {
    const confs = {}
    for (const conf of CONFS) {
        const at = (s) => field[conf][s - 1]
        const wc = WC_PAIRS.map(([a, b]) => ({ id: `${conf}-wc-${a}v${b}`, round: 'wildcard', a: at(a), b: at(b) }))
        const wcWinners = wc.map((g) => winnerTeam(g, winners)).filter(Boolean)

        let div = [null, null]
        if (wcWinners.length === 3) {
            // The 1 seed plays the lowest remaining seed; the other two play each other.
            const alive = [at(1), ...wcWinners].sort((x, y) => x.seed - y.seed)
            div = [
                { id: `${conf}-div-1`, round: 'divisional', a: alive[0], b: alive[3] },
                { id: `${conf}-div-2`, round: 'divisional', a: alive[1], b: alive[2] },
            ]
        }
        const divWinners = div.map((g) => winnerTeam(g, winners)).filter(Boolean)
        const cf = divWinners.length === 2
            ? { id: `${conf}-conf`, round: 'conference', a: divWinners[0], b: divWinners[1] }
            : null
        confs[conf] = { wc, div, cf, champion: winnerTeam(cf, winners) }
    }
    const sb = confs.AFC.champion && confs.NFC.champion
        ? { id: 'sb', round: 'superbowl', a: confs.AFC.champion, b: confs.NFC.champion }
        : null
    return { confs, sb, champion: winnerTeam(sb, winners) }
}

const allGames = (bracket) => {
    const games = []
    for (const conf of CONFS) {
        const c = bracket.confs[conf]
        games.push(...c.wc, ...c.div.filter(Boolean), ...(c.cf ? [c.cf] : []))
    }
    if (bracket.sb) games.push(bracket.sb)
    return games
}

// Drops picks whose game no longer exists or no longer features the picked team
// (after the user changes an earlier round).
export function pruneWinners(field, winners) {
    const next = { ...winners }
    for (let changed = true; changed;) {
        changed = false
        const byId = Object.fromEntries(allGames(buildBracket(field, next)).map((g) => [g.id, g]))
        for (const id of Object.keys(next)) {
            if (!winnerTeam(byId[id], next)) {
                delete next[id]
                changed = true
            }
        }
    }
    return next
}

export const pickCount = (field, winners) => allGames(buildBracket(field, winners)).filter((g) => winners[g.id]).length
export const TOTAL_PICKS = 13

// The payload the API expects: winners per round, both conferences together.
export function toRounds(field, winners) {
    const bracket = buildBracket(field, winners)
    const rounds = { wildcard: [], divisional: [], conference: [], superbowl: [] }
    for (const g of allGames(bracket)) {
        if (winners[g.id]) rounds[g.round].push(winners[g.id])
    }
    return rounds
}

// Rebuilds the per-game winners from saved rounds (to show a saved bracket).
export function winnersFromRounds(field, rounds) {
    const winners = {}
    for (let changed = true; changed;) {
        changed = false
        for (const g of allGames(buildBracket(field, winners))) {
            if (winners[g.id]) continue
            const picked = rounds[g.round] || []
            const hit = [g.a, g.b].find((t) => picked.includes(t.team))
            if (hit) {
                winners[g.id] = hit.team
                changed = true
            }
        }
    }
    return winners
}
