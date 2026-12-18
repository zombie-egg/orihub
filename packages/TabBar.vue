<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  House,
  ListChecks,
  UserRound,
  PackageOpen,
  ReceiptText,
  Wallet,
} from 'lucide-vue-next'
import { role } from './request'
const route = useRoute(),
  router = useRouter()
const items =
  role === 'app'
    ? [
        { path: '/', title: '首页', icon: House },
        { path: '/orders', title: '订单', icon: ReceiptText },
        { path: '/profile', title: '我的', icon: UserRound },
      ]
    : [
        { path: '/', title: '接单', icon: PackageOpen },
        { path: '/tasks', title: '任务', icon: ListChecks },
        { path: '/earnings', title: '收益', icon: Wallet },
        { path: '/profile', title: '我的', icon: UserRound },
      ]
const index = computed(() => items.findIndex((t) => route.path === t.path))
</script>
<template>
  <nav
    class="van-tabbar dock"
    aria-label="主导航"
    :style="{ '--count': items.length, '--index': index }"
  >
    <button
      v-for="t in items"
      :key="t.path"
      class="van-tabbar-item"
      :aria-current="t.path === route.path ? 'page' : undefined"
      @click="router.replace(t.path)"
    >
      <component
        :is="t.icon"
        :size="23"
        :stroke-width="t.path === route.path ? 2.35 : 1.85"
        aria-hidden="true"
      />{{ t.title }}
    </button>
  </nav>
</template>
