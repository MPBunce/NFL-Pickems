import { createRouter, createWebHistory } from 'vue-router'
import { authStore } from '../store/authStore.js'

//Views
import Login from '../views/Login.vue'
import LeaderBoard from '../views/Leaderboard.vue'

import About from '../views/About.vue'
import SeasonPicks from '../views/SeasonPicks.vue'
import SeasonStandings from '../views/SeasonStandings.vue'
import PlayoffsPicks from '../views/PlayoffsPicks.vue'

const routes = [
    {
        path: '/',
        name: 'About',
        component: About
    },
    {
        path: '/Login',
        name: 'Login',
        component: Login
    },
    // {
    //     path: '/Register',
    //     name: 'Register',
    //     component: Register
    // },
    {
        path: '/Leaderboard',
        name: 'LeaderBoard',
        component: LeaderBoard
    },
    {
        path: '/SeasonStandings',
        name: 'SeasonStandings',
        component: SeasonStandings
    },
    {
        path: '/SeasonPicks',
        name: 'SeasonPicks',
        component: SeasonPicks
    },
    {
        path: '/PlayoffsPicks',
        name: 'PlayoffsPicks',
        component: PlayoffsPicks
    },
]

const router = createRouter({
    history: createWebHistory('/'),
    routes
})


const protectedRoutes = ['SeasonPicks', 'PlayoffsPicks']

router.beforeEach((to) => {
    const auth = authStore()

    if (protectedRoutes.includes(to.name) && !auth.isAuthenticated) {
        auth.logout()
        return { name: 'Login', query: { redirect: to.fullPath } }
    }
    if (to.name === 'Login' && auth.isAuthenticated) {
        return { name: 'SeasonPicks' }
    }
})

export default router
