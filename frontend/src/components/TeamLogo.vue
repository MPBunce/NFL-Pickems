<script setup>
  import { computed } from 'vue'
  import { teamLogo } from '../utils/teams'

  const props = defineProps({
    team: { type: String, required: true },
    size: { type: String, default: 'h-10 w-10' },
  })

  const src = computed(() => teamLogo(props.team))
  const initials = computed(() => props.team.split(' ').map((w) => w[0]).slice(-2).join(''))
</script>

<template>
  <!-- The team name is always rendered next to the logo, so the image is decorative. -->
  <img v-if="src" :src="src" alt="" loading="lazy" :class="[size, 'shrink-0 object-contain']" />
  <span v-else aria-hidden="true"
        :class="[size, 'shrink-0 grid place-items-center rounded-full bg-neutral-700 text-xs font-semibold text-neutral-200']">
    {{ initials }}
  </span>
</template>
