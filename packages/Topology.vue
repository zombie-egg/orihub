<script setup lang="ts">
import { computed, ref } from 'vue'
import { LocateFixed, Plus, Minus } from 'lucide-vue-next'
import { useUserStore, address } from './store'
const props = defineProps<{
  region: string
  current?: string
  target?: string
  compact?: boolean
}>()
const s = useUserStore()
const nodes = computed(() =>
  s.data.Nodes.filter((n) => n.RegionID === props.region),
)
const edges = computed(() =>
  nodes.value.flatMap((n) => {
    const parent = nodes.value.find((p) => n.Parent === p.ID)
    return parent
      ? [
          {
            id: n.ID,
            d: 'M' + x(parent) + ' ' + y(parent) + ' L' + x(n) + ' ' + y(n),
          },
        ]
      : []
  }),
)
const x = (n: any) => 28 + n.X * 3.04
const y = (n: any) => 18 + n.Y * (props.compact ? 1.15 : 2.56)
const focus = ref(''),
  zoom = ref(1),
  frame = ref<HTMLElement>()
const focused = computed(() => nodes.value.find((n) => n.ID === focus.value))
function reset() {
  zoom.value = 1
  focus.value = ''
  frame.value?.scrollTo(0, 0)
}
</script>
<template>
  <div
    :class="['topology', { compact }]"
    :aria-label="
      current ? '柜体位置 · ' + address(s.node(current)) : '室内拓扑图'
    "
  >
    <div class="map-pan" ref="frame">
      <svg
        v-if="nodes.length"
        :viewBox="compact ? '0 0 360 151' : '0 0 360 292'"
        :style="{ width: zoom * 100 + '%', height: zoom * 100 + '%' }"
      >
        <g
          v-for="(color, i) in [
            'var(--road-edge)',
            'var(--surface)',
            'var(--road)',
          ]"
          :key="color"
          :stroke="color"
          :stroke-width="[17, 14, 1.6][i]"
          :stroke-dasharray="i === 2 ? '3 5' : undefined"
          fill="none"
          stroke-linecap="round"
        >
          <path v-for="line in edges" :key="line.id" :d="line.d" />
        </g>
        <g
          v-for="n in nodes"
          :key="n.ID"
          :transform="'translate(' + x(n) + ' ' + y(n) + ')'"
          @click="!compact && (focus = n.ID)"
        >
          <circle
            r="6"
            stroke="var(--surface)"
            stroke-width="2.5"
            :fill="
              n.Blocked
                ? '#ff6553'
                : n.Kind === 'room'
                  ? 'var(--road)'
                  : 'var(--ink)'
            "
          />
          <g
            v-if="
              !compact &&
              (n.Building ||
                ['hub', 'safe', 'parcel'].includes(n.Kind) ||
                zoom > 1.3)
            "
          >
            <text
              :y="n.ID === target || n.ID === current ? 30 : 21"
              text-anchor="middle"
              fill="var(--ink)"
              stroke="var(--map)"
              stroke-width="4"
              paint-order="stroke"
              font-size="11.5"
            >
              {{ n.Kind === 'room' ? n.Name : n.Building || n.Name }}
            </text>
          </g>
          <circle v-if="!compact" r="21" fill="transparent" />
        </g>
        <g
          v-for="n in nodes.filter((n) => n.ID === target || n.ID === current)"
          :key="'m' + n.ID"
          :transform="'translate(' + x(n) + ' ' + y(n) + ')'"
          pointer-events="none"
          :color="n.ID === current ? '#155dfa' : '#008569'"
        >
          <circle
            r="24"
            pointer-events="none"
            fill="currentColor"
            opacity=".16"
          />
          <circle
            r="15"
            stroke="white"
            stroke-width="2.5"
            fill="currentColor"
          />
          <path
            v-if="n.ID === current"
            d="M-7 -4 0 -8 7 -4 V4 L0 8 -7 4 Z M-7 -4 0 0 7 -4 M0 0V8 M-3 -6 4 -2"
            fill="none"
            stroke="white"
            stroke-linejoin="round"
            stroke-width="1.6"
          />
          <path v-else d="M-7 -1 0 -7 7 -1V6H2V1H-2V6H-7Z" fill="white" />
        </g>
      </svg>
      <p v-else class="empty">暂无室内地图</p>
    </div>
    <div class="map-stamp">{{ s.area(region)?.Name }} · 室内</div>
    <template v-if="!compact">
      <div class="map-tools glass">
        <button aria-label="放大" @click="zoom = Math.min(3, zoom + 0.5)">
          <Plus />
        </button>
        <button aria-label="缩小" @click="zoom = Math.max(1, zoom - 0.5)">
          <Minus />
        </button>
        <button aria-label="还原" @click="reset"><LocateFixed /></button>
      </div>
      <button v-if="focused" class="map-label glass" @click="focus = ''">
        {{ address(focused) }} ×
      </button>
    </template>
  </div>
</template>
