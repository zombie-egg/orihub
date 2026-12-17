<script setup lang="ts">
// vue3-vant-mobile App layout adapted for separate builds
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import useRouteCache from './routeCache'
import { useUserStore } from './store'
import TabBar from './TabBar.vue'
import Login from './Login.vue'
import Brand from './Brand.vue'
import { role } from './request'
const props = defineProps<{ tabs: any[] }>()
const route = useRoute(),
  router = useRouter(),
  s = useUserStore()
const show = computed(() => props.tabs.some((t) => t.path === route.path))
const keepAliveRouteNames = computed(
  () => useRouteCache().routeCaches as string[],
)
</script>
<template>
  <van-config-provider theme="light">
    <Login v-if="!s.data" />
    <template v-else>
      <div v-if="show" class="mobile-head bar">
        <Brand /><button class="flex" @click="router.push('/profile')">
          <van-icon name="location-o" size="17" />{{
            s.current?.Name || '选择区域'
          }}<van-icon v-if="role === 'app'" name="arrow" size="12" />
        </button>
      </div>
      <van-nav-bar
        v-else
        :title="String(route.meta.title)"
        left-arrow
        fixed
        placeholder
        @click-left="
          router.options.history.state.back
            ? router.back()
            : router.replace('/')
        "
      />
      <van-notice-bar v-if="s.error" :text="s.error" left-icon="warning-o" />
      <router-view v-slot="{ Component }"
        ><section class="app-wrapper">
          <keep-alive :include="keepAliveRouteNames"
            ><component :is="Component" :key="route.fullPath"
          /></keep-alive></section
      ></router-view>
      <div class="sync">
        <i :class="['dot', s.live ? 'green' : 'orange']" />
        {{ s.live ? '实时更新' : '轮询同步' }} {{ s.time }} · 模拟环境
      </div>
      <TabBar v-if="show" :tabs="tabs" />
    </template>
  </van-config-provider>
</template>
