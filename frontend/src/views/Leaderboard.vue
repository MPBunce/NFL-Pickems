<script setup>
    import { ref, computed, onMounted, watch } from 'vue';
    import Navbar from '../components/Navbar.vue';
    import Avatar from '../components/Avatar.vue';
    import { yearStore } from '../store/yearStore';
    import { authStore } from '../store/authStore';
    import { leaderboardStore } from '../store/leaderboardStore';

    const leaderStore = leaderboardStore();
    const years = yearStore();
    const auth = authStore();
    const loading = ref(true);

    const load = async () => {
        loading.value = true;
        await leaderStore.getLeaderboard();
        loading.value = false;
    };

    onMounted(load);
    watch(() => years.year, load);

    // Highest score first; players with equal scores share a rank (1, 2, 2, 4).
    const rows = computed(() => {
        const sorted = [...(leaderStore.leaderboard || [])].sort((a, b) => (b.Score || 0) - (a.Score || 0));
        return sorted.map((item, i) => {
            const firstTied = sorted.findIndex((o) => (o.Score || 0) === (item.Score || 0));
            return { ...item, rank: firstTied + 1, isMe: !!auth.user && auth.user.name === item.Name };
        });
    });

    const medal = (rank) => ({ 1: '🥇', 2: '🥈', 3: '🥉' }[rank] || '');
</script>

<template>
    <Navbar/>
    <main class="mx-auto max-w-3xl px-4 pb-12">
        <h1 class="my-6 text-center text-3xl font-bold text-white">{{ years.year }} Leaderboard</h1>

        <div v-if="loading" class="space-y-2" role="status" aria-live="polite">
            <span class="sr-only">Loading…</span>
            <div v-for="n in 6" :key="n" class="h-16 animate-pulse rounded-xl bg-neutral-900"></div>
        </div>

        <p v-else-if="!rows.length" class="rounded-xl border border-neutral-800 bg-neutral-900 p-10 text-center text-neutral-400">
            Nobody is on the {{ years.year }} leaderboard yet.
        </p>

        <div v-else class="overflow-hidden rounded-xl border border-neutral-800 bg-neutral-900">
            <table class="w-full text-left">
                <thead class="bg-neutral-800 text-xs uppercase tracking-wider text-neutral-300">
                    <tr>
                        <th scope="col" class="w-20 px-4 py-3">Rank</th>
                        <th scope="col" class="px-4 py-3">Player</th>
                        <th scope="col" class="hidden px-4 py-3 text-right sm:table-cell">Season</th>
                        <th scope="col" class="hidden px-4 py-3 text-right sm:table-cell">Playoffs</th>
                        <th scope="col" class="px-4 py-3 text-right">Total</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-neutral-800">
                    <tr v-for="(item, i) in rows" :key="i"
                        :class="item.isMe ? 'bg-blue-950/50' : item.rank <= 3 ? 'bg-neutral-900' : ''">
                        <td class="px-4 py-3 text-lg font-semibold tabular-nums text-neutral-300">
                            <span v-if="medal(item.rank)" :aria-label="`Rank ${item.rank}`">{{ medal(item.rank) }}</span>
                            <span v-else>{{ item.rank }}</span>
                        </td>
                        <td class="px-4 py-3">
                            <div class="flex items-center gap-3">
                                <Avatar :name="item.Name" :src="item.Picture" />
                                <span class="font-medium text-white">{{ item.Name }}</span>
                                <span v-if="item.isMe" class="rounded-full bg-blue-600 px-2 py-0.5 text-xs font-semibold text-white">You</span>
                            </div>
                        </td>
                        <td class="hidden px-4 py-3 text-right tabular-nums text-neutral-400 sm:table-cell">{{ item.RegularScore ?? item.Score }}</td>
                        <td class="hidden px-4 py-3 text-right tabular-nums text-neutral-400 sm:table-cell">{{ item.PlayoffScore ?? 0 }}</td>
                        <td class="px-4 py-3 text-right text-xl font-semibold tabular-nums text-white">{{ item.Score }}</td>
                    </tr>
                </tbody>
            </table>
        </div>
    </main>
</template>
