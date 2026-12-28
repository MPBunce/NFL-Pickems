<script setup>
  import { ref, watch, nextTick, onBeforeUnmount } from 'vue'

  const props = defineProps({
    open: Boolean,
    title: String,
    confirmLabel: { type: String, default: 'Confirm' },
    busy: Boolean,
    error: { type: String, default: '' },
  })
  const emit = defineEmits(['confirm', 'cancel'])

  const confirmBtn = ref(null)

  const onKey = (e) => {
    if (e.key === 'Escape' && !props.busy) emit('cancel')
  }

  watch(() => props.open, async (isOpen) => {
    if (isOpen) {
      window.addEventListener('keydown', onKey)
      await nextTick()
      confirmBtn.value?.focus()
    } else {
      window.removeEventListener('keydown', onKey)
    }
  })
  onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div class="absolute inset-0 bg-black/70" @click="!busy && emit('cancel')"></div>
      <div role="dialog" aria-modal="true" aria-labelledby="confirm-title"
           class="relative w-full max-w-md rounded-2xl border border-neutral-700 bg-neutral-900 p-6 shadow-2xl">
        <h2 id="confirm-title" class="text-xl font-semibold text-white">{{ title }}</h2>
        <div class="mt-3 text-sm text-neutral-300"><slot /></div>
        <p v-if="error" role="alert" class="mt-4 rounded-md bg-rose-950/60 px-3 py-2 text-sm text-rose-300">{{ error }}</p>
        <div class="mt-6 flex justify-end gap-3">
          <button type="button" :disabled="busy" @click="emit('cancel')"
                  class="rounded-full px-4 py-2 text-sm font-semibold text-neutral-300 hover:bg-neutral-800 disabled:opacity-50">
            Keep editing
          </button>
          <button ref="confirmBtn" type="button" :disabled="busy" @click="emit('confirm')"
                  class="rounded-full bg-blue-600 px-5 py-2 text-sm font-semibold text-white hover:bg-blue-500 disabled:opacity-60">
            {{ busy ? 'Locking in…' : confirmLabel }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
