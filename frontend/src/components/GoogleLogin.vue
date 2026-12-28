<script setup lang="ts">
  import { ref } from 'vue';
  import { GoogleSignInButton, type CredentialResponse } from "vue3-google-signin";
  import { useRoute } from 'vue-router';
  import { authStore, apiError } from '../store/authStore.js'
  import router from "../router/index.js";

  const auth = authStore()
  const route = useRoute()
  const error = ref('')
  const busy = ref(false)

  const handleLoginSuccess = async (response: CredentialResponse) => {
    if (!response.credential) return handleLoginError()
    busy.value = true
    error.value = ''
    try {
      await auth.loginGoogle(response.credential)
      const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/')
        ? route.query.redirect : '/SeasonPicks'
      router.push(redirect)
    } catch (e) {
      error.value = apiError(e, "We couldn't sign you in. Please try again.")
    } finally {
      busy.value = false
    }
  };

  const handleLoginError = () => {
    error.value = "Google sign-in failed. Please try again."
  };
</script>

<template>
  <div class="flex flex-col items-center gap-3">
    <GoogleSignInButton
      theme="filled_black"
      size="large"
      shape="pill"
      @success="handleLoginSuccess"
      @error="handleLoginError"
    ></GoogleSignInButton>
    <p v-if="busy" class="text-sm text-neutral-400">Signing you in…</p>
    <p v-if="error" role="alert" class="text-sm text-rose-400">{{ error }}</p>
  </div>
</template>
