import { defineStore } from 'pinia'
import { authStore } from './authStore'
import axios from "axios"
import { yearStore } from './yearStore'

const base_url = (import.meta.env.VITE_API_URL || '').replace(/\/+$/, '');



export const picksStore = defineStore('picksStore', {
    state: () => {
        return { 
            picks: null
        }
    },
    actions: {
        async getPicks(){ 

            var res
            const auth = authStore()
            const bearerToken = auth.token

            const headers = {
                'Authorization': `Bearer ${bearerToken}`,
            };

            try {
                res = await axios.get(`${base_url}/v1/get/picks/${yearStore().year}`, {headers});
                console.log(res.data)
                this.picks = res.data.picks;
            } catch (error) {
                console.log("Error:", error.message);
                this.picks = []
                return
            }

            return res.data.picks

        },
        async lockInPicks(picks_array){
            
            const auth = authStore()
            const bearerToken = auth.token

            var res

            const headers = {
                'Authorization': `Bearer ${bearerToken}`,
            };
            
            try{
                res = await axios.post(`${base_url}/v1/lockin/picks/${yearStore().year}`, picks_array, {headers})
            
                this.picks = picks_array
            } catch (error){
                console.log(error);
                throw error
            }

            return res.data

        }
    }
})