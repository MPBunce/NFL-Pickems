import { defineStore } from 'pinia'
import axios from "axios"
import { yearStore } from './yearStore'

const base_url = (import.meta.env.VITE_API_URL || '').replace(/\/+$/, '');

export const nflStore = defineStore('nflStore', {
    state: () => ({ standings: null }),
    actions: {
        async getStandings(){
            try {
                const res = await axios.get(`${base_url}/v1/seasons/${yearStore().year}`);
                this.standings = res.data.teams;
            } catch (error) {
                console.log("Error:", error.message);
                this.standings = []
            }
            return this.standings
        },
    }
})
