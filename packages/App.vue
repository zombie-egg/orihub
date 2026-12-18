<script setup lang="ts">
// vue3-vant-mobile App layout adapted for separate builds
import { computed, ref, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import useRouteCache from './routeCache'
import { useUserStore } from './store'
import TabBar from './TabBar.vue'
import Login from './Login.vue'
import AddressBook from './AddressBook.vue'
import Brand from './Brand.vue'
import { role } from './request'
const media = window.matchMedia('(prefers-color-scheme: dark)')
const dark = ref(media.matches)
const update = () => {
  dark.value = media.matches
}
media.addEventListener('change', update)
onUnmounted(() => media.removeEventListener('change', update))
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
  <van-config-provider
    :theme="dark ? 'dark' : 'light'"
    :class="{ 'with-dock': show && !!s.data }"
  >
    <Login v-if="!s.data" />
    <template v-else>
      <div v-if="show" class="mobile-head bar">
        <Brand />
        <button
          v-if="role === 'app'"
          aria-label="选择常用地址"
          class="flex address-trigger"
          @click="s.addressesOpen = true"
        >
          <van-icon name="location-o" size="17" />
          <span v-if="s.selectedAddress" class="addr-short"
            ><span>{{
              s.area(s.selectedAddress.RegionID)?.Name || '区域已关闭'
            }}</span>
            · {{ s.selectedAddress.Building }}
            {{ s.selectedAddress.Room }}</span
          >
          <span v-else>选择常用地址</span>
          <van-icon name="arrow-down" size="12" />
        </button>
        <button v-else class="flex" @click="router.push('/profile')">
          <van-icon name="location-o" size="17" />{{ s.current?.Name }}
        </button>
      </div>
      <van-nav-bar
        v-else
        :title="String(route.meta.title)"
        safe-area-inset-top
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
      <AddressBook v-if="role === 'app' && s.addressesOpen" />
      <TabBar v-if="show" />
    </template>
  </van-config-provider>
</template>
