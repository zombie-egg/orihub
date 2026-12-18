<script setup lang="ts">
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
import {
  MapPin,
  MapPinned,
  Plus,
  PencilLine,
  ChevronLeft,
  ChevronRight,
  CircleCheck,
  Trash2,
  Building2,
} from 'lucide-vue-next'
import { showConfirmDialog, showFailToast, showSuccessToast } from 'vant'
import { useUserStore } from './store'
import { post } from './request'
import GeoMap from './GeoMap.vue'

// Some mobile browsers resize only the visual viewport when the keyboard opens.
const viewport = window.visualViewport
const sheetStyle = ref<Record<string, string>>({})
function fitSheet() {
  if (!viewport || viewport.scale !== 1) return
  const inset = Math.max(
    0,
    window.innerHeight - viewport.height - viewport.offsetTop,
  )
  sheetStyle.value =
    window.innerHeight - viewport.height > 80
      ? {
          bottom: inset + 'px',
          minHeight: '0',
          maxHeight: Math.floor(viewport.height * 0.96) + 'px',
        }
      : {}
}
function resizeSheet() {
  fitSheet()
  requestAnimationFrame(() => {
    const field = document.activeElement
    if (!field?.matches('.address-book input')) return
    const panel = field.closest('.sheet-body')
    if (!panel) return
    const outer = panel.getBoundingClientRect()
    const inner = field.getBoundingClientRect()
    if (inner.bottom > outer.bottom || inner.top < outer.top)
      panel.scrollTop +=
        inner.top - outer.top - (outer.height - inner.height) / 2
  })
}
onMounted(() => {
  fitSheet()
  viewport?.addEventListener('resize', resizeSheet)
  viewport?.addEventListener('scroll', fitSheet)
})
onBeforeUnmount(() => {
  viewport?.removeEventListener('resize', resizeSheet)
  viewport?.removeEventListener('scroll', fitSheet)
})
const s = useUserStore()
const outside = '机器人暂未部署该区域，敬请期待'
const step = ref<'list' | 'form' | 'map'>('list')
const draft = ref<any>({})
const tip = ref('')
const keyword = ref('')
const active = computed(() => s.area(draft.value.RegionID))
const available = (id: string) => s.data.ServiceRegions.includes(id)
const buildings = computed<string[]>(() =>
  available(draft.value.RegionID)
    ? s.data.ServiceBuildings?.[draft.value.RegionID] || []
    : [],
)
const items = computed(() =>
  s.data.Addresses.filter((a) =>
    [s.area(a.RegionID)?.Name, a.Place, a.Building, a.Room]
      .join(' ')
      .toLowerCase()
      .includes(keyword.value.trim().toLowerCase()),
  ),
)
const currentTitle = computed(() =>
  step.value === 'list'
    ? '选择常用地址'
    : step.value === 'map'
      ? '选择所在区域'
      : draft.value.ID
        ? '编辑地址'
        : '新增地址',
)
let sequence = 0
function back() {
  sequence++
  tip.value = ''
  if (step.value === 'list') s.addressesOpen = false
  else step.value = step.value === 'map' ? 'form' : 'list'
}
function edit(a?: any, map = false) {
  draft.value = a
    ? { ...a }
    : {
        RegionID: available(s.region) ? s.region : '',
        Building: '',
        Room: '',
        Floor: '',
        Place: '',
        Pin: [],
      }
  tip.value = ''
  step.value = map ? 'map' : 'form'
}
function region(id: string, pin: number[][] = [], place = '') {
  sequence++
  if (!available(id)) {
    tip.value = outside
    return
  }
  if (draft.value.RegionID !== id)
    Object.assign(draft.value, { Building: '', Room: '', Floor: '' })
  Object.assign(draft.value, { RegionID: id, Pin: pin, Place: place })
  tip.value = ''
  step.value = 'form'
}
async function locate(p: number[], place = '') {
  const ticket = ++sequence
  const Pin = [p]
  tip.value = '正在确认服务范围…'
  try {
    const id = await post('auth/locate', { Address: { Pin } })
    if (ticket === sequence) region(id, Pin, place)
  } catch (e: any) {
    if (ticket === sequence) tip.value = e.message
  }
}
async function choose(a: any) {
  if (!a.Available) {
    showFailToast(outside)
    return
  }
  if (
    a.Selected ||
    (await s.run(
      () => post('auth/address-select', { ID: a.ID }),
      showFailToast,
    ))
  )
    s.addressesOpen = false
}
async function save() {
  if (!active.value || !available(draft.value.RegionID)) {
    tip.value = outside
    return
  }
  if (!draft.value.Building.trim() || !draft.value.Room.trim()) {
    tip.value = '请填写楼栋和房间号'
    return
  }
  const { ID, RegionID, Building, Floor, Room, Place, Pin } = draft.value
  if (
    await s.run(
      () =>
        post('auth/address', {
          Address: { ID, RegionID, Building, Floor, Room, Place, Pin },
        }),
      (msg) => (tip.value = msg),
    )
  ) {
    s.addressesOpen = false
    showSuccessToast('已保存并使用该地址')
  }
}
async function erase() {
  if (
    !(await showConfirmDialog({
      title: '删除这个地址？',
      message: '已提交的订单不受影响。',
      confirmButtonText: '删除',
      confirmButtonColor: '#e34b42',
    }).catch(() => false))
  )
    return
  if (
    await s.run(
      () => post('auth/address-delete', { ID: draft.value.ID }),
      showFailToast,
    )
  )
    back()
}
</script>
<template>
  <van-popup
    :show="true"
    position="bottom"
    round
    class="address-book"
    :style="sheetStyle"
    @click-overlay="s.addressesOpen = false"
  >
    <header class="bar">
      <button
        type="button"
        :aria-label="step === 'list' ? '关闭地址簿' : '返回'"
        @click="back"
      >
        <van-icon v-if="step === 'list'" name="cross" size="20" /><ChevronLeft
          v-else
          :size="22"
        />
      </button>
      <h2>{{ currentTitle }}</h2>
      <button
        v-if="step === 'form' && draft.ID"
        type="button"
        aria-label="删除地址"
        @click="erase"
      >
        <Trash2 :size="18" /></button
      ><span v-else />
    </header>
    <div class="sheet-body">
      <template v-if="step === 'list'">
        <div class="bar search-row">
          <van-search
            v-model="keyword"
            shape="round"
            placeholder="搜索区域、楼栋或房间"
            class="grow"
          />
          <button class="flex link" @click="edit(undefined, true)">
            <MapPinned :size="17" />地图选址
          </button>
        </div>
        <div class="bar subtitle">
          <b>常用地址</b><small>{{ s.data.Addresses.length }} 个地址</small>
        </div>
        <div
          v-for="a in items"
          :key="a.ID"
          :class="['saved', { 'is-selected': a.Selected }]"
        >
          <button class="flex grow use" @click="choose(a)">
            <CircleCheck v-if="a.Selected" :size="20" color="#205fff" /><MapPin
              v-else
              :size="20"
              color="#8694ac"
            />
            <span class="grow">
              <span class="site"
                >{{ s.area(a.RegionID)?.Name || '区域已关闭'
                }}<em v-if="a.Selected">当前</em></span
              >
              <strong
                >{{ a.Building }} {{ a.Floor ? a.Floor + '层' : '' }}
                {{ a.Room }}</strong
              >
              <small v-if="a.Place">{{ a.Place }}</small>
              <small v-if="!a.Available" class="warn">{{ outside }}</small>
              <small v-else-if="!a.Destination" class="warn"
                >该楼栋暂未开通配送</small
              >
            </span>
          </button>
          <button
            class="edit"
            :aria-label="'编辑地址 ' + a.Building + ' ' + a.Room"
            @click="edit(a)"
          >
            <PencilLine :size="18" />
          </button>
        </div>
        <van-empty
          v-if="!items.length"
          image-size="84"
          :description="keyword ? '未找到匹配的地址' : '还没有常用地址'"
        />
      </template>
      <template v-else-if="step === 'form'">
        <div class="fields">
          <button
            class="bar area"
            @click="
              () => {
                step = 'map'
                tip = ''
              }
            "
          >
            <MapPin color="#205fff" :size="21" />
            <span class="grow"
              ><strong>{{ active?.Name || '选择所在区域' }}</strong
              ><small>{{
                draft.Place ||
                (draft.Pin?.length ? '已在地图上选点' : '搜索地点或地图选点')
              }}</small></span
            >
            <span class="link">地图选址</span><ChevronRight :size="16" />
          </button>
          <van-field
            v-model="draft.Building"
            label="楼栋"
            maxlength="40"
            placeholder="如 A栋、创新B栋"
          />
          <van-field
            v-model="draft.Floor"
            label="楼层"
            maxlength="12"
            placeholder="选填，如 3"
          />
          <van-field
            v-model="draft.Room"
            label="房间号"
            maxlength="40"
            placeholder="如 301"
          />
        </div>
        <div v-if="buildings.length" class="building-options">
          <div class="flex"><Building2 :size="15" />已开通配送的楼栋</div>
          <div class="flex wrap">
            <button
              v-for="building in buildings"
              :key="building"
              :class="{ chosen: draft.Building === building }"
              :aria-pressed="draft.Building === building"
              @click="draft.Building = building"
            >
              {{ building }}
            </button>
          </div>
        </div>
        <small class="explain"
          >已开通楼栋的所有房间均可配送，直接填房间号即可。</small
        >
      </template>
      <template v-else>
        <GeoMap
          class="pick-map"
          picker
          :draft="draft.Pin || []"
          :regions="s.data.Regions"
          :selected="draft.RegionID"
          @pick="locate"
          @select="(id) => region(id, [s.area(id).MapPath[0]])"
        />
        <div role="status" class="notice" :class="{ warn: tip }">
          {{ tip || '搜索地点、点选地图，或从下方选择区域' }}
        </div>
        <div class="regions">
          <button
            v-for="r in s.data.Regions"
            :key="r.ID"
            class="bar"
            @click="region(r.ID)"
          >
            <MapPin :size="17" color="#205fff" /><b class="grow">{{ r.Name }}</b
            ><small>{{
              !available(r.ID)
                ? '暂未部署'
                : r.MapPath?.length
                  ? '已开通'
                  : '地图待标注'
            }}</small>
            <ChevronRight :size="16" />
          </button>
        </div>
      </template>
    </div>
    <div v-if="step !== 'map'" class="foot">
      <p v-if="tip" class="warn">{{ tip }}</p>
      <van-button v-if="step === 'list'" type="primary" block @click="edit()"
        ><Plus :size="18" /> 新增地址</van-button
      >
      <van-button v-else type="primary" block :loading="s.busy" @click="save"
        >保存并使用</van-button
      >
    </div>
  </van-popup>
</template>
<style scoped>
.address-book {
  background: var(--page);
  display: flex;
  flex-direction: column;
  max-height: 92vh;
  max-height: min(94dvh, calc(100dvh - env(safe-area-inset-top)));
  min-height: min(62dvh, 560px);
  color: var(--ink);
  padding-bottom: env(safe-area-inset-bottom);
}
.address-book header {
  background: var(--surface);
  padding: 6px var(--page-pad);
  flex: none;
  display: grid;
  grid-template-columns: 44px 1fr 44px;
  text-align: center;
}
header button,
.edit {
  height: 44px;
  color: var(--dim);
}
.sheet-body {
  min-height: 0;
  overflow-y: auto;
  flex: 1;
  overscroll-behavior: contain;
}
.search-row {
  background: var(--surface);
  padding: 0 16px 14px;
  gap: 13px;
}
.search-row .van-search {
  padding: 0;
}
.search-row button {
  gap: 4px;
  font-size: 13px;
}
.subtitle {
  margin: 18px 17px 10px;
}
.saved,
.fields,
.regions {
  margin: 0 var(--page-pad) var(--stack-gap);
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: var(--radius);
  overflow: hidden;
}
.saved {
  display: flex;
  align-items: center;
}
.is-selected {
  border-color: var(--blue);
  background: var(--accent-fill);
}
.use {
  padding: var(--card-pad) 0 var(--card-pad) var(--page-pad);
  text-align: left;
  gap: 12px;
}
.site {
  font-size: 13px;
  color: var(--dim);
}
.site em {
  font-size: 11px;
  color: var(--blue);
  background: var(--accent-fill);
  padding: 3px 6px;
  font-style: normal;
  margin-left: 8px;
  border-radius: 5px;
}
strong {
  display: block;
  font-size: clamp(14px, 4vw, 17px);
  margin-top: 6px;
  overflow-wrap: anywhere;
}
.saved small,
.area small {
  display: block;
  margin-top: 4px;
  overflow-wrap: anywhere;
}
.edit {
  width: 48px;
  border-left: 1px solid var(--line);
}
.fields {
  margin-top: 14px;
}
.area {
  width: 100%;
  padding: 16px;
  text-align: left;
  border-bottom: 1px solid var(--line);
}
.area strong {
  margin: 0;
}
.area .link {
  font-size: 13px;
}
.building-options,
.explain {
  margin: var(--stack-gap) var(--page-pad);
  display: block;
  line-height: 1.6;
}
.building-options > div:first-child {
  font-size: 13px;
  color: var(--dim);
  margin-bottom: 10px;
}
.building-options button {
  min-height: 44px;
  padding: 8px 12px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 9px;
  font-size: 13px;
}
.building-options .chosen {
  color: var(--blue);
  border-color: var(--blue);
  background: var(--accent-fill);
}
.foot {
  flex: none;
  background: var(--surface);
  padding: var(--stack-gap) var(--page-pad);
  border-top: 1px solid var(--line);
}
.warn {
  color: var(--alert);
}
.foot p {
  margin-bottom: 10px;
}
.notice {
  padding: var(--stack-gap) var(--page-pad);
  font-size: 13px;
}
.regions button {
  padding: 15px;
  width: 100%;
  text-align: left;
}
.regions button + button {
  border-top: 1px solid var(--line);
}
.pick-map {
  height: 44dvh;
  min-height: min(250px, 54dvh);
}
</style>
