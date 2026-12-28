<script setup>
    import Navbar from '../components/Navbar.vue';
    import GoogleLogin from '../components/GoogleLogin.vue';
    import EmailLogin from '../components/EmailLogin.vue';
    import logo from '../assets/NFL.png';

    const googleEnabled = !!import.meta.env.VITE_GOOGLE_CLIENT_ID;
</script>

<template>
    <Navbar/>

    <main class="min-h-screen flex items-center justify-center px-4 pt-24 pb-12">
        <div class="w-full max-w-md rounded-2xl bg-neutral-900 border border-neutral-800 shadow-2xl p-8 text-center">
            <img :src="logo" alt="" class="w-16 mx-auto mb-4">
            <h1 class="text-2xl font-bold text-white">Welcome to NFL Pickems</h1>
            <p class="mt-2 text-neutral-400 text-sm">
                Sign in to lock in your divisional standings picks and join the leaderboard.
            </p>

            <div v-if="googleEnabled" class="mt-8 flex justify-center">
                <GoogleLogin/>
            </div>

            <div v-if="googleEnabled" class="my-6 flex items-center gap-3 text-xs uppercase tracking-wider text-neutral-500">
                <span class="h-px flex-1 bg-neutral-800"></span>
                or use email
                <span class="h-px flex-1 bg-neutral-800"></span>
            </div>

            <div :class="googleEnabled ? '' : 'mt-8'"><EmailLogin/></div>

            <p v-if="googleEnabled" class="mt-6 text-xs text-neutral-500">
                Signing in with Google using the same email as an existing account links them together.
            </p>
        </div>
    </main>
</template>
