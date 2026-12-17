<script setup lang="ts">
import { computed } from 'vue'
import {
  PackageOpen,
  Recycle,
  CalendarClock,
  ChevronRight,
} from 'lucide-vue-next'
import {
  useUserStore,
  kinds,
  clock,
  address,
  deliveryPosition,
  finished,
} from '../packages/store'
import Robot from '../packages/Robot.vue'
const s = useUserStore()
const active = computed(() =>
  s.all
    .filter((o) => o.RegionID === s.region && !finished(o))
    .sort((a, b) => Number(!!b.Until) - Number(!!a.Until)),
)
const order = computed(() => active.value[0])
const schedules = computed(() =>
  s.data.Schedules.filter((v) => v.RegionID === s.region),
)
</script>
<template>
  <template v-if="s.current">
    <van-notice-bar
      v-if="s.selectedAddress && !s.selectedAddress.Available"
      text="机器人暂未部署该区域，敬请期待"
      @click="s.addressesOpen = true"
    />
    <button
      class="hero"
      @click="$router.push(order ? '/orders/' + order.ID : '/orders')"
    >
      <div class="flex">
        <small>当前配送 · {{ active.length }} 单进行中</small
        ><ChevronRight :size="15" />
      </div>
      <h1>
        {{
          order ? kinds[order.Kind] + ' · ' + order.Status : '暂无进行中订单'
        }}
      </h1>
      <p v-if="order">
        <span>{{ order.Address }}</span
        ><br /><span>
          {{
            deliveryPosition(order) === order.Address
              ? order.Robot || '查看订单详情'
              : deliveryPosition(order)
          }}</span
        >
      </p>
      <p v-else>
        <span>查看全部订单</span><br /><span>
          {{
            s.selectedAddress
              ? '常用地址 · ' +
                s.selectedAddress.Building +
                ' ' +
                s.selectedAddress.Room
              : '请先选择常用地址'
          }}</span
        >
      </p>
      <Robot />
    </button>
    <div class="services">
      <button
        class="card service"
        :disabled="!s.current.Parcel"
        @click="$router.push('/parcel')"
      >
        <i class="parcel"><PackageOpen :size="24" /></i>
        <h3>快递代取</h3>
        <small>{{
          s.current.Parcel ? '驿站取件，配送到门' : '服务暂停'
        }}</small>
      </button>
      <button
        class="card service"
        :disabled="!s.current.Waste"
        @click="$router.push('/waste')"
      >
        <i class="waste"><Recycle :size="24" /></i>
        <h3>垃圾收运</h3>
        <small>{{ s.current.Waste ? '预约班次或即时呼叫' : '服务暂停' }}</small>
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
        @click="$router.push('/waste?run=' + v.ID)"
      >
        <div class="bar">
          <div class="flex">
            <CalendarClock color="#2465ff" :size="18" /><b>{{ v.Name }}</b>
          </div>
          <span
            :class="['pill', v.Status === '开放预约' ? 'green' : 'orange']"
            >{{ v.Status }}</span
          >
        </div>
        <div class="bar">
          <b>{{ clock(v.Start, true).slice(0, -3) }}</b
          ><small>余 {{ v.Capacity - v.Used }} / {{ v.Capacity }} 份</small>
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
    <van-empty v-if="!schedules.length" description="暂无开放班次" /> </template
  ><van-empty v-else description="暂无开放区域" />
</template>
