<script setup>
  import { computed } from 'vue'
  import DivisionPanel from './DivisionPanel.vue'
  import TeamLogo from './TeamLogo.vue'

  // picks: the user's picks for one division; nflSeason: the actual standings for that division.
  const props = defineProps({
    picks: { type: Array, default: () => [] },
    nflSeason: { type: Array, default: () => [] },
  })

  const division = computed(() => props.nflSeason[0]?.division?.trim() || props.picks[0]?.division?.trim() || '')

  const rows = computed(() =>
    [...props.picks]
      .sort((a, b) => a.division_rank - b.division_rank)
      .map((p) => {
        const actual = props.nflSeason.find((t) => t.team === p.team)?.division_rank
        return { ...p, actual, correct: actual != null && actual === p.division_rank }
      })
  )

  const correctCount = computed(() => rows.value.filter((r) => r.correct).length)
</script>

<template>
  <DivisionPanel v-if="rows.length" :division="division" :meta="`${correctCount}/${rows.length} correct`">
    <ul class="divide-y divide-neutral-800 border-t border-neutral-800">
      <li v-for="row in rows" :key="row.team" class="flex items-center gap-3 px-3 py-2">
        <span class="w-6 text-center text-lg font-semibold tabular-nums text-neutral-400">{{ row.division_rank }}</span>
        <TeamLogo :team="row.team" />
        <span class="min-w-0 flex-1 truncate text-white">{{ row.team }}</span>
        <span v-if="row.actual != null"
              class="flex items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-1 text-sm font-medium"
              :class="row.correct ? 'bg-emerald-900/60 text-emerald-300' : 'bg-rose-900/60 text-rose-300'">
          <span aria-hidden="true">{{ row.correct ? '✓' : '✗' }}</span>
          <span>{{ row.correct ? 'Correct' : `Actual: ${row.actual}` }}</span>
        </span>
        <span v-else class="whitespace-nowrap text-sm text-neutral-500">Pending</span>
      </li>
    </ul>
  </DivisionPanel>
</template>
