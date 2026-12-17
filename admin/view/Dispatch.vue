<script setup lang="ts">
import { computed, ref } from 'vue'
import { Bot, BatteryMedium, ArrowRight } from 'lucide-vue-next'
import {
  useUserStore,
  finished,
  tone,
  address,
  kinds,
  clock,
} from '../../packages/store'
import { apply, detail, ui } from '../model'
import Kind from '../../packages/Kind.vue'
import CampusMap from '../Map.vue'
const s = useUserStore(),
  kind = ref(''),
  state = ref(''),
  urgent = ref(false)
if (!s.region) s.region = s.current.ID
const scoped = (list: any[]) => list.filter((x) => x.RegionID === s.current.ID)
const states = computed(() => [
  ...new Set(
    scoped(s.all)
      .filter((o) => !finished(o))
      .map((o) => o.Status),
  ),
])
const pool = computed(() =>
  scoped(s.all)
    .filter(
      (o) =>
        !finished(o) &&
        (!kind.value || o.Kind === kind.value) &&
        (!state.value || o.Status === state.value) &&
        (!urgent.value || o.Deadline - s.current.Now <= 300),
    )
    .sort((a, b) => a.Deadline - b.Deadline),
)
const route = (b: any) => s.data.Routes.find((rt) => rt.Robot === b.ID)
const jobs = (rt: any) => s.data.Tasks.filter((t) => t.RouteID === rt.ID)
const auto = () =>
  apply('region', { Region: { ...s.current, Auto: !s.current.Auto } })
</script>
<template>
  <div class="bar card control wrap">
    <div class="flex">
      <b>{{ s.current.Name }}</b
      ><small>模拟时间 {{ clock(s.current.Now, true) }}</small>
      <el-radio-group
        :model-value="s.current.Speed"
        size="small"
        @change="(v) => apply('simulation/speed', { Speed: v })"
        ><el-radio-button v-for="n in [0, 1, 5, 15]" :key="n" :value="n">{{
          n ? n + '×' : '暂停'
        }}</el-radio-button></el-radio-group
      >
      <el-button size="small" @click="apply('simulation/step', { Steps: 10 })"
        >步进 10 秒</el-button
      >
    </div>
    <div class="flex">
      自动派单
      <el-switch :model-value="s.current.Auto" @change="auto" /><el-button
        type="primary"
        plain
        @click="apply('dispatch')"
        >执行调度</el-button
      >
    </div>
  </div>
  <div class="dispatch">
    <section class="card side">
      <h3>任务池 · {{ pool.length }}</h3>
      <div class="flex">
        <el-select v-model="kind" clearable placeholder="业务"
          ><el-option v-for="(v, k) in kinds" :key="k" :value="k" :label="v"
        /></el-select>
        <el-select v-model="state" clearable placeholder="状态"
          ><el-option v-for="v in states" :key="v" :value="v"
        /></el-select>
      </div>
      <el-checkbox v-model="urgent">紧急 / 距超时不足 5 分钟</el-checkbox>
      <button v-for="o in pool" :key="o.ID" class="task" @click="detail(o)">
        <div class="bar">
          <Kind :kind="o.Kind" /><span :class="['pill', tone(o.Status)]">{{
            o.Status
          }}</span>
        </div>
        <b>{{ o.Address }}</b
        ><small
          >{{ o.Cabinet || '等待分柜' }} · 截止 {{ clock(o.Deadline) }}</small
        >
        <p v-if="o.Reason">{{ o.Reason }}</p>
      </button>
      <div v-if="!pool.length" class="empty">暂无任务</div>
    </section>
    <div>
      <CampusMap />
      <section class="card panel">
        <h3>调度与设备日志</h3>
        <p
          v-for="v in scoped(s.data.Logs).slice(0, 8)"
          :key="v.ID"
          class="line"
        >
          <small>{{ clock(v.At) }}</small> {{ v.Kind }} · {{ v.Message }}
        </p>
      </section>
    </div>
    <section class="card side">
      <h3>底盘运行</h3>
      <article
        v-for="b in scoped(s.data.Robots)"
        :key="b.ID"
        :class="['task', { selected: ui.robot === b.ID }]"
      >
        <button class="bar" style="width: 100%" @click="ui.robot = b.ID">
          <b><Bot :size="19" /> {{ b.ID }}</b
          ><span :class="['pill', tone(b.Status)]">{{
            b.Fault || b.Status
          }}</span>
        </button>
        <p>
          <BatteryMedium :size="16" /> {{ b.Battery }}% ·
          {{ address(s.node(b.Node)) }}
        </p>
        <template v-if="route(b)"
          ><b>{{ route(b).Cabinet }} · {{ route(b).Phase }}</b>
          <div v-for="t in jobs(route(b))" :key="t.ID">
            <button class="link" @click="ui.id = t.OrderID">
              <ArrowRight :size="14" /> {{ address(s.node(t.Node)) }} ·
              {{ t.Kind }}
            </button>
          </div>
          <p>{{ route(b).Reason }}</p>
          <el-button
            v-if="route(b).Paused"
            size="small"
            @click="apply('route-resume', { Cabinet: route(b).Cabinet })"
            >安全恢复</el-button
          ></template
        >
      </article>
    </section>
  </div>
</template>
