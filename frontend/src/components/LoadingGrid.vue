<script setup>
  defineProps({ count: { type: Number, default: 8 } })
</script>

<template>
  <div class="grid grid-cols-1 gap-4 lg:grid-cols-2 2xl:grid-cols-4" role="status" aria-live="polite">
    <span class="sr-only">Loading…</span>
    <div v-for="n in count" :key="n" class="animate-pulse overflow-hidden rounded-xl border border-neutral-800 bg-neutral-900">
      <div class="h-12 border-l-4 border-neutral-700 px-4 py-3">
        <div class="h-5 w-28 rounded bg-neutral-800"></div>
      </div>
      <div v-for="r in 4" :key="r" class="flex items-center gap-3 border-t border-neutral-800 px-4 py-3">
        <div class="h-5 w-5 rounded bg-neutral-800"></div>
        <div class="h-10 w-10 rounded-full bg-neutral-800"></div>
        <div class="h-4 w-40 rounded bg-neutral-800"></div>
      </div>
    </div>
  </div>
</template>
