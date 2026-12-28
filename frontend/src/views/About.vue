<script setup>
    import Navbar from '../components/Navbar.vue';
    import { authStore } from '../store/authStore.js'
    import { yearStore } from '../store/yearStore';

    const auth = authStore();
    const years = yearStore();

    const phases = [
        {
            title: 'Phase 1 · Pre-season picks',
            intro: 'Before the season starts, predict how every division will finish.',
            steps: [
                'Sign in with Google.',
                'Open My Picks and order the four teams in each of the eight divisions.',
                'Lock in your picks. They can\'t be changed afterward.',
                'Follow along on the NFL Standings page as the season plays out.',
            ],
        },
        {
            title: 'Phase 2 · Playoff picks',
            intro: 'Once the regular season ends and the playoff field is set, pick every playoff game.',
            steps: [
                'Open Playoff Picks and choose the winner of each game. Later rounds are built from your own picks.',
                'Pick your Super Bowl champion, then lock in your bracket.',
                'Later rounds are worth more: 1, 2, 4 and 8 points per correct winner.',
            ],
        },
        {
            title: 'Scoring & leaderboard',
            intro: 'Every correct prediction earns a point.',
            steps: [
                'Your picks are compared to the final division standings.',
                'Track your score and see how you stack up on the Leaderboard.',
            ],
        },
    ]
</script>

<template>
    <Navbar/>

    <main class="mx-auto max-w-5xl px-4 pb-16">
        <section class="py-12 text-center sm:py-16">
            <h1 class="text-4xl font-bold tracking-tight text-white sm:text-5xl">Call the {{ years.currentYear }} NFL season</h1>
            <p class="mx-auto mt-4 max-w-2xl text-lg text-neutral-400">
                NFL Pickems is a prediction game. Forecast the final standings of all eight divisions,
                lock them in, and see how you stack up against your friends.
            </p>
            <div class="mt-8 flex flex-col items-center justify-center gap-3 sm:flex-row">
                <router-link :to="auth.isAuthenticated ? '/SeasonPicks' : '/Login'"
                             class="rounded-full bg-blue-600 px-6 py-3 font-semibold text-white hover:bg-blue-500">
                    {{ auth.isAuthenticated ? 'Go to my picks' : 'Sign in to make your picks' }}
                </router-link>
                <router-link to="/Leaderboard"
                             class="rounded-full border border-neutral-700 px-6 py-3 font-semibold text-neutral-200 hover:bg-neutral-800">
                    View the leaderboard
                </router-link>
            </div>
        </section>

        <section class="grid gap-4 md:grid-cols-3" aria-label="How it works">
            <article v-for="p in phases" :key="p.title" class="rounded-xl border border-neutral-800 bg-neutral-900 p-6">
                <h2 class="text-lg font-semibold text-white">{{ p.title }}</h2>
                <p class="mt-2 text-sm text-neutral-400">{{ p.intro }}</p>
                <ol class="mt-4 list-decimal space-y-2 pl-5 text-sm text-neutral-300">
                    <li v-for="s in p.steps" :key="s">{{ s }}</li>
                </ol>
            </article>
        </section>

        <p class="mt-10 text-center text-sm text-neutral-500">
            Open source. Contribute on
            <a class="underline hover:text-neutral-300" href="https://github.com/MPBunce/NFL-Pickems">GitHub</a>.
            Built with Vue.js and TailwindCSS on the frontend and Go on the backend.
        </p>
    </main>
</template>
