<script setup>
    import { ref, computed, onMounted, watch } from 'vue';
    import Navbar from '../components/Navbar.vue';
    import StandingsTable from '../components/StandingsTable.vue';
    import LoadingGrid from '../components/LoadingGrid.vue';
    import { nflStore } from '../store/nflStore';
    import { yearStore } from '../store/yearStore';
    import { CONFERENCES, groupByDivision } from '../utils/teams';

    const nflSeason = nflStore();
    const years = yearStore();
    const loading = ref(true);

    const load = async () => {
        loading.value = true;
        await nflSeason.getStandings();
        loading.value = false;
    };

    onMounted(load);
    watch(() => years.year, load);

    const byDivision = computed(() => groupByDivision(nflSeason.standings));
    const hasData = computed(() => (nflSeason.standings || []).length > 0);
</script>

<template>
    <Navbar/>
    <main class="mx-auto max-w-[110rem] px-4 pb-12">
        <h1 class="my-6 text-center text-3xl font-bold text-white">{{ years.year }} NFL Standings</h1>

        <LoadingGrid v-if="loading" />
        <p v-else-if="!hasData" class="rounded-xl border border-neutral-800 bg-neutral-900 p-10 text-center text-neutral-400">
            No standings are available for the {{ years.year }} season yet.
        </p>
        <template v-else>
            <section v-for="conf in CONFERENCES" :key="conf.name" class="mb-8">
                <h2 class="mb-3 text-sm font-semibold uppercase tracking-widest text-neutral-500">{{ conf.name }}</h2>
                <div class="grid grid-cols-1 gap-4 lg:grid-cols-2 2xl:grid-cols-4">
                    <StandingsTable v-for="d in conf.divisions" :key="d" :nflSeason="byDivision[d]" />
                </div>
            </section>
        </template>
    </main>
</template>
