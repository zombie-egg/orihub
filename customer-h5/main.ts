import { mount } from '../packages/router'
import Home from './Home.vue'
import Orders from '../packages/Orders.vue'
import Service from './Service.vue'
import Profile from '../packages/Profile.vue'
import Track from '../packages/Track.vue'
mount([
  {
    path: '/',
    name: 'home',
    component: Home,
    meta: { title: '首页', icon: 'wap-home-o' },
  },
  {
    path: '/orders',
    name: 'orders',
    component: Orders,
    meta: { title: '我的订单', icon: 'orders-o' },
  },
  {
    path: '/profile',
    name: 'profile',
    component: Profile,
    meta: { title: '我的', icon: 'user-o' },
  },
  { path: '/parcel', component: Service, meta: { title: '快递代取' } },
  { path: '/waste', component: Service, meta: { title: '垃圾收运' } },
  { path: '/orders/:id', component: Track, meta: { title: '配送追踪' } },
])
