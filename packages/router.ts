// vue3-vant-mobile router with an explicit route manifest per Orihub build
import { createRouter, createWebHistory } from 'vue-router'
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import Vant from 'vant'
import 'vant/lib/index.css'
import NProgress from 'nprogress'
import 'nprogress/nprogress.css'
import useRouteCacheStore from './routeCache'
import App from './App.vue'
import './base.css'
import './mobile.css'
export function mount(routes: any[]) {
  NProgress.configure({ showSpinner: false, parent: '#app' })
  const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    routes: [...routes, { path: '/:all(.*)*', redirect: '/' }],
    scrollBehavior() {
      return { top: 0 }
    },
  })
  router.beforeEach((to) => {
    NProgress.start()
    useRouteCacheStore().addRoute(to)
    document.title = String(to.meta.title) + ' · OriHub'
  })
  router.afterEach(() => NProgress.done())
  createApp(App, { tabs: routes.filter((r) => r.meta.icon) })
    .use(createPinia())
    .use(router)
    .use(Vant)
    .mount('#app')
}
