import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import './index.css'
import router from './router'
import GoogleSignInPlugin from "vue3-google-signin"

const myClientId = import.meta.env.VITE_GOOGLE_CLIENT_ID;
const pinia = createPinia()

const app = createApp(App)
    .use(router)
    .use(pinia)

// Without a client ID the Google plugin throws on install; skip it so email sign-in still works.
if (myClientId) {
    app.use(GoogleSignInPlugin, { clientId: myClientId })
}

app.mount('#app')
