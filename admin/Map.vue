<script setup lang="ts">
import { computed, ref } from 'vue'
import { Minus, Plus, Scan, LocateFixed } from 'lucide-vue-next'
import { useUserStore } from '../packages/store'
import GeoMap from '../packages/GeoMap.vue'
import { ui } from './model'
const s = useUserStore()
const zoom = ref(1),
  building = ref(''),
  floor = ref(''),
  area = ref(s.current?.ID)
const real = computed({
  get: () => ui.realMap ?? s.data.Regions.some((r) => r.MapPath?.length),
  set: (v: boolean) => {
    ui.realMap = v
  },
})
const nodes = computed<any[]>(() =>
  s.data.Nodes.filter((n) => n.RegionID === area.value),
)
const options = (k: string) =>
  [...new Set(nodes.value.map((n) => n[k]).filter(Boolean))] as string[]
const bots = computed<any[]>(() =>
  s.data.Robots.filter((b) => b.RegionID === area.value),
)
const light = (n: any) =>
  (!building.value || building.value === n.Building) &&
  (!floor.value || floor.value === n.Floor)
function position(b: any) {
  const n = s.node(b.Node),
    t = s.node(b.Next) || n
  const same = bots.value.filter((x) => x.Node === b.Node && x.Next === b.Next)
  const i = same.indexOf(b) - (same.length - 1) / 2
  const p = b.Next
    ? Math.min(1, b.Progress / (t.Parent === n.ID ? t.Seconds : n.Seconds))
    : 0
  return (
    'translate(' +
    ((n.X + (t.X - n.X) * p) * 8 + i * 37) +
    ',' +
    ((n.Y + (t.Y - n.Y) * p) * 4 + 17) +
    ')'
  )
}
const selected = computed(() => bots.value.find((b) => b.ID === ui.robot))
const center = computed(() =>
  selected.value
    ? s.node(selected.value.Node)
    : nodes.value.find(
        (n) => light(n) && n.Building && (floor.value || building.value),
      ),
)
const view = computed(() => {
  const w = 800 / zoom.value,
    h = 400 / zoom.value
  return [
    Math.max(0, Math.min(800 - w, (center.value?.X ?? 50) * 8 - w / 2)),
    Math.max(0, Math.min(400 - h, (center.value?.Y ?? 50) * 4 - h / 2)),
    w,
    h,
  ].join(' ')
})
</script>
<template>
  <section class="card map">
    <div class="bar head" style="height: auto; flex-wrap: wrap; gap: 8px">
      <el-segmented
        v-model="real"
        :options="[
          { label: '模拟拓扑', value: false },
          { label: '高德地图', value: true },
        ]"
      />
      <div class="flex">
        <el-select
          v-if="!s.region"
          v-model="area"
          style="width: 112px"
          @change="
            () => {
              building = ''
              floor = ''
              ui.robot = ''
            }
          "
          ><el-option
            v-for="r in s.data.Regions"
            :key="r.ID"
            :label="r.Name"
            :value="r.ID"
        /></el-select>
        <el-button
          v-if="real"
          type="primary"
          plain
          @click="ui.mapRegion = s.area(area)"
          >地图选区</el-button
        >
        <el-select
          v-if="!real"
          v-model="building"
          clearable
          placeholder="楼栋"
          style="width: 90px"
          ><el-option v-for="b in options('Building')" :key="b" :value="b"
        /></el-select>
        <el-select
          v-if="!real"
          v-model="floor"
          clearable
          placeholder="楼层"
          style="width: 85px"
          ><el-option
            v-for="f in options('Floor')"
            :key="f"
            :value="f"
            :label="f + ' 层'"
        /></el-select>
      </div>
    </div>
    <template v-if="real">
      <GeoMap
        :regions="s.data.Regions"
        :selected="area"
        @select="s.region = $event"
      />
      <div class="legend">
        {{ s.area(area)?.Name }} ·
        {{
          s.area(area)?.MapPath?.length
            ? '点击地图上的区域可切换运营区域'
            : '尚未标注，请点击「地图选区」设置位置'
        }}
      </div>
    </template>
    <div v-else class="canvas">
      <svg
        :viewBox="view"
        width="100%"
        height="100%"
        preserveAspectRatio="xMidYMid meet"
      >
        <defs>
          <pattern
            id="grid"
            width="26"
            height="26"
            patternUnits="userSpaceOnUse"
          >
            <path d="M0 26V0H26" stroke="#dfe8ef" fill="none" />
          </pattern>
          <pattern
            id="trees"
            width="22"
            height="22"
            patternUnits="userSpaceOnUse"
          >
            <circle cx="11" cy="12" r="6" fill="#bddfca" />
            <circle cx="10" cy="10" r="5" fill="#d2ebd8" />
          </pattern>
        </defs>
        <rect width="800" height="400" fill="url(#grid)" />
        <g fill="#dceee2" stroke="#cee7d8">
          <rect x="20" y="13" width="225" height="48" rx="12" />
          <rect x="182" y="146" width="95" height="100" rx="16" />
          <rect x="580" y="160" width="210" height="64" rx="16" />
          <rect x="399" y="290" width="78" height="86" rx="15" />
        </g>
        <path
          fill="url(#trees)"
          d="M24 20h216v35H24zM590 170h191v42H590zM188 150h85v90h-85z"
        />
        <g stroke="white" fill="none" stroke-width="14">
          <path
            d="M0 74H800M0 260H800M286 0V400M489 0V400M606 0V400M0 361H800"
          />
        </g>
        <g
          v-for="n in nodes.filter((n) => n.Parent && s.node(n.Parent))"
          :key="n.ID"
        >
          <path
            v-for="(w, i) in [20, 2.5]"
            :key="w"
            :d="
              'M' +
              n.X * 8 +
              ' ' +
              n.Y * 4 +
              ' L' +
              s.node(n.Parent).X * 8 +
              ' ' +
              s.node(n.Parent).Y * 4
            "
            :stroke="i ? (n.Blocked ? '#f76556' : '#84aaf5') : 'white'"
            :stroke-width="w"
            :stroke-dasharray="i ? '6 5' : ''"
            stroke-linecap="round"
          />
        </g>
        <g
          v-for="n in nodes"
          :key="n.ID"
          :transform="'translate(' + n.X * 8 + ',' + n.Y * 4 + ')'"
          :opacity="light(n) ? 1 : 0.35"
        >
          <g v-if="n.Kind !== 'safe'" transform="translate(-38 -27)">
            <rect width="76" height="39" rx="6" fill="#b7c6d9" />
            <rect
              width="76"
              height="31"
              rx="5"
              y="-2"
              fill="#dfe7f1"
              stroke="#b6c6d9"
            />
            <path d="M6 3H70V23H6Z" fill="#f5f8fc" stroke="#ced8e7" />
            <path
              d="M9 34h58"
              stroke="#849fbd"
              stroke-width="4"
              stroke-dasharray="5 4"
            />
          </g>
          <circle v-else r="9" fill="#fff" stroke="#527ee9" stroke-width="3" />
          <text
            text-anchor="middle"
            :y="n.Kind === 'safe' ? -16 : -9"
            fill="#3b516d"
            font-size="13"
            font-weight="600"
            stroke="#f5f8fc"
            stroke-width="4"
            paint-order="stroke"
          >
            {{ n.Building }} {{ n.Name }}
          </text>
        </g>
        <g
          v-for="b in bots"
          :key="b.ID"
          :transform="position(b)"
          style="cursor: pointer"
          @click="ui.robot = ui.robot === b.ID ? '' : b.ID"
        >
          <title>{{ b.ID }} {{ b.Battery }}% · {{ b.Status }}</title>
          <circle
            v-if="ui.robot === b.ID"
            r="22"
            fill="#235dff33"
            stroke="#235dff"
          />
          <circle
            r="16"
            :fill="
              b.Fault || b.Disabled
                ? '#ee5147'
                : b.Status === '空闲'
                  ? '#0ba985'
                  : '#2463fa'
            "
            stroke="#fff"
            stroke-width="3"
          />
          <rect x="-8" y="-5" width="16" height="12" rx="4" fill="white" />
          <path d="M0 -4v-4m-3 7v3m6-3v3" stroke="#173d78" stroke-width="2" />
        </g>
      </svg>
      <div class="zoom">
        <button aria-label="放大" @click="zoom = Math.min(2.5, zoom + 0.3)">
          <Plus :size="16" /></button
        ><button aria-label="缩小" @click="zoom = Math.max(1, zoom - 0.3)">
          <Minus :size="16" /></button
        ><button
          aria-label="还原"
          @click="
            () => {
              zoom = 1
              ui.robot = ''
            }
          "
        >
          <Scan :size="16" />
        </button>
      </div>
      <div v-if="selected" class="pin">
        <LocateFixed :size="14" /> {{ selected.ID }} · {{ selected.Status }} ·
        {{ selected.Battery }}%
      </div>
    </div>
    <div v-if="!real" class="legend flex">
      <i class="dot" style="color: #0ba985" />空闲
      <i class="dot" style="color: #2463fa" />运行 / 充电
      <i class="dot" style="color: #ee5147" />异常 / 停用
      <span>┄</span> 规划通道
    </div>
  </section>
</template>
