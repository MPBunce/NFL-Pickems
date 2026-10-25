import { defineStore } from 'pinia'
import axios from "axios"
import { yearStore } from './yearStore'

const base_url = (import.meta.env.VITE_API_URL || '').replace(/\/+$/, '');

export const leaderboardStore = defineStore('leaderboardStore', {
    state: () => ({ leaderboard: null }),
    actions: {
        async getLeaderboard() {
            try {
                const res = await axios.get(`${base_url}/v1/leaderboard/${yearStore().year}`)
                this.leaderboard = res.data
            } catch (error) {
                console.log(error);
                this.leaderboard = []
            }
            return this.leaderboard
        }
    }
})
