// Bundled team logos. import.meta.glob lets Vite hash + serve them in dev and in production builds
// (building the path as a plain "src/assets/..." string only works under `vite dev`).
const logos = import.meta.glob('../assets/*.png', { eager: true, import: 'default' })

export const teamLogo = (name) => {
    if (!name) return null
    const file = name.trim().replace(/\s+/g, '_')
    return logos[`../assets/${file}.png`] || null
}

export const CONFERENCES = [
    { name: 'AFC', divisions: ['AFC North', 'AFC East', 'AFC South', 'AFC West'] },
    { name: 'NFC', divisions: ['NFC North', 'NFC East', 'NFC South', 'NFC West'] },
]

export const DIVISIONS = CONFERENCES.flatMap((c) => c.divisions)

// { 'AFC East': [teams...], ... } with every division present, ordered by division rank.
export const groupByDivision = (teams) => {
    const out = Object.fromEntries(DIVISIONS.map((d) => [d, []]))
    for (const t of teams || []) {
        const d = (t.division || '').trim()
        if (out[d]) out[d].push(t)
    }
    for (const d of DIVISIONS) out[d].sort((a, b) => (a.division_rank || 0) - (b.division_rank || 0))
    return out
}
