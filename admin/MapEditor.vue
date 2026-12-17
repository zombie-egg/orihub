<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { MapPin, Pentagon, Undo2, Trash2 } from 'lucide-vue-next'
import GeoMap from '../packages/GeoMap.vue'
import { useUserStore } from '../packages/store'
import { apply } from './model'
const props = defineProps<{ region: any }>()
const emit = defineEmits<{ close: []; confirm: [points: number[][]] }>()
const s = useUserStore()
const original: number[][] = props.region.MapPath || []
const points = ref(original)
const polygon = ref(original.length >= 3)
const history = ref<{ path: number[][]; mode: boolean }[]>([])
function replace(path: number[][], mode = polygon.value) {
  history.value.push({ path: points.value, mode: polygon.value })
  points.value = path
  polygon.value = mode
}
function undo() {
  const prev = history.value.pop()
  if (prev) {
    points.value = prev.path
    polygon.value = prev.mode
  }
}
function pick(point: number[]) {
  const p = point.map((n) => Number(n.toFixed(6)))
  if (polygon.value) {
    if (points.value.length >= 120)
      return ElMessage.warning('最多圈选 120 个顶点')
    if (points.value.some((q) => q[0] === p[0] && q[1] === p[1])) return
    replace([...points.value, p])
  } else replace([p])
}
const valid = computed(
  () =>
    JSON.stringify(points.value) !== JSON.stringify(original) &&
    (!points.value.length || !polygon.value || points.value.length >= 3),
)
async function save() {
  if (!valid.value) return
  if (props.region.ID) {
    if (
      !(await apply(
        'region-map',
        {
          RegionID: props.region.ID,
          Region: {
            MapPath: points.value,
            MapRevision: props.region.MapRevision,
          },
        },
        points.value.length ? '' : '确认移除该区域的地图标注？',
      ))
    )
      return
  } else emit('confirm', points.value)
  emit('close')
}
</script>
<template>
  <el-dialog
    :model-value="true"
    class="ori-map-dialog"
    append-to-body
    :close-on-click-modal="false"
    :title="'地图选区 · ' + (region.Name || '新增区域')"
    width="min(900px,94vw)"
    top="6vh"
    @close="emit('close')"
  >
    <div class="geo-actions">
      <el-radio-group
        :model-value="polygon"
        @change="replace([], Boolean($event))"
      >
        <el-radio-button :value="false"
          ><MapPin :size="14" /> 选点</el-radio-button
        >
        <el-radio-button :value="true"
          ><Pentagon :size="14" /> 圈选</el-radio-button
        >
      </el-radio-group>
      <div>
        <el-button :disabled="!history.length" @click="undo"
          ><Undo2 :size="14" /> 撤销</el-button
        >
        <el-button :disabled="!points.length" @click="replace([])"
          ><Trash2 :size="14" /> 清空</el-button
        >
      </div>
    </div>
    <GeoMap
      class="geo-edit"
      :regions="s.data.Regions"
      :selected="region.ID"
      :draft="points"
      :polygon="polygon"
      @pick="pick"
    />
    <div class="geo-notes">
      <span>{{
        polygon
          ? '沿边界依次单击，满 3 个顶点自动闭合，可继续加点。'
          : '单击地图或选择搜索结果设置位置，再次选点可替换。'
      }}</span>
      <strong>{{
        polygon
          ? points.length + ' / 120 个顶点'
          : points.length
            ? points[0].join(', ')
            : '未标注'
      }}</strong>
    </div>
    <template #footer>
      <el-button @click="emit('close')">取消</el-button>
      <el-button
        type="primary"
        :loading="s.busy"
        :disabled="!valid"
        @click="save"
        >{{ region.ID ? '保存标注' : '使用标注' }}</el-button
      >
    </template>
  </el-dialog>
</template>
<style scoped>
:global(.ori-map-dialog .el-dialog__body) {
  max-height: calc(88vh - 145px);
  padding: 2px 0;
}

.geo-actions,
.geo-notes {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.geo-actions :deep(svg) {
  vertical-align: middle;
  margin-right: 4px;
}
.geo-edit {
  height: clamp(310px, 52vh, 610px);
  margin: 15px 0 12px;
  border-radius: 10px;
}
.geo-notes {
  font-size: 13px;
  color: #64748b;
}
.geo-notes strong {
  color: #155dfa;
  font-variant-numeric: tabular-nums;
}
</style>
