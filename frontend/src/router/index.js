import { createRouter, createWebHistory } from 'vue-router'
import { api } from '../api'

const routes = [
  { path: '/', name: 'home', component: () => import('../views/HomeView.vue') },
  { path: '/register', name: 'register', component: () => import('../views/RegisterView.vue') },
  { path: '/login', name: 'login', component: () => import('../views/LoginView.vue') },
  { path: '/totp', name: 'totp', component: () => import('../views/TotpView.vue') },
  { path: '/admin', name: 'admin', component: () => import('../views/AdminView.vue'), meta: { requiresAuth: true } },
  { path: '/u/:username', name: 'public', component: () => import('../views/PublicView.vue') },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('../views/NotFoundView.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to) => {
  if (to.meta.requiresAuth) {
    // La vérification est faite par le store dans AdminView :
    // on laisse passer et on redirige côté composant si /api/me échoue.
    return true
  }
  return true
})

// Réexporté pour que les vues puissent vérifier la session.
export async function fetchSession() {
  try {
    return await api.me()
  } catch {
    return null
  }
}

export default router
