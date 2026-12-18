<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { showConfirmDialog, showFailToast, showSuccessToast } from 'vant'
import {
  useUserStore,
  clock,
  address,
  deliveryPosition,
  kinds,
  finished,
  money,
} from './store'
import { get, post, role } from './request'
import Topology from './Topology.vue'
import { ChevronUp } from 'lucide-vue-next'
import CancelOrder from './CancelOrder.vue'
const expanded = ref(false)
const s = useUserStore(),
  route = useRoute(),
  router = useRouter(),
  app = role === 'app',
  id = String(route.params.id)
const path = (app ? 'customer/orders/' : 'courier/tasks/') + id + '/'
const o = computed<any>(() => s.all.find((x) => x.ID === id)),
  detail = ref<any>({}),
  note = ref(''),
  popup = ref(false)
const late = computed(() => {
  const order = o.value
  return (
    order?.CanCancel &&
    order.Kind === 'waste' &&
    order.Status !== '等待投放' &&
    (order.ETA || order.Deadline) < s.area(order.RegionID)?.Now
  )
})
watch(
  () => s.time,
  async () => {
    if (o.value)
      try {
        detail.value = await get(path + 'tracking')
      } catch (e: any) {
        showFailToast(e.message)
      }
  },
  { immediate: true },
)
async function act(a: string, q = '') {
  const res = await s.run(async () => {
    if (q) await showConfirmDialog({ title: q })
    let Token = ''
    if (a === 'collect') Token = (await post(path + 'ticket')).Token
    return post(path + a, {
      Token,
      Note: note.value,
      Count: o.value.Count,
      Weight: o.value.Count * 480,
    })
  }, showFailToast)
  if (res) {
    showSuccessToast('操作成功')
    if (['giveup', 'fail'].includes(a)) router.replace('/')
  }
}
</script>
<template>
  <template v-if="o">
    <div class="tracking" :class="{ expanded }">
      <Topology
        :region="o.RegionID"
        :current="o.Node?.ID"
        :target="o.Destination"
      />
      <div class="tracking-sheet">
        <button
          class="sheet-grip"
          :aria-expanded="expanded"
          :aria-label="expanded ? '收起详情' : '展开详情'"
          @click="expanded = !expanded"
        >
          <span></span><ChevronUp :size="20" />
        </button>
        <div class="hero">
          <small>{{ kinds[o.Kind] }} · {{ o.ID }}</small>
          <h1>{{ o.Status }}</h1>
          <p v-if="!finished(o)">
            {{ app ? deliveryPosition(o) : o.Node ? address(o.Node) : o.Address
            }}<br /><span v-if="o.Robot">{{ o.Robot }} · </span
            >{{
              o.ETA
                ? '预计 ' + clock(o.ETA).slice(0, 5) + ' 到达'
                : o.Status === '待调度'
                  ? '正在排队等待可用运力'
                  : '预计到达时间待定'
            }}
          </p>
          <small v-if="!finished(o)" class="update"
            >{{ s.live ? '实时更新' : '正在重连' }} · {{ s.time }}</small
          >
        </div>
        <div v-if="!finished(o)" class="actions">
          <template v-if="app">
            <van-button
              v-if="['提前待取', '到达待取', '等待投放'].includes(o.Status)"
              type="primary"
              block
              :loading="s.busy"
              @click="act('collect', '确认本人已在柜体旁？')"
              >{{
                o.Kind === 'waste' ? '确认投放并关盖' : '授权开门并确认取件'
              }}</van-button
            >
            <template
              v-if="
                ['配送中', '待补送'].includes(o.Status) && o.Kind !== 'waste'
              "
            >
              <van-button
                v-if="!o.EarlyState && o.Phase !== '楼内配送'"
                type="primary"
                block
                @click="act('pickup-requests')"
                >申请提前{{ o.Kind === 'food' ? '取餐' : '取件' }}</van-button
              >
              <van-button v-else-if="o.Early" block @click="act('withdraw')"
                >撤回提前取件</van-button
              >
            </template>
          </template>
          <template v-else>
            <van-button
              v-if="o.Status === '已接单'"
              type="primary"
              block
              @click="act('pickup-confirm', '已由工作人员核验，确认取件？')"
              >核验并确认取件</van-button
            >
            <van-button
              v-if="o.Status === '待装柜' && o.Cabinet"
              type="primary"
              block
              @click="act(o.DoorOpen ? 'load-confirm' : 'load-open')"
              >{{
                o.DoorOpen ? '确认装载并关门' : '申请开启指定格口'
              }}</van-button
            >
          </template>
        </div>
        <div class="card block">
          <div class="bar">
            <b>{{ o.Address }}</b
            ><small>{{ o.Size }} × {{ o.Count }}</small>
          </div>
          <p v-if="o.Point">取件点 · {{ s.node(o.Point)?.Name }}</p>
          <h3 v-if="!app && detail.PickupCode">
            取件信息 · {{ detail.PickupCode }}
          </h3>
          <p v-if="o.Cabinet">
            柜体 {{ o.Cabinet }} · {{ o.Slot }} 号格口 {{ o.Phase }}
          </p>
          <p v-if="o.EarlyState">{{ o.EarlyState }}</p>
          <p v-if="o.Reason" class="warn">{{ o.Reason }}</p>
          <p v-if="app && o.CancelReason" class="cancellation">
            {{ o.CancelBy }}取消 · {{ clock(o.CancelAt, true) }}<br />取消原因 ·
            {{ o.CancelReason }}
          </p>
          <p
            v-if="app && o.Kind === 'waste' && o.CanCancel"
            :class="{ warn: late }"
          >
            {{
              late
                ? '已超过预计到达时间，可取消订单。'
                : '确认投放前可取消订单。'
            }}
          </p>
          <p
            v-else-if="
              app &&
              !finished(o) &&
              !o.CanCancel &&
              !(o.Kind === 'food' && o.Status === '待装柜')
            "
          >
            {{
              o.Kind === 'waste'
                ? '已确认投放'
                : o.Kind === 'parcel'
                  ? '快递员已取件'
                  : '餐品已装柜'
            }}，无法取消订单。
          </p>
          <p v-if="o.Note">备注 · {{ o.Note }}</p>
          <p v-if="!app">锁定佣金 {{ money(o.Fee) }}</p>
        </div>
        <div class="bar">
          <CancelOrder v-if="app && o.CanCancel" :order="o" />
          <button v-if="app" class="link" @click="popup = true">
            问题反馈
          </button>
          <template v-if="!app && o.Status === '已接单'"
            ><button @click="act('giveup', '确认放弃该任务？')">放弃任务</button
            ><button class="link" @click="popup = true">
              无法取件
            </button></template
          >
        </div>
        <h3 class="section">订单进度</h3>
        <div class="events card">
          <div v-for="v in detail.Events" :key="v.ID" class="event">
            {{ v.Message }}<small>{{ v.Kind }} · {{ clock(v.At, true) }}</small>
          </div>
        </div>
        <van-dialog
          v-model:show="popup"
          title="提交反馈"
          show-cancel-button
          @confirm="act(app ? 'feedback' : 'fail')"
          ><van-field
            v-model="note"
            maxlength="80"
            type="textarea"
            placeholder="请描述问题，勿填取件码"
        /></van-dialog>
      </div></div></template
  ><van-empty v-else description="找不到可查看的订单" />
</template>
