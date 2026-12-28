<script setup>
  import TeamLogo from './TeamLogo.vue'

  // game: { id, a, b } with a/b = { seed, team }, or null while earlier rounds are undecided.
  // status: 'correct' | 'wrong' | null, shown on the picked team (read-only view).
  const props = defineProps({
    game: { type: Object, default: null },
    winner: { type: String, default: '' },
    readonly: Boolean,
    status: { type: String, default: null },
  })
  const emit = defineEmits(['pick'])

  const sides = (g) => [g.a, g.b]
</script>

<template>
  <div class="w-full rounded-lg border border-neutral-800 bg-neutral-900">
    <div v-if="!game" class="px-4 py-8 text-center text-xs text-neutral-500">Waiting for earlier picks</div>
    <div v-else class="divide-y divide-neutral-800">
      <button v-for="side in sides(game)" :key="side.team" type="button" :disabled="readonly"
              :aria-pressed="winner === side.team" @click="emit('pick', game.id, side.team)"
              class="flex w-full items-center gap-3 px-4 py-3.5 text-left transition-colors first:rounded-t-lg last:rounded-b-lg"
              :class="[
                winner === side.team
                  ? (status === 'wrong' ? 'bg-rose-900/50' : status === 'correct' ? 'bg-emerald-900/50' : 'bg-blue-900/60')
                  : (readonly ? 'opacity-50' : 'hover:bg-neutral-800'),
                readonly ? 'cursor-default' : 'cursor-pointer',
              ]">
        <span class="w-4 text-center text-xs font-semibold tabular-nums text-neutral-500">{{ side.seed }}</span>
        <TeamLogo :team="side.team" size="h-7 w-7" />
        <span class="min-w-0 flex-1 truncate text-sm text-white">{{ side.team }}</span>
        <span v-if="winner === side.team" class="text-sm font-semibold"
              :class="status === 'wrong' ? 'text-rose-300' : status === 'correct' ? 'text-emerald-300' : 'text-blue-300'"
              :aria-label="status === 'correct' ? 'Correct' : status === 'wrong' ? 'Wrong' : 'Your pick'">
          {{ status === 'wrong' ? '✗' : '✓' }}
        </span>
      </button>
    </div>
  </div>
</template>
