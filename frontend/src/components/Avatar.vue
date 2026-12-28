<script setup>
  import { computed, ref, watch } from 'vue'

  const props = defineProps({
    name: { type: String, default: '' },
    src: { type: String, default: '' },
    size: { type: String, default: 'h-10 w-10' },
  })

  const failed = ref(false)
  watch(() => props.src, () => { failed.value = false })

  const initials = computed(() =>
    (props.name || '?').trim().split(/\s+/).map((w) => w[0]).slice(0, 2).join('').toUpperCase()
  )
</script>

<template>
  <img v-if="src && !failed" :src="src" alt="" referrerpolicy="no-referrer" loading="lazy"
       :class="[size, 'shrink-0 rounded-full object-cover']" @error="failed = true" />
  <span v-else aria-hidden="true"
        :class="[size, 'shrink-0 grid place-items-center rounded-full bg-neutral-700 text-sm font-semibold text-neutral-100']">
    {{ initials }}
  </span>
</template>
