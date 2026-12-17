import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'
import ElementPlus from 'element-plus'
import zh from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/dist/index.css'
import '../packages/base.css'
import './style.css'
import App from './App.vue'
import { asyncRouterHandle } from './src/asyncRouter'
import { menus } from './model'
const routes: any = menus.map((m) => ({
  ...m,
  meta: { ...m.meta },
  path: '/' + m.name,
  component:
    'view/' +
    (m.name === 'overview'
      ? 'Overview'
      : m.name === 'dispatch'
        ? 'Dispatch'
        : 'Records') +
    '.vue',
}))
asyncRouterHandle(routes)
routes.push({ path: '/:all(.*)*', redirect: '/overview' })
const router = createRouter({ history: createWebHistory('/admin/'), routes })
createApp(App)
  .use(createPinia())
  .use(router)
  .use(ElementPlus, { locale: zh })
  .mount('#app')
