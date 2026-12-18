<script setup lang="ts">
import { useUserStore, money, clock } from '../packages/store'
const s = useUserStore()
const total = (k: string) =>
  money(
    s.data.Finance.filter((i) => i.Status === k).reduce(
      (n, i) => n + i.Amount,
      0,
    ),
  )
</script>
<template>
  <h1 class="screen-title">收益</h1>
  <div class="hero card hero-body metrics">
    <small>可结算佣金</small>
    <h2 class="amount">{{ total('可结算') }}</h2>
    <div class="bar">
      <small>待结算 {{ total('待结算') }}</small
      ><small>已结算 {{ total('已结算') }}</small>
    </div>
  </div>
  <h2 class="section">佣金流水</h2>
  <p class="sub">
    交接后记账，配送完成后可结算。仅模拟记账，周期 {{ s.current.Cycle }} 天。
  </p>
  <div v-for="i in s.data.Finance" :key="i.ID" class="card block">
    <div class="bar">
      <b>{{ i.ID }}</b
      ><b>{{ money(i.Amount) }}</b>
    </div>
    <div class="bar">
      <small>{{ clock(i.Updated, true) }}</small
      >{{ i.Status }}
    </div>
  </div>
  <van-empty v-if="!s.data.Finance.length" description="暂无佣金流水" />
</template>
