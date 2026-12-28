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
        // One-off message shown after sign-in (not persisted).
        notice: '',
    }),
    getters: {
        isAuthenticated: (state) => !!state.token && !isExpired(decodeToken(state.token)),
        user: (state) => {
            const c = state.token ? decodeToken(state.token) : null
            return c ? { name: c.name, email: c.email, picture: c.picture } : null
        },
    },
    actions: {
        _startSession(token) {
            this.token = token
            localStorage.setItem('token', JSON.stringify(token))
        },
        // Exchanges a Google credential for a session. If the Google email matches an existing
        // account, the server links Google to that account instead of creating a new one.
        async loginGoogle(credential) {
            const res = await axios.post(`${base_url}/v1/auth/google`, { credential })
            this._startSession(res.data.token)
            if (res.data.passwordRemoved) {
                this.notice = 'Google is now linked to your existing account. Your old email password was removed because it was never verified.'
            }
        },
        async loginEmail(email, password) {
            const res = await axios.post(`${base_url}/v1/auth/login`, { email, password })
            this._startSession(res.data.token)
        },
        async register(name, email, password) {
            const res = await axios.post(`${base_url}/v1/auth/register`, { name, email, password })
            this._startSession(res.data.token)
        },
        logout() {
            picksStore().picks = null
            nflStore().standings = null
            this.token = null
            this.notice = ''
            localStorage.removeItem('token')
        },
    },
})

// Readable message from a failed API call.
export const apiError = (e, fallback = 'Something went wrong. Please try again.') =>
    e?.response?.data?.error || fallback
