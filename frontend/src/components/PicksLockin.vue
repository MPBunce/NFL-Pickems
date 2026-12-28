<script setup>
  import { reactive, ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
  import { VueDraggableNext } from 'vue-draggable-next'
  import { picksStore } from '../store/picksStore'
  import { yearStore } from '../store/yearStore'
  import { CONFERENCES, DIVISIONS, groupByDivision } from '../utils/teams'
  import DivisionPanel from './DivisionPanel.vue'
  import TeamLogo from './TeamLogo.vue'
  import ConfirmDialog from './ConfirmDialog.vue'

  const props = defineProps({
    regularSeason: Array,
  })
  const emit = defineEmits(['locked'])

  const picksInstance = picksStore()
  const years = yearStore()

  // One editable, ordered list per division.
  const groups = reactive(Object.fromEntries(DIVISIONS.map((d) => [d, []])))
  watch(() => props.regularSeason, (teams) => {
    const grouped = groupByDivision(teams)
    for (const d of DIVISIONS) groups[d] = grouped[d].slice()
  }, { immediate: true })

  const ready = computed(() => DIVISIONS.every((d) => groups[d].length > 0))

  const move = (division, index, delta) => {
    const list = groups[division]
    const to = index + delta
    if (to < 0 || to >= list.length) return
    list.splice(to, 0, list.splice(index, 1)[0])
  }

  // Deadline countdown (the server is what actually enforces it).
  const now = ref(Date.now())
  let timer
  onMounted(() => { timer = setInterval(() => { now.value = Date.now() }, 30000) })
  onBeforeUnmount(() => clearInterval(timer))

  const deadlineText = computed(() => {
    if (!years.lockin.deadline) return ''
    const at = new Date(years.lockin.deadline)
    const ms = at.getTime() - now.value
    const when = at.toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })
    if (ms <= 0) return `Picks closed on ${when}.`
    const mins = Math.floor(ms / 60000)
    const d = Math.floor(mins / 1440), h = Math.floor((mins % 1440) / 60), m = mins % 60
    const left = d > 0 ? `${d}d ${h}h` : h > 0 ? `${h}h ${m}m` : `${m}m`
    return `Picks close ${when} (${left} left).`
  })

  const confirmOpen = ref(false)
  const submitting = ref(false)
  const error = ref('')

  const openConfirm = () => {
    error.value = ''
    confirmOpen.value = true
  }

  const lockin = async () => {
    const year = years.year
    const payload = DIVISIONS.flatMap((d) =>
      groups[d].map((team, i) => ({
        team: team.team,
        division: team.division,
        division_rank: i + 1,
        year,
      }))
    )

    submitting.value = true
    error.value = ''
    try {
      await picksInstance.lockInPicks(payload)
      confirmOpen.value = false
      emit('locked')
    } catch (e) {
      error.value = e?.response?.data?.error || 'Could not lock in your picks. Please try again.'
    } finally {
      submitting.value = false
    }
  }
</script>

<template>
  <div class="mx-auto max-w-[110rem] px-4 pb-4">
    <div class="my-6 text-center">
      <h1 class="text-3xl font-bold text-white">Make your {{ years.year }} picks</h1>
      <p class="mx-auto mt-2 max-w-2xl text-neutral-400">
        Order each division from projected first to last. Drag teams by the handle, or use the arrows.
        Picks can't be changed once you lock them in.
      </p>
      <p v-if="deadlineText" class="mt-2 text-sm font-medium text-amber-300">{{ deadlineText }}</p>
    </div>

    <p v-if="!ready" role="alert" class="rounded-xl border border-neutral-800 bg-neutral-900 p-8 text-center text-neutral-400">
      Team data isn't available right now, so picks can't be made yet. Please try again shortly.
    </p>

    <template v-else>
      <div v-for="conf in CONFERENCES" :key="conf.name" class="mb-8">
        <h2 class="mb-3 text-sm font-semibold uppercase tracking-widest text-neutral-500">{{ conf.name }}</h2>
        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2 2xl:grid-cols-4">
          <DivisionPanel v-for="d in conf.divisions" :key="d" :division="d">
            <VueDraggableNext :list="groups[d]" handle=".drag-handle" :animation="150" ghost-class="opacity-40"
                              class="divide-y divide-neutral-800 border-t border-neutral-800">
              <div v-for="(team, index) in groups[d]" :key="team.team"
                   class="flex items-center gap-3 bg-neutral-900 px-3 py-2">
                <span class="w-6 text-center text-lg font-semibold tabular-nums text-neutral-400">{{ index + 1 }}</span>
                <TeamLogo :team="team.team" />
                <span class="min-w-0 flex-1 truncate text-white">{{ team.team }}</span>
                <div class="flex items-center">
                  <button type="button" :disabled="index === 0" :aria-label="`Move ${team.team} up`"
                          class="rounded p-1.5 text-neutral-400 hover:bg-neutral-800 hover:text-white disabled:opacity-25 disabled:hover:bg-transparent"
                          @click="move(d, index, -1)">
                    <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor"><path d="M10 5l6 8H4z"/></svg>
                  </button>
                  <button type="button" :disabled="index === groups[d].length - 1" :aria-label="`Move ${team.team} down`"
                          class="rounded p-1.5 text-neutral-400 hover:bg-neutral-800 hover:text-white disabled:opacity-25 disabled:hover:bg-transparent"
                          @click="move(d, index, 1)">
                    <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor"><path d="M10 15L4 7h12z"/></svg>
                  </button>
                  <span class="drag-handle cursor-grab touch-none rounded p-1.5 text-neutral-500 hover:text-white active:cursor-grabbing"
                        title="Drag to reorder" aria-hidden="true">
                    <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor"><path d="M0 3h20v2H0V3zm0 6h20v2H0V9zm0 6h20v2H0v-2z"/></svg>
                  </span>
                </div>
              </div>
            </VueDraggableNext>
          </DivisionPanel>
        </div>
      </div>
    </template>

    <div v-if="ready" class="sticky bottom-0 -mx-4 border-t border-neutral-800 bg-neutral-950/95 px-4 py-3 backdrop-blur">
      <div class="mx-auto flex max-w-3xl items-center justify-between gap-4">
        <p class="hidden text-sm text-neutral-400 sm:block">Happy with your order in all 8 divisions?</p>
        <button type="button" @click="openConfirm"
                class="w-full rounded-full bg-blue-600 px-6 py-3 text-base font-semibold text-white shadow-lg hover:bg-blue-500 sm:w-auto">
          Lock in my picks
        </button>
      </div>
    </div>

    <ConfirmDialog :open="confirmOpen" title="Lock in your picks?" confirm-label="Lock in" :busy="submitting"
                   :error="error" @confirm="lockin" @cancel="confirmOpen = false">
      Your {{ years.year }} divisional picks will be saved and <strong class="text-white">can't be changed afterward</strong>.
    </ConfirmDialog>
  </div>
</template>
