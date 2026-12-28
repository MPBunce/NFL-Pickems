<script setup>
  import { computed } from 'vue'
  import DivisionPanel from './DivisionPanel.vue'
  import TeamLogo from './TeamLogo.vue'

  const props = defineProps({
    nflSeason: { type: Array, default: () => [] },
  })

  const rows = computed(() => [...props.nflSeason].sort((a, b) => a.division_rank - b.division_rank))
</script>

<template>
  <DivisionPanel v-if="rows.length" :division="rows[0].division.trim()" meta="W - L - T">
    <ul class="divide-y divide-neutral-800 border-t border-neutral-800">
      <li v-for="(team, index) in rows" :key="team.team" class="flex items-center gap-3 px-3 py-2">
        <span class="w-6 text-center text-lg font-semibold tabular-nums text-neutral-400">{{ index + 1 }}</span>
        <TeamLogo :team="team.team" />
        <span class="min-w-0 flex-1 truncate text-white">{{ team.team }}</span>
        <span class="whitespace-nowrap tabular-nums text-neutral-300">{{ team.wins }} - {{ team.losses }} - {{ team.ties }}</span>
      </li>
    </ul>
  </DivisionPanel>
</template>
