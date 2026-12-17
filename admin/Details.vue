<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessageBox } from 'element-plus'
import { useUserStore, address, clock, tone, finished } from '../packages/store'
import { get } from '../packages/request'
import Kind from '../packages/Kind.vue'
import { apply, ui, warn } from './model'
const s = useUserStore(),
  o = computed<any>(() => s.all.find((x) => x.ID === ui.id)),
  events = ref<any[]>([])
const f = reactive({
  Tail: '',
  External: '',
  Weight: 500,
  Robot: '',
  Count: o.value?.Count || 1,
})
const route = computed(() =>
  s.data.Routes.find((r) => r.Cabinet === o.value.Cabinet),
)
async function cancelOrder() {
  const order = o.value
  const answer = await ElMessageBox.prompt(
    '请填写取消原因，客户可查看该原因。',
    '确认取消订单？',
    {
      inputPlaceholder: '请输入原因（最多 120 字）',
      inputValidator: (v: string) =>
        (!!v?.trim() && v.trim() !== '其他' && [...v.trim()].length <= 120) ||
        '请填写 1–120 字的具体原因',
      confirmButtonText: '确认取消',
      cancelButtonText: '暂不取消',
    },
  ).catch(() => null)
  if (answer)
    await apply('admin/orders/' + order.ID + '/cancel', {
      CancelReason: answer.value,
    })
}
watch(
  () => s.time,
  async () => {
    try {
      events.value = (await get('admin/orders/' + ui.id + '/tracking')).Events
    } catch (e: any) {
      warn(e.message)
    }
  },
  { immediate: true },
)
async function act(a: string, q = '') {
  await apply(
    'admin/orders/' + o.value.ID + '/' + a,
    { ...f, Cabinet: o.value.Cabinet, RegionID: o.value.RegionID },
    q,
  )
}
</script>
<template>
  <el-drawer
    :model-value="true"
    title="订单详情"
    size="480px"
    @close="ui.id = ''"
  >
    <template v-if="o">
      <div class="bar">
        <div class="flex">
          <Kind :kind="o.Kind" /><b>{{ o.ID }}</b>
        </div>
        <span :class="['pill', tone(o.Status)]">{{ o.Status }}</span>
      </div>
      <h3>配送信息</h3>
      <el-descriptions border :column="1" size="small">
        <el-descriptions-item label="来源"
          >{{ o.Source }} · {{ o.External }}</el-descriptions-item
        >
        <el-descriptions-item label="目的地"
          >{{ s.area(o.RegionID).Name }} · {{ o.Address }}</el-descriptions-item
        >
        <el-descriptions-item label="数量 / 备注"
          >{{ o.Count }} 件 {{ o.Size }}　{{
            o.Note || '无备注'
          }}</el-descriptions-item
        >
        <el-descriptions-item label="柜体 / 格口"
          >{{ o.Cabinet || (finished(o) ? '未分配' : '待分配') }}
          {{ o.Slot }}</el-descriptions-item
        >
        <el-descriptions-item v-if="!finished(o)" label="实时位置"
          >{{ address(o.Node) }} {{ o.Robot }}
          {{ o.Phase }}</el-descriptions-item
        >
        <el-descriptions-item v-if="!finished(o)" label="预计到达">{{
          clock(o.ETA, true)
        }}</el-descriptions-item>
        <template v-if="o.CancelAt">
          <el-descriptions-item label="取消信息"
            >{{ o.CancelBy }}取消 ·
            {{ clock(o.CancelAt, true) }}</el-descriptions-item
          >
          <el-descriptions-item label="取消前状态">{{
            o.CancelFrom
          }}</el-descriptions-item>
          <el-descriptions-item label="取消原因"
            ><span style="overflow-wrap: anywhere">{{
              o.CancelReason
            }}</span></el-descriptions-item
          >
        </template>
        <el-descriptions-item v-if="o.Reason" label="原因">{{
          o.Reason
        }}</el-descriptions-item>
        <el-descriptions-item v-if="route && !finished(o)" label="调度决策">{{
          route.Reason
        }}</el-descriptions-item>
      </el-descriptions>
      <template v-if="o.Kind === 'food' && o.Status === '待装柜' && o.Cabinet"
        ><h3>模拟柜机 · {{ o.Cabinet }}</h3>
        <template v-if="!o.DoorOpen"
          ><div class="flex">
            <el-input
              v-model="f.Tail"
              maxlength="4"
              placeholder="手机尾号"
            /><el-input
              v-model="f.External"
              placeholder="尾号冲突时填外部单号"
            />
          </div>
          <el-button
            type="primary"
            style="margin-top: 10px !important"
            @click="act('load-open')"
            >核验并开门</el-button
          ></template
        >
        <template v-else
          ><div class="flex wrap">
            <span>件数</span
            ><el-input-number v-model="f.Count" :min="0" size="small" /><span
              >重量 g</span
            ><el-input-number v-model="f.Weight" :min="0" size="small" />
            <el-button type="primary" @click="act('load-confirm')"
              >确认装载并关门</el-button
            >
          </div></template
        ></template
      >
      <template v-if="!finished(o)"
        ><h3>调度操作</h3>
        <div class="flex wrap">
          <template v-if="o.Status === '待调度' || (route && !route.Run)">
            <el-select
              v-model="f.Robot"
              placeholder="选择空闲底盘"
              clearable
              style="width: 170px"
              ><el-option
                v-for="b in s.data.Robots.filter(
                  (b) => b.RegionID === o.RegionID && b.Status === '空闲',
                )"
                :key="b.ID"
                :label="b.ID + ' · ' + b.Battery + '%'"
                :value="b.ID"
            /></el-select>
            <el-button
              type="primary"
              plain
              @click="
                act(route ? 'reassign' : 'dispatch', '确认调度同柜任务？')
              "
              >{{ route ? '改派' : '分配' }}</el-button
            ></template
          >
          <template v-if="route">
            <el-button v-if="route.Paused" @click="act('resume')"
              >安全恢复</el-button
            ><template v-else
              ><el-button @click="act('pause')">暂停</el-button
              ><el-button @click="act('takeover', '暂停路线并人工接管？')"
                >人工接管</el-button
              ></template
            >
          </template>
          <el-button v-if="o.Status === '待补送'" @click="act('redeliver')"
            >优先补送</el-button
          >
          <el-button
            v-if="o.Status === '待调度' || route?.Paused"
            @click="act('retry')"
            >重试</el-button
          >
          <el-button v-if="o.CanCancel" type="danger" plain @click="cancelOrder"
            >取消订单</el-button
          >
          <small v-if="!route && !o.CanCancel && o.Status !== '待调度'"
            >等待交接反馈</small
          >
        </div></template
      >
      <h3>事件时间线</h3>
      <el-timeline
        ><el-timeline-item
          v-for="v in events"
          :key="v.ID"
          :timestamp="clock(v.At, true)"
          >{{ v.Kind }} · {{ v.Message }}</el-timeline-item
        ></el-timeline
      >
    </template></el-drawer
  >
</template>
