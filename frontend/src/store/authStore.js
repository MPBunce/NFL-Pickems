import { defineStore } from 'pinia'
import axios from 'axios'
import { nflStore } from './nflStore'
import { picksStore } from './picksStore'

const base_url = (import.meta.env.VITE_API_URL || '').replace(/\/+$/, '')

// Google ID tokens are JWTs; read the claims for display + expiry only.
// The backend is what actually verifies the signature.
const decodeToken = (token) => {
    try {
        const part = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
        const json = decodeURIComponent(
            atob(part).split('').map(c => '%' + c.charCodeAt(0).toString(16).padStart(2, '0')).join('')
        )
        return JSON.parse(json)
    } catch {
        return null
    }
}

const isExpired = (claims) => !claims || !claims.exp || claims.exp * 1000 < Date.now()

const loadToken = () => {
    try {
        const raw = localStorage.getItem('token')
        const token = raw ? JSON.parse(raw) : null
        if (token && isExpired(decodeToken(token))) {
            localStorage.removeItem('token')
            return null
        }
        return token
    } catch {
        return null
    }
}

export const authStore = defineStore('authStore', {
    state: () => ({
        token: loadToken(),
    }),
    getters: {
        isAuthenticated: (state) => !!state.token && !isExpired(decodeToken(state.token)),
        user: (state) => {
            const c = state.token ? decodeToken(state.token) : null
            return c ? { name: c.name, email: c.email, picture: c.picture } : null
        },
    },
    actions: {
        // Stores the Google credential and makes sure a profile exists server side.
        async login(credential) {
            await axios.get(`${base_url}/v1/user`, {
                headers: { Authorization: `Bearer ${credential}` },
            })
            this.token = credential
            localStorage.setItem('token', JSON.stringify(credential))
        },
        logout() {
            picksStore().picks = null
            nflStore().standings = null
            this.token = null
            localStorage.removeItem('token')
        },
    },
})
