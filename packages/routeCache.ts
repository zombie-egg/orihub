import { defineStore } from 'pinia'
import type { RouteRecordName } from 'vue-router'
import { ref } from 'vue'
import type { RouteLocationNormalized as EnhancedRouteLocation } from 'vue-router'

const useRouteCacheStore = defineStore('route-cache', () => {
  const routeCaches = ref<RouteRecordName[]>([])

  const addRoute = (route: EnhancedRouteLocation) => {
    if (!route.name || routeCaches.value.includes(route.name)) return

    if (route?.meta?.keepAlive) routeCaches.value.push(route.name)
  }

  return {
    routeCaches,
    addRoute,
  }
})

export default useRouteCacheStore
