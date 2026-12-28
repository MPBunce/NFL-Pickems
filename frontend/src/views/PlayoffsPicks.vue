<script setup>
    import Navbar from '../components/Navbar.vue';
</script>

<template>
    <Navbar/>

    <main class="mx-auto max-w-xl px-4 py-24 text-center">
        <h1 class="text-3xl font-bold text-white">Playoff picks</h1>
        <p class="mt-3 text-neutral-400">Playoff predictions are coming soon. Check back once the regular season wraps up.</p>
        <router-link to="/SeasonPicks" class="mt-8 inline-block rounded-full bg-blue-600 px-6 py-3 font-semibold text-white hover:bg-blue-500">
            Back to my picks
        </router-link>
    </main>
</template>
