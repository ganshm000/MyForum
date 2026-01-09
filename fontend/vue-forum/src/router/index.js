import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '@/stores/user'

const routes = [
  { path: '/', component: () => import('@/views/Home.vue') },
  { path: '/login', component: () => import('@/views/Login.vue') },
  { path: '/register', component: () => import('@/views/Register.vue') },
  { path: '/topics', component: () => import('@/views/TopicList.vue') },
  { path: '/topics/create', component: () => import('@/views/CreateTopic.vue'), meta: { requiresAuth: true } },
  { path: '/topics/:id', component: () => import('@/views/TopicDetail.vue') },
  { path: '/posts/create', component: () => import('@/views/CreatePost.vue'), meta: { requiresAuth: true } },
  { path: '/posts/:id', component: () => import('@/views/PostDetail.vue') },
  { path: '/profile', component: () => import('@/views/Profile.vue'), meta: { requiresAuth: true } },
  // 404
  { path: '/:pathMatch(.*)*', redirect: '/' }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const userStore = useUserStore()
  if (to.meta.requiresAuth && !userStore.token) {
    next('/login')
  } else {
    next()
  }
})

export default router