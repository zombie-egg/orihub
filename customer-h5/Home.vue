<script setup lang="ts">
import { computed } from 'vue'
import {
  PackageOpen,
  Recycle,
  CalendarClock,
  ChevronRight,
  ArrowUpRight,
} from 'lucide-vue-next'
import {
  useUserStore,
  kinds,
  clock,
  address,
  deliveryPosition,
  finished,
  tone,
} from '../packages/store'
import Topology from '../packages/Topology.vue'
const s = useUserStore()
const active = computed(() =>
  s.all
    .filter((o) => o.RegionID === s.region && !finished(o))
    .sort((a, b) => Number(!!b.Until) - Number(!!a.Until)),
)
const order = computed(() => active.value[0])
const schedules = computed(() =>
  s.data.Schedules.filter(
    (v) => v.RegionID === s.region && v.Enabled && v.Status !== '已完成',
  ),
)
</script>
<template>
  <template v-if="s.current">
    <div class="bar page-title">
      <h1>首页</h1>
      <span v-if="active.length" class="activity"
        >{{ active.length }} 单进行中</span
      >
    </div>
    <van-notice-bar
      v-if="s.selectedAddress && !s.selectedAddress.Available"
      text="机器人暂未部署该区域，敬请期待"
      @click="s.addressesOpen = true"
    />
    <button
      class="hero card"
      @click="$router.push(order ? '/orders/' + order.ID : '/orders')"
    >
      <Topology
        :region="s.region"
        :current="order?.Node?.ID"
        :target="order?.Destination || s.selectedAddress?.Destination"
        compact
      />
      <div class="hero-body">
        <div class="bar">
          <h2>
            {{
              order
                ? kinds[order.Kind] + ' · ' + order.Status
                : '暂无进行中订单'
            }}
          </h2>
          <ChevronRight :size="20" class="muted" />
        </div>
        <div v-if="order" class="bar wrap">
          <small>{{ deliveryPosition(order) }}</small
          ><b class="eta">{{
            order.ETA
              ? '预计 ' + clock(order.ETA).slice(0, 5) + ' 到达'
              : '查看订单详情'
          }}</b>
        </div>
        <small v-else>查看全部订单</small>
      </div>
    </button>
    <div class="services">
      <button
        class="card service"
        :disabled="!s.current.Parcel"
        @click="$router.push('/parcel')"
      >
        <span class="bar"
          ><i class="parcel"><PackageOpen /></i
          ><ArrowUpRight :size="18" class="muted"
        /></span>
        <h3>快递代取</h3>
        <small>{{ s.current.Parcel ? '驿站取件送到门' : '服务暂停' }}</small>
      </button>
      <button
        class="card service"
        :disabled="!s.current.Waste"
        @click="$router.push('/waste')"
      >
        <span class="bar"
          ><i class="waste"><Recycle /></i
          ><ArrowUpRight :size="18" class="muted"
        /></span>
        <h3>垃圾收运</h3>
        <small>{{ s.current.Waste ? '即时呼叫或预约' : '服务暂停' }}</small>
      </button>
    </div>
    <div class="bar section">
      <h2>固定收运时刻表</h2>
      <small>{{ s.current.Name }}</small>
    </div>
    <div class="schedule-list">
      <button
        v-for="v in schedules"
        :key="v.ID"
        class="card block"
        :disabled="
          !s.current.Waste ||
          v.Status !== '开放预约' ||
          v.Start <= s.current.Now ||
          v.Used >= v.Capacity
        "
        @click="$router.push('/waste?run=' + v.ID)"
      >
        <div class="bar">
          <div class="flex">
            <CalendarClock class="link" :size="20" /><b>{{ v.Name }}</b>
          </div>
          <span :class="['pill', tone(v.Status)]">{{ v.Status }}</span>
        </div>
        <div class="bar">
          <b>{{ clock(v.Start, true).slice(0, -3) }}</b
          ><small
            >余 {{ Math.max(0, v.Capacity - v.Used) }} /
            {{ v.Capacity }} 份</small
          >
        </div>
        <p>
          {{
            v.Stops.split(',')
              .map(
                (id) =>
                  s.node(id)?.Name +
                  ' ' +
                  clock(s.data.Estimates[v.ID]?.[id]).slice(0, 5),
              )
              .join(' → ')
          }}
        </p>
        <p v-if="s.data.Live[v.ID]">
          当前位置 · {{ address(s.node(s.data.Live[v.ID])) }}
        </p>
      </button>
    </div>
    <div v-if="!schedules.length" class="empty card">
      暂无开放班次
    </div> </template
  ><van-empty v-else description="暂无开放区域" />
</template>
