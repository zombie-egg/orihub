<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { showConfirmDialog, showFailToast } from 'vant'
import { money, useUserStore, clock } from '../packages/store'
import { post } from '../packages/request'
import { PackageOpen, ArrowDown } from 'lucide-vue-next'
const s = useUserStore(),
  router = useRouter(),
  pool = computed(() => s.all.filter((o) => o.Status === '待接单'))
async function claim(o: any) {
  if (
    await s.run(async () => {
      await showConfirmDialog({
        title: '确认领取任务？',
        message: s.node(o.Point)?.Name + ' → ' + o.Address,
      })
      return post('courier/tasks/' + o.ID + '/claim')
    }, showFailToast)
  )
    router.push('/tasks/' + o.ID)
  else await s.refresh()
}
</script>
<template>
  <h1 class="screen-title">任务大厅</h1>
  <div class="hero card hero-body metrics">
    <small>快递员工作台 · {{ s.userInfo.NickName }}</small>
    <h2>
      <strong>{{ pool.length }}</strong> 个可接任务
    </h2>
    <p>
      <span>取件后交接至指定柜体</span><br /><span>由机器人完成到门配送</span>
    </p>
    <PackageOpen class="metric-icon" :size="56" />
  </div>
  <div class="section bar">
    <h2>可接任务</h2>
    <button @click="s.refresh"><van-icon name="replay" /> 刷新</button>
  </div>
  <div v-for="o in pool" :key="o.ID" class="card block">
    <div class="bar">
      <h3 style="margin: 0">
        {{ s.node(o.Point)?.Name }}
        <ArrowDown class="route-arrow" :size="16" /> {{ o.Address }}
      </h3>
      <b class="link">{{ money(o.Fee) }}</b>
    </div>
    <p>{{ o.Size }}件包裹 × {{ o.Count }} · {{ clock(o.Created, true) }}</p>
    <div class="bar" style="margin-top: 14px">
      <small>{{ o.ID }}</small
      ><van-button
        type="primary"
        round
        size="small"
        style="width: 96px"
        @click="claim(o)"
        >立即接单</van-button
      >
    </div>
  </div>
  <div v-if="!pool.length" class="empty card">暂无可接任务</div>
</template>
