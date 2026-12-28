import { defineStore } from 'pinia'
import axios from 'axios'
import { authStore } from './authStore'
import { yearStore } from './yearStore'

const base_url = (import.meta.env.VITE_API_URL || '').replace(/\/+$/, '')

export const playoffStore = defineStore('playoffStore', {
    state: () => ({
        bracket: null, // { ready, field, results, deadline, open, points } or { error: true }
        picks: null,   // { year, rounds, score } once the user has locked in
    }),
    actions: {
        headers() {
            return { Authorization: `Bearer ${authStore().token}` }
        },
        async load() {
            const year = yearStore().year
            this.bracket = null
            this.picks = null
            try {
                const res = await axios.get(`${base_url}/v1/playoffs/${year}/bracket`)
                this.bracket = res.data
            } catch (e) {
                this.bracket = { error: true, ready: false }
                return
            }
            try {
                const res = await axios.get(`${base_url}/v1/playoffs/${year}/picks`, { headers: this.headers() })
                this.picks = res.data
            } catch (e) {
                this.picks = null // 404: nothing locked in yet
            }
        },
        async lockIn(rounds) {
            const year = yearStore().year
            await axios.post(`${base_url}/v1/playoffs/${year}/picks`, { rounds }, { headers: this.headers() })
            this.picks = { year, rounds, score: 0 }
        },
    },
})
