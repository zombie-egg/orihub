import { mount } from '../packages/router'
import Hall from './Hall.vue'
import Earnings from './Earnings.vue'
import Orders from '../packages/Orders.vue'
import Profile from '../packages/Profile.vue'
import Track from '../packages/Track.vue'
mount([
  {
    path: '/',
    name: 'home',
    component: Hall,
    meta: { title: '任务大厅', icon: 'apps-o' },
  },
  {
    path: '/tasks',
    name: 'tasks',
    component: Orders,
    meta: { title: '我的任务', icon: 'orders-o' },
  },
  {
    path: '/earnings',
    name: 'earnings',
    component: Earnings,
    meta: { title: '收益', icon: 'balance-o' },
  },
  {
    path: '/profile',
    name: 'profile',
    component: Profile,
    meta: { title: '我的', icon: 'user-o' },
  },
  { path: '/tasks/:id', component: Track, meta: { title: '任务详情' } },
])
