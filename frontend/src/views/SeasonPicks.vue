<script setup>
    import { ref, computed, onMounted, watch } from 'vue';
    import Navbar from '../components/Navbar.vue';
    import DivisionCard from '../components/DivisionCard.vue';
    import PicksLockin from '../components/PicksLockin.vue';
    import LoadingGrid from '../components/LoadingGrid.vue';
    import { picksStore } from '../store/picksStore';
    import { authStore } from '../store/authStore';
    import { nflStore } from '../store/nflStore';
    import { yearStore } from '../store/yearStore';
    import { CONFERENCES, groupByDivision } from '../utils/teams';

    const auth = authStore();
    const picksStoreInstance = picksStore();
    const nflSeason = nflStore();
    const years = yearStore();

    const loading = ref(true);
    const justLocked = ref(false);

    const load = async () => {
        loading.value = true;
        justLocked.value = false;
        await Promise.all([picksStoreInstance.getPicks(), nflSeason.getStandings(), years.loadLockin()]);
        loading.value = false;
    };

    onMounted(load);
    watch(() => years.year, load);

    const hasPicks = computed(() => (picksStoreInstance.picks || []).length > 0);
    const picksByDivision = computed(() => groupByDivision(picksStoreInstance.picks));
    const standingsByDivision = computed(() => groupByDivision(nflSeason.standings));

    const score = computed(() => {
        let correct = 0;
        for (const p of picksStoreInstance.picks || []) {
            const actual = (nflSeason.standings || []).find((t) => t.team === p.team)?.division_rank;
            if (actual === p.division_rank) correct++;
        }
        return correct;
    });
    const closedOn = computed(() =>
        years.lockin.deadline ? new Date(years.lockin.deadline).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' }) : '');
    const total = computed(() => (picksStoreInstance.picks || []).length);
</script>

<template>
    <Navbar/>

    <main>
        <div v-if="auth.notice" role="status"
             class="mx-auto mt-4 flex max-w-3xl items-start justify-between gap-4 rounded-xl border border-blue-800 bg-blue-950/60 px-4 py-3 text-sm text-blue-200">
            <span>{{ auth.notice }}</span>
            <button type="button" class="font-semibold text-blue-300 hover:text-white" @click="auth.notice = ''">Dismiss</button>
        </div>
        <div v-if="loading" class="mx-auto max-w-[110rem] px-4 pt-6 pb-12">
            <LoadingGrid />
        </div>

        <template v-else-if="!hasPicks">
            <PicksLockin v-if="years.isCurrent && years.lockin.open" :key="years.year" :regularSeason="nflSeason.standings"
                         @locked="justLocked = true" />
            <p v-else-if="years.isCurrent" class="px-4 py-24 text-center text-neutral-400">
                Picks for the {{ years.year }} season closed on {{ closedOn }}, and you didn't lock any in.
            </p>
            <p v-else class="px-4 py-24 text-center text-neutral-400">
                You didn't lock in picks for the {{ years.year }} season.
            </p>
        </template>

        <div v-else class="mx-auto max-w-[110rem] px-4 pb-12">
            <div v-if="justLocked" role="status"
                 class="mt-6 rounded-xl border border-emerald-800 bg-emerald-950/60 px-4 py-3 text-center text-emerald-300">
                ✓ Your picks are locked in. Good luck!
            </div>

            <div class="my-6 text-center">
                <h1 class="text-3xl font-bold text-white">Your {{ years.year }} picks</h1>
                <p class="mt-2 text-neutral-400">
                    <span class="text-2xl font-semibold text-white tabular-nums">{{ score }}</span>
                    of {{ total }} correct so far
                </p>
            </div>

            <section v-for="conf in CONFERENCES" :key="conf.name" class="mb-8">
                <h2 class="mb-3 text-sm font-semibold uppercase tracking-widest text-neutral-500">{{ conf.name }}</h2>
                <div class="grid grid-cols-1 gap-4 lg:grid-cols-2 2xl:grid-cols-4">
                    <DivisionCard v-for="d in conf.divisions" :key="d"
                                  :picks="picksByDivision[d]" :nflSeason="standingsByDivision[d]" />
                </div>
            </section>
        </div>
    </main>
</template>
