<script setup lang="ts">
// Adapted from vue3-vant-mobile TabBar
import { ref } from 'vue'
defineProps<{ tabs: any[] }>()
const active = ref(0)
</script>
<template>
  <van-tabbar v-model="active" placeholder route safe-area-inset-bottom>
    <van-tabbar-item
      v-for="t in tabs"
      :key="t.path"
      replace
      :to="t.path"
      :icon="t.meta.icon"
      >{{ t.meta.title }}</van-tabbar-item
    >
  </van-tabbar>
</template>
