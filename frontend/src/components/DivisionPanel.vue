<script setup>
  import { computed } from 'vue'

  const props = defineProps({
    division: { type: String, required: true },
    meta: { type: String, default: '' },
  })

  const isAfc = computed(() => props.division.startsWith('AFC'))
</script>

<template>
  <section class="overflow-hidden rounded-xl border border-neutral-800 bg-neutral-900 shadow-lg">
    <header class="flex items-center justify-between gap-3 border-l-4 px-4 py-3"
            :class="isAfc ? 'border-red-500' : 'border-blue-500'">
      <h2 class="text-lg font-semibold text-white">{{ division }}</h2>
      <span v-if="meta" class="text-sm text-neutral-400">{{ meta }}</span>
    </header>
    <slot />
  </section>
</template>
