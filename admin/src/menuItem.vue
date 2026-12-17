<!-- GVA v2.8.8 menuItem adapted for Orihub -->
<template>
  <el-menu-item
    :index="routerInfo.name"
    :style="{
      height: sideHeight,
    }"
  >
    <el-icon v-if="routerInfo.meta.icon">
      <component :is="routerInfo.meta.icon" />
    </el-icon>
    <template v-else>
      {{ isCollapse ? routerInfo.meta.title[0] : '' }}
    </template>
    <template #title>
      {{ routerInfo.meta.title }}
    </template>
  </el-menu-item>
</template>

<script setup lang="ts">
defineProps<{ routerInfo: any }>()
const sideHeight = '44px',
  isCollapse = false
</script>
