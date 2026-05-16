import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import { pinia } from '@/stores/pinia'
import router from '@/router'
import { onAuthExpired } from '@/services/authEvents'
import { useAuthStore } from '@/stores/auth'
import './style.css'

const app = createApp(App)

app.use(pinia).use(router).use(ElementPlus).mount('#app')

onAuthExpired(() => {
  const authStore = useAuthStore(pinia)
  authStore.logout()

  const currentRoute = router.currentRoute.value
  if (currentRoute.name !== 'login') {
    void router.push({
      name: 'login',
      query: { redirect: currentRoute.fullPath },
    })
  }
})



