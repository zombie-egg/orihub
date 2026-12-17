<script setup lang="ts">
import {
  computed,
  onBeforeUnmount,
  onMounted,
  ref,
  shallowRef,
  watch,
} from 'vue'
import { Minus, Plus, Scan, Search, X } from 'lucide-vue-next'
import { loadMap } from './amap'
type Point = number[]
type Region = { ID: string; Name: string; MapPath?: Point[] }
const props = defineProps<{
  regions: Region[]
  selected?: string
  draft?: Point[]
  polygon?: boolean
  picker?: boolean
}>()
const emit = defineEmits<{
  select: [id: string]
  pick: [point: Point, place?: string]
}>()
const host = ref<HTMLDivElement>(),
  ready = ref(false),
  error = ref('')
const query = ref(''),
  message = ref(''),
  results = shallowRef<any[]>([])
const editing = computed(() => props.draft !== undefined)
const shapes = computed(() =>
  props.regions.filter(
    (r) =>
      r.MapPath?.length &&
      !(editing.value && !props.picker && r.ID === props.selected),
  ),
)
const home = [110.04, 18.51]
let api: any,
  map: any,
  overlays: any[] = [],
  ticket = 0,
  timer = 0
function reset() {
  if (!map) return
  const selected = shapes.value.find((r) => r.ID === props.selected)
  const path = props.draft?.length
    ? props.draft
    : selected?.MapPath || shapes.value.flatMap((r) => r.MapPath!)
  if (!path.length) return map.setZoomAndCenter(12, home, true)
  if (
    path.length === 1 ||
    path.every((p) => p[0] === path[0][0] && p[1] === path[0][1])
  )
    return map.setZoomAndCenter(17, path[0], true)
  const outline = new api.Polyline({ path: path.map((point) => [...point]) })
  map.setFitView([outline], true, [64, 54, 42, 54], 19)
}
let down: PointerEvent | undefined
function begin(e: PointerEvent) {
  down = editing.value && e.isPrimary && e.button === 0 ? e : undefined
}
function move(e: PointerEvent) {
  if (
    down &&
    Math.hypot(e.clientX - down.clientX, e.clientY - down.clientY) > 5
  )
    down = undefined
}
function end(e: PointerEvent) {
  move(e)
  if (!down || down.pointerId !== e.pointerId || !map || !host.value) return
  down = undefined
  if ((e.target as Element)?.closest('a')) return
  if (props.picker && (e.target as Element)?.closest('.ori-geo-label')) return
  dismiss()
  const rect = host.value.getBoundingClientRect()
  const point = map.containerToLngLat(
    new api.Pixel(e.clientX - rect.left, e.clientY - rect.top),
  )
  emit('pick', [point.getLng(), point.getLat()])
}
function draw() {
  if (!map) return
  if (overlays.length) map.remove(overlays)
  overlays = []
  function add(item: any, id?: string) {
    if (id && !editing.value) item.on('click', () => emit('select', id))
    overlays.push(item)
  }
  function shape(path: Point[], color: string, id?: string) {
    const style = {
      path,
      strokeWeight: 3,
      strokeColor: color,
      bubble: editing.value,
      cursor: editing.value ? 'crosshair' : 'pointer',
    }
    if (path.length >= 3)
      add(
        new api.Polygon({ ...style, fillColor: color, fillOpacity: 0.18 }),
        id,
      )
    if (path.length === 2)
      add(new api.Polyline({ ...style, strokeStyle: 'dashed' }))
  }
  const blue = '#155dfa'
  for (const r of shapes.value) {
    const path = r.MapPath!,
      color = r.ID === props.selected ? blue : '#175869'
    shape(path, color, r.ID)
    const label = document.createElement('div')
    label.className = 'ori-geo-label'
    label.textContent = r.Name
    if (!editing.value || props.picker)
      label.addEventListener('click', () => emit('select', r.ID))
    label.style.backgroundColor = color
    add(
      new api.Marker({
        position: path[0],
        content: label,
        anchor: 'bottom-center',
        offset: new api.Pixel(0, -6),
        bubble: editing.value,
        zIndex: r.ID === props.selected ? 180 : 120,
      }),
      r.ID,
    )
  }
  if (props.draft?.length) {
    shape(props.draft, blue)
    for (const center of props.draft)
      add(
        new api.CircleMarker({
          center,
          radius: props.polygon ? 5 : 9,
          strokeColor: '#fff',
          strokeWeight: 2,
          fillColor: blue,
          fillOpacity: 1,
          bubble: true,
        }),
      )
  }
  if (overlays.length) map.add(overlays)
}
watch(
  () =>
    JSON.stringify([
      shapes.value.map((r) => [r.ID, r.Name, r.MapPath]),
      props.selected,
      props.draft,
      props.polygon,
    ]),
  draw,
)
watch(
  () => [props.selected, shapes.value.map((r) => r.MapPath).join('|')],
  (v, old) => {
    if (!editing.value && (v[0] !== old[0] || v[1] !== old[1])) reset()
  },
)
function dismiss() {
  ticket++
  clearTimeout(timer)
  results.value = []
  message.value = ''
}
function locate(poi: any) {
  dismiss()
  query.value = poi.name
  const point = [poi.location.getLng(), poi.location.getLat()]
  map.setZoomAndCenter(17, point, true)
  if (editing.value && !props.polygon) emit('pick', point, poi.name)
}
function search() {
  dismiss()
  if (!query.value.trim()) return
  const id = ticket
  message.value = '搜索中…'
  timer = window.setTimeout(() => {
    dismiss()
    message.value = '搜索超时，请重试'
  }, 12000)
  new api.PlaceSearch({ pageSize: 5, city: '全国' }).search(
    query.value.trim(),
    (status: string, res: any) => {
      if (id !== ticket) return
      clearTimeout(timer)
      results.value = res?.poiList?.pois?.filter((p) => p.location) || []
      message.value = results.value.length
        ? ''
        : status === 'error'
          ? '搜索不可用，请检查高德授权或网络'
          : '没有找到地点，请换个关键词'
    },
  )
}
async function start() {
  error.value = ''
  try {
    api = await loadMap()
    if (!host.value) return
    map = new api.Map(host.value, {
      center: home,
      zoom: 12,
      resizeEnable: true,
      viewMode: '2D',
      doubleClickZoom: false,
    })
    if (editing.value) map.setDefaultCursor('crosshair')

    draw()
    reset()
    ready.value = true
  } catch (e: any) {
    map?.destroy()
    map = null
    error.value = e instanceof TypeError ? '地图初始化失败，请重试' : e.message
  }
}
onMounted(start)
onBeforeUnmount(() => {
  dismiss()
  map?.destroy()
  map = null
})
</script>
<template>
  <div class="ori-geo">
    <div
      ref="host"
      class="ori-geo-base"
      @pointerdown.capture="begin"
      @pointermove.capture="move"
      @pointerup.capture="end"
      @pointercancel="down = undefined"
    />
    <template v-if="ready">
      <div v-if="editing" class="ori-search" @keydown.esc.stop="dismiss">
        <div>
          <input
            v-model="query"
            placeholder="搜索学校、楼宇或街道"
            maxlength="80"
            @input="dismiss"
            @keydown.enter.prevent="search"
          />
          <button
            v-if="query"
            type="button"
            aria-label="清空搜索"
            @click="
              () => {
                query = ''
                dismiss()
              }
            "
          >
            <X :size="16" />
          </button>
          <button type="button" aria-label="搜索地点" @click="search">
            <Search :size="18" />
          </button>
        </div>
        <section v-if="message || results.length">
          <div v-if="message">{{ message }}</div>
          <button
            v-for="poi in results"
            :key="poi.id"
            type="button"
            @click="locate(poi)"
          >
            <strong>{{ poi.name }}</strong>
            <small>{{ poi.cityname }} {{ poi.adname }} {{ poi.address }}</small>
          </button>
        </section>
      </div>
      <div class="ori-tools">
        <button type="button" aria-label="放大" @click="map.zoomIn()">
          <Plus :size="17" />
        </button>
        <button type="button" aria-label="缩小" @click="map.zoomOut()">
          <Minus :size="17" />
        </button>
        <button type="button" aria-label="还原" @click="reset">
          <Scan :size="17" />
        </button>
      </div>
    </template>
    <div v-else class="ori-loading">
      {{ error || '正在加载高德地图…' }}
      <button v-if="error" type="button" @click="start">重试</button>
    </div>
  </div>
</template>
<style scoped>
.ori-geo {
  position: relative;
  flex: 1;
  min-height: 300px;
  isolation: isolate;
  overflow: hidden;
  background: #edf3f7;
  font-size: 14px;
  color: #233753;
}
.ori-geo-base,
.ori-loading {
  position: absolute;
  inset: 0;
}
.ori-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  background: #edf3f7;
  gap: 8px;
}
.ori-geo button {
  background: white;
  border: 0;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 9px;
  cursor: pointer;
  color: inherit;
  font: inherit;
}
.ori-geo button:hover {
  color: #155dfa;
  background: #f1f6ff;
}
.ori-search,
.ori-tools {
  position: absolute;
  z-index: 200;
}
.ori-tools,
.ori-search > div,
.ori-search section {
  border-radius: 9px;
  background: white;
  overflow: hidden;
  box-shadow: 0 2px 10px #183b6f29;
}
.ori-tools {
  bottom: 28px;
  right: 14px;
}
.ori-tools button + button {
  border-top: 1px solid #edf1f6;
}
.ori-search {
  top: 14px;
  left: 14px;
  width: min(330px, 80%);
}
.ori-search > div {
  display: flex;
  align-items: center;
  padding: 2px 4px 2px 14px;
}
.ori-search input {
  border: none;
  outline: none;
  min-width: 0;
  flex: 1;
  font: inherit;
  color: inherit;
}
.ori-search section {
  margin-top: 6px;
  max-height: 240px;
  overflow: auto;
}
.ori-search section button,
.ori-search section div {
  padding: 10px 14px;
  width: 100%;
  text-align: left;
  align-items: start;
  flex-direction: column;
  gap: 3px;
}
.ori-search small {
  color: #61728c;
}
:deep(.ori-geo-label) {
  position: relative;
  white-space: nowrap;
  color: #fff;
  border-radius: 7px;
  box-shadow: 0 2px 8px #183b6f45;
  padding: 7px 11px;
  font: 600 13px/18px system-ui;
  cursor: pointer;
}
:deep(.ori-geo-label)::after {
  position: absolute;
  content: '';
  width: 10px;
  height: 10px;
  bottom: -5px;
  left: calc(50% - 5px);
  background: inherit;
  transform: rotate(45deg);
}
</style>
