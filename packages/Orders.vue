<script setup lang="ts">
import { computed, ref } from 'vue'
import { role } from './request'
import { useUserStore, tone, clock, finished } from './store'
import Kind from './Kind.vue'
const s = useUserStore(),
  app = role === 'app',
  query = ref(''),
  state = ref('全部')
const orders = computed(() =>
  s.all.filter((o) => app || o.Courier === s.userInfo.ID),
)
const states = computed(() => [
  '全部',
  '进行中',
  ...new Set(orders.value.map((o) => o.Status)),
  '异常',
  '历史',
])
const list = computed(() =>
  orders.value
    .filter((o) =>
      [o.ID, o.Address, o.Status]
        .join(' ')
        .toLowerCase()
        .includes(query.value.trim().toLowerCase()),
    )
    .filter(
      (o) =>
        state.value === '全部' ||
        state.value === o.Status ||
        (state.value === '进行中' && !finished(o)) ||
        (state.value === '历史' && finished(o)) ||
        (state.value === '异常' && o.Reason),
    ),
)
</script>
<template>
  <h1 class="screen-title">{{ app ? '我的订单' : '我的任务' }}</h1>
  <van-search
    v-model="query"
    shape="round"
    placeholder="搜索单号、地址或状态"
  />
  <van-tabs v-model:active="state" shrink color="#2465ff"
    ><van-tab v-for="t in states" :key="t" :name="t" :title="t"
  /></van-tabs>
  <button
    v-for="o in list"
    :key="o.ID"
    class="card block"
    @click="$router.push((app ? '/orders/' : '/tasks/') + o.ID)"
  >
    <div class="bar">
      <Kind :kind="o.Kind" /><span :class="['pill', tone(o.Status)]">{{
        o.Status
      }}</span>
    </div>
    <h3>{{ s.area(o.RegionID)?.Name }} · {{ o.Address }}</h3>
    <p>{{ o.ID }} · {{ clock(o.Created, true) }}</p>
    <p v-if="app && o.CancelReason">
      {{ o.CancelBy }}取消 · {{ o.CancelReason }}
    </p>
    <p v-if="o.Reason" class="warn">{{ o.Reason }}</p>
  </button>
  <van-empty v-if="!list.length" description="暂无匹配记录" />
</template>
