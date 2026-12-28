<script setup>
    import { ref, reactive, computed, onMounted, onBeforeUnmount, watch } from 'vue';
    import Navbar from '../components/Navbar.vue';
    import BracketGame from '../components/BracketGame.vue';
    import ConfirmDialog from '../components/ConfirmDialog.vue';
    import TeamLogo from '../components/TeamLogo.vue';
    import { playoffStore } from '../store/playoffStore';
    import { yearStore } from '../store/yearStore';
    import { apiError } from '../store/authStore';
    import {
        CONFS, ROUND_LABELS, TOTAL_PICKS,
        buildBracket, pruneWinners, pickCount, toRounds, winnersFromRounds,
    } from '../utils/bracket';

    const store = playoffStore();
    const years = yearStore();

    const loading = ref(true);
    const winners = ref({});
    const confirmOpen = ref(false);
    const submitting = ref(false);
    const error = ref('');
    const justLocked = ref(false);

    const load = async () => {
        loading.value = true;
        winners.value = {};
        justLocked.value = false;
        await store.load();
        loading.value = false;
    };
    onMounted(load);
    watch(() => years.year, load);

    const bracketData = computed(() => store.bracket);
    const field = computed(() => bracketData.value?.field);
    const ready = computed(() => !!bracketData.value?.ready && !!field.value);
    const saved = computed(() => store.picks);

    // Saved picks are shown read-only; otherwise the user's in-progress picks.
    const shownWinners = computed(() =>
        saved.value && field.value ? winnersFromRounds(field.value, saved.value.rounds) : winners.value);
    const bracket = computed(() => (field.value ? buildBracket(field.value, shownWinners.value) : null));

    const count = computed(() => (field.value ? pickCount(field.value, winners.value) : 0));
    const complete = computed(() => count.value === TOTAL_PICKS);
    const canPick = computed(() => ready.value && !saved.value && years.isCurrent && bracketData.value.open);

    const pick = (id, team) => {
        if (!canPick.value) return;
        const next = { ...winners.value, [id]: team };
        winners.value = pruneWinners(field.value, next);
    };

    // Result colouring for the saved bracket: a pick is right if that team won the round,
    // wrong once the whole round has been played without it.
    const ROUND_SIZE = { wildcard: 6, divisional: 4, conference: 2, superbowl: 1 };
    const statusFor = (game) => {
        if (!saved.value || !game) return null;
        const team = shownWinners.value[game.id];
        const actual = bracketData.value.results?.[game.round] || [];
        if (!team) return null;
        if (actual.includes(team)) return 'correct';
        return actual.length >= ROUND_SIZE[game.round] ? 'wrong' : null;
    };

    const lockIn = async () => {
        submitting.value = true;
        error.value = '';
        try {
            await store.lockIn(toRounds(field.value, winners.value));
            confirmOpen.value = false;
            justLocked.value = true;
        } catch (e) {
            error.value = apiError(e, 'Could not lock in your picks. Please try again.');
        } finally {
            submitting.value = false;
        }
    };

    // Deadline countdown (the server enforces it).
    const now = ref(Date.now());
    let timer;
    onMounted(() => { timer = setInterval(() => { now.value = Date.now(); }, 30000); });
    onBeforeUnmount(() => clearInterval(timer));
    const deadlineText = computed(() => {
        const d = bracketData.value?.deadline;
        if (!d) return '';
        const at = new Date(d);
        const ms = at.getTime() - now.value;
        const when = at.toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' });
        if (ms <= 0) return `Picks closed on ${when}.`;
        const mins = Math.floor(ms / 60000);
        const dd = Math.floor(mins / 1440), h = Math.floor((mins % 1440) / 60), m = mins % 60;
        return `Picks close ${when} (${dd > 0 ? `${dd}d ${h}h` : h > 0 ? `${h}h ${m}m` : `${m}m`} left).`;
    });

    const pts = computed(() => bracketData.value?.points || { wildcard: 1, divisional: 2, conference: 4, superbowl: 8 });
</script>

<template>
    <Navbar/>

    <main class="mx-auto max-w-6xl px-4 pb-32">
        <h1 class="mb-8 mt-10 text-center text-3xl font-bold text-white">{{ years.year }} Playoff picks</h1>

        <div v-if="loading" class="space-y-3" role="status" aria-live="polite">
            <span class="sr-only">Loading…</span>
            <div v-for="n in 3" :key="n" class="h-40 animate-pulse rounded-xl bg-neutral-900"></div>
        </div>

        <p v-else-if="bracketData?.error" role="alert" class="rounded-xl border border-neutral-800 bg-neutral-900 p-10 text-center text-neutral-400">
            Couldn't load the playoff bracket. Please try again shortly.
        </p>

        <p v-else-if="!ready" class="rounded-xl border border-neutral-800 bg-neutral-900 p-10 text-center text-neutral-400">
            The {{ years.year }} playoff field isn't set yet. It's final once the regular season ends, and then you can
            pick the winner of every playoff game.
        </p>

        <template v-else>
            <div v-if="justLocked" role="status" class="mb-6 rounded-xl border border-emerald-800 bg-emerald-950/60 px-4 py-3 text-center text-emerald-300">
                ✓ Your playoff picks are locked in. Good luck!
            </div>

            <div class="mb-12 space-y-2 text-center text-neutral-400">
                <template v-if="saved">
                    <p>
                        <span class="text-2xl font-semibold tabular-nums text-white">{{ saved.score }}</span>
                        playoff points so far
                    </p>
                </template>
                <template v-else-if="canPick">
                    <p>Pick the winner of every game. Later rounds are built from your own picks.</p>
                    <p v-if="deadlineText" class="mt-1 text-sm font-medium text-amber-300">{{ deadlineText }}</p>
                </template>
                <p v-else-if="!years.isCurrent">You didn't make playoff picks for the {{ years.year }} season.</p>
                <p v-else>Playoff picks for {{ years.year }} are closed, and you didn't lock any in.</p>
                <p class="mt-1 text-sm text-neutral-500">
                    Points per correct winner: Wild Card {{ pts.wildcard }}, Divisional {{ pts.divisional }},
                    Conference {{ pts.conference }}, Super Bowl {{ pts.superbowl }}.
                </p>
            </div>

            <template v-if="bracket && (saved || canPick)">
                <section v-for="conf in CONFS" :key="conf" class="mb-16">
                    <h2 class="mb-6 text-sm font-semibold uppercase tracking-widest text-neutral-500">{{ conf }}</h2>
                    <div class="grid items-stretch gap-x-10 gap-y-8 md:grid-cols-3">
                        <div class="flex flex-col">
                            <h3 class="mb-4 text-xs font-semibold uppercase tracking-wide text-neutral-400">{{ ROUND_LABELS.wildcard }}</h3>
                            <div class="flex flex-1 flex-col justify-around gap-6">
                                <BracketGame v-for="g in bracket.confs[conf].wc" :key="g.id" :game="g"
                                             :winner="shownWinners[g.id]" :readonly="!canPick" :status="statusFor(g)" @pick="pick" />
                            </div>
                        </div>
                        <div class="flex flex-col">
                            <h3 class="mb-4 text-xs font-semibold uppercase tracking-wide text-neutral-400">{{ ROUND_LABELS.divisional }}</h3>
                            <div class="flex flex-1 flex-col justify-around gap-6">
                                <BracketGame v-for="(g, i) in bracket.confs[conf].div" :key="i" :game="g"
                                             :winner="g ? shownWinners[g.id] : ''" :readonly="!canPick" :status="statusFor(g)" @pick="pick" />
                            </div>
                        </div>
                        <div class="flex flex-col">
                            <h3 class="mb-4 text-xs font-semibold uppercase tracking-wide text-neutral-400">{{ ROUND_LABELS.conference }}</h3>
                            <div class="flex flex-1 flex-col justify-around">
                            <BracketGame :game="bracket.confs[conf].cf"
                                         :winner="bracket.confs[conf].cf ? shownWinners[bracket.confs[conf].cf.id] : ''"
                                         :readonly="!canPick" :status="statusFor(bracket.confs[conf].cf)" @pick="pick" />
                            </div>
                        </div>
                    </div>
                </section>

                <section class="mx-auto mb-12 max-w-sm">
                    <h2 class="mb-5 text-center text-sm font-semibold uppercase tracking-widest text-neutral-500">{{ ROUND_LABELS.superbowl }}</h2>
                    <BracketGame :game="bracket.sb" :winner="bracket.sb ? shownWinners[bracket.sb.id] : ''"
                                 :readonly="!canPick" :status="statusFor(bracket.sb)" @pick="pick" />
                    <div v-if="bracket.champion" class="mt-8 flex items-center justify-center gap-3 text-white">
                        <TeamLogo :team="bracket.champion.team" size="h-10 w-10" />
                        <span class="text-lg font-semibold">{{ bracket.champion.team }}</span>
                        <span aria-hidden="true">🏆</span>
                    </div>
                </section>
            </template>

            <div v-if="canPick" class="fixed inset-x-0 bottom-0 border-t border-neutral-800 bg-neutral-950/95 px-4 py-3 backdrop-blur">
                <div class="mx-auto flex max-w-3xl items-center justify-between gap-4">
                    <p class="text-sm text-neutral-400">{{ count }} of {{ TOTAL_PICKS }} picks made</p>
                    <button type="button" :disabled="!complete" @click="error = ''; confirmOpen = true"
                            class="rounded-full bg-blue-600 px-6 py-3 font-semibold text-white shadow-lg hover:bg-blue-500 disabled:cursor-not-allowed disabled:opacity-40">
                        Lock in my bracket
                    </button>
                </div>
            </div>

            <ConfirmDialog :open="confirmOpen" title="Lock in your bracket?" confirm-label="Lock in" :busy="submitting"
                           :error="error" @confirm="lockIn" @cancel="confirmOpen = false">
                Your {{ years.year }} playoff bracket will be saved and <strong class="text-white">can't be changed afterward</strong>.
            </ConfirmDialog>
        </template>
    </main>
</template>
