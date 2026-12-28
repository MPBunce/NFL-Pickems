<script setup>
    import { ref, onMounted } from 'vue';
    import { useRoute } from 'vue-router';
    import router from '../router';
    import { authStore } from '../store/authStore';
    import { yearStore } from '../store/yearStore';
    import logo from '../assets/NFL.png';
    import Avatar from './Avatar.vue';

    const auth = authStore();
    const route = useRoute();
    const years = yearStore();
    const open = ref(false);
    onMounted(() => years.loadYears());

    const links = [
        { to: '/SeasonStandings', label: 'NFL Standings', name: 'SeasonStandings' },
        { to: '/Leaderboard', label: 'Leaderboard', name: 'LeaderBoard' },
    ];

    const logout = () => {
        auth.logout();
        open.value = false;
        router.push('/Login');
    };

    const linkClass = (name) => [
        'block px-3 py-2 rounded-md text-sm font-medium transition-colors',
        route.name === name ? 'bg-neutral-700 text-white' : 'text-neutral-300 hover:bg-neutral-800 hover:text-white',
    ];
</script>

<template>
    <nav class="fixed top-0 inset-x-0 z-10 bg-neutral-900/95 backdrop-blur border-b border-neutral-800">
        <div class="max-w-6xl mx-auto px-4 h-16 flex items-center justify-between">
            <router-link to="/" class="flex items-center gap-3 text-white text-xl font-semibold">
                <img class="w-9" :src="logo" alt="">
                NFL Pickems
            </router-link>

            <button class="lg:hidden p-2 rounded text-neutral-300 hover:text-white" :aria-expanded="open"
                    aria-label="Toggle menu" @click="open = !open">
                <svg class="h-5 w-5 fill-current" viewBox="0 0 20 20"><path d="M0 3h20v2H0V3zm0 6h20v2H0V9zm0 6h20v2H0v-2z"/></svg>
            </button>

            <ul :class="[open ? 'flex' : 'hidden', 'lg:flex absolute lg:static top-16 inset-x-0 flex-col lg:flex-row lg:items-center gap-1 bg-neutral-900 lg:bg-transparent p-4 lg:p-0 border-b lg:border-0 border-neutral-800']">
                <li v-if="auth.isAuthenticated">
                    <router-link to="/SeasonPicks" :class="linkClass('SeasonPicks')" @click="open = false">My Picks</router-link>
                </li>
                <li v-if="auth.isAuthenticated">
                    <router-link to="/PlayoffsPicks" :class="linkClass('PlayoffsPicks')" @click="open = false">Playoff Picks</router-link>
                </li>
                <li v-for="l in links" :key="l.to">
                    <router-link :to="l.to" :class="linkClass(l.name)" @click="open = false">{{ l.label }}</router-link>
                </li>

                <li class="lg:ml-2">
                    <label class="sr-only" for="year-select">Season</label>
                    <select id="year-select" :value="years.year" @change="years.setYear($event.target.value)"
                            class="bg-neutral-800 text-neutral-200 text-sm rounded-md border border-neutral-700 px-2 py-1.5">
                        <option v-for="y in years.years" :key="y" :value="y">{{ y }} Season</option>
                    </select>
                </li>

                <li v-if="auth.isAuthenticated" class="flex items-center gap-3 lg:ml-4">
                    <Avatar :name="auth.user?.name" :src="auth.user?.picture" size="h-8 w-8" />
                    <span class="text-sm text-neutral-300">{{ auth.user?.name }}</span>
                    <button @click="logout" class="px-4 py-1.5 rounded-full text-sm font-semibold text-white bg-blue-700 hover:bg-blue-500">
                        Logout
                    </button>
                </li>
                <li v-else class="lg:ml-4">
                    <router-link to="/Login" class="px-4 py-1.5 rounded-full text-sm font-semibold text-white bg-blue-700 hover:bg-blue-500 inline-block"
                                 @click="open = false">Login</router-link>
                </li>
            </ul>
        </div>
    </nav>
    <div class="h-16"></div>
</template>
