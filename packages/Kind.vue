<script setup lang="ts">
import { Package, Utensils, Recycle } from 'lucide-vue-next'
import { kinds } from './store'
defineProps<{ kind: string }>()
</script>
<template>
  <span class="kind" :class="kind"
    ><component
      :is="kind === 'parcel' ? Package : kind === 'food' ? Utensils : Recycle"
      :size="15"
    />{{ kinds[kind] }}</span
  >
</template>
