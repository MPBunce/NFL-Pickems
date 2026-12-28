import { defineStore } from 'pinia'
import axios from 'axios'

const base_url = (import.meta.env.VITE_API_URL || '').replace(/\/+$/, '')
const current_year = String(import.meta.env.VITE_YEAR)

const saved = () => {
    try { return localStorage.getItem('year') } catch { return null }
}

export const yearStore = defineStore('yearStore', {
    state: () => ({
        // The season currently being viewed. Picks can only be locked in for currentYear.
        year: saved() || current_year,
        currentYear: current_year,
        years: [current_year],
        // Lock-in window for the viewed season: deadline is an ISO string or null (no deadline).
        lockin: { deadline: null, open: true },
    }),
    getters: {
        isCurrent: (state) => state.year === state.currentYear,
    },
    actions: {
        setYear(year) {
            this.year = String(year)
            try { localStorage.setItem('year', this.year) } catch { /* storage unavailable */ }
        },
        // The server enforces the deadline; this only lets the UI show it and hide the form once closed.
        async loadLockin() {
            try {
                const res = await axios.get(`${base_url}/v1/lockin/status/${this.year}`)
                this.lockin = { deadline: res.data.deadline || null, open: res.data.open !== false }
            } catch (error) {
                this.lockin = { deadline: null, open: true }
            }
        },
        // Seasons that have standings data, newest first.
        async loadYears() {
            try {
                const res = await axios.get(`${base_url}/v1/seasons`)
                const found = res.data.map(s => String(s.year))
                const all = [...new Set([...found, this.currentYear])].sort().reverse()
                this.years = all
                if (!all.includes(this.year)) this.setYear(this.currentYear)
            } catch (error) {
                console.log("Error:", error.message)
            }
        },
    },
})
