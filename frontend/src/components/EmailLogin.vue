<script setup>
  import { ref, computed } from 'vue'
  import { useRoute } from 'vue-router'
  import { authStore, apiError } from '../store/authStore.js'
  import router from '../router/index.js'

  const auth = authStore()
  const route = useRoute()

  const mode = ref('signin') // 'signin' | 'register'
  const name = ref('')
  const email = ref('')
  const password = ref('')
  const error = ref('')
  const busy = ref(false)

  const isRegister = computed(() => mode.value === 'register')

  const switchMode = () => {
    mode.value = isRegister.value ? 'signin' : 'register'
    error.value = ''
  }

  const submit = async () => {
    error.value = ''
    busy.value = true
    try {
      if (isRegister.value) await auth.register(name.value, email.value, password.value)
      else await auth.loginEmail(email.value, password.value)
      const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/')
        ? route.query.redirect : '/SeasonPicks'
      router.push(redirect)
    } catch (e) {
      error.value = apiError(e)
    } finally {
      busy.value = false
    }
  }

  const input = 'w-full rounded-lg border border-neutral-700 bg-neutral-800 px-3 py-2 text-white placeholder-neutral-500'
</script>

<template>
  <form class="w-full space-y-3 text-left" @submit.prevent="submit">
    <div v-if="isRegister">
      <label for="name" class="mb-1 block text-sm text-neutral-300">Name</label>
      <input id="name" v-model="name" type="text" autocomplete="name" maxlength="80" :class="input" placeholder="Your name" />
    </div>
    <div>
      <label for="email" class="mb-1 block text-sm text-neutral-300">Email</label>
      <input id="email" v-model="email" type="email" required autocomplete="email" :class="input" placeholder="you@example.com" />
    </div>
    <div>
      <label for="password" class="mb-1 block text-sm text-neutral-300">Password</label>
      <input id="password" v-model="password" type="password" required minlength="8" maxlength="72"
             :autocomplete="isRegister ? 'new-password' : 'current-password'" :class="input"
             :placeholder="isRegister ? 'At least 8 characters' : 'Your password'" />
    </div>

    <p v-if="error" role="alert" class="text-sm text-rose-400">{{ error }}</p>

    <button type="submit" :disabled="busy"
            class="w-full rounded-full bg-blue-600 px-4 py-2.5 font-semibold text-white hover:bg-blue-500 disabled:opacity-60">
      {{ busy ? 'Please wait…' : isRegister ? 'Create account' : 'Sign in' }}
    </button>

    <p class="text-center text-sm text-neutral-400">
      {{ isRegister ? 'Already have an account?' : 'New here?' }}
      <button type="button" class="font-semibold text-blue-400 hover:text-blue-300" @click="switchMode">
        {{ isRegister ? 'Sign in' : 'Create an account' }}
      </button>
    </p>
  </form>
</template>
