<script setup lang="ts">
import { computed } from 'vue'
import {
  ClipboardList,
  Timer,
  Bot,
  TriangleAlert,
  ArrowUpRight,
  ChevronRight,
  Boxes,
} from 'lucide-vue-next'
import { useUserStore, tone, finished } from '../../packages/store'
import Kind from '../../packages/Kind.vue'
import { detail } from '../model'
import CampusMap from '../Map.vue'
const s = useUserStore()
const scoped = (list: any[]) =>
  list.filter((x) => !s.region || x.RegionID === s.region)
const stats = computed(() => scoped(s.data.Stats))
const sum = (key: string) => stats.value.reduce((n, v) => n + v.Stats[key], 0)
const bots = computed(() => scoped(s.data.Robots))
const boxes = computed(() => scoped(s.data.Cabinets))
const online = (b: any) => !b.Disabled && !b.Fault
const idle = (b: any) => online(b) && b.Status === '空闲'
const issues = computed(() =>
  scoped(s.data.Incidents).filter((i) => i.Status !== '已关闭'),
)
const pool = computed(() => scoped(s.all).filter((x) => !finished(x)))
const metrics = computed(
  () =>
    [
      [
        '今日有效订单',
        sum('Today'),
        ClipboardList,
        'blue',
        '外卖 ' +
          sum('Food') +
          '　快递 ' +
          sum('Parcel') +
          '　垃圾 ' +
          sum('Waste'),
        'orders',
      ],
      [
        '待派任务',
        sum('Pending'),
        Timer,
        'orange',
        '在途 ' + scoped(s.data.Routes).length + ' 条路线',
        'dispatch',
      ],
      [
        '在线机器人',
        bots.value.filter(online).length,
        Bot,
        'green',
        '空闲 ' +
          bots.value.filter(idle).length +
          '　充电 ' +
          bots.value.filter((x) => x.Status.includes('充')).length,
        'devices',
      ],
      [
        '柜体利用率',
        Math.round(
          (100 * boxes.value.filter((x) => x.Used).length) /
            Math.max(1, boxes.value.length),
        ) + '%',
        Boxes,
        'blue',
        '占用 ' +
          boxes.value.filter((x) => x.Used).length +
          ' / ' +
          boxes.value.length +
          ' 个柜体',
        'devices',
      ],
      [
        '待处理异常',
        issues.value.length,
        TriangleAlert,
        'red',
        '含超时 ' +
          issues.value.filter((x) => x.Reason.includes('超时')).length +
          ' 条',
        'incidents',
      ],
    ] as any[],
)
</script>
<template>
  <div class="kpis">
    <router-link
      v-for="[label, value, icon, color, hint, path] in metrics"
      :key="label"
      :to="'/' + path"
      class="card metric"
    >
      <div class="bar">
        <span>{{ label }}</span
        ><i :class="color"><component :is="icon" :size="19" /></i>
      </div>
      <strong>{{ value }}</strong
      ><small>{{ hint }}</small>
    </router-link>
  </div>
  <div class="overview">
    <CampusMap />
    <section class="card pool">
      <div class="bar head">
        <h3>
          实时任务 <small>{{ pool.length }}</small>
        </h3>
        <router-link to="/dispatch" class="link"
          >调度中心 <ArrowUpRight :size="15"
        /></router-link>
      </div>
      <button
        v-for="o in pool.slice(0, 5)"
        :key="o.ID"
        class="bar job"
        @click="detail(o)"
      >
        <Kind :kind="o.Kind" />
        <div class="grow">
          <b>{{ s.area(o.RegionID).Name }} · {{ o.Address }}</b
          ><small>{{ o.ID }}</small>
        </div>
        <span class="pill" :class="tone(o.Status)">{{ o.Status }}</span
        ><ChevronRight :size="14" color="#98a4b7" />
      </button>
      <div v-if="!pool.length" class="empty">暂无进行中任务</div>
    </section>
  </div>
  <section class="card panel">
    <div class="bar">
      <h3>区域运力</h3>
      <router-link class="link" to="/regions"
        >管理区域 <ChevronRight :size="14"
      /></router-link>
    </div>
    <el-table :data="stats"
      ><el-table-column label="运营区域" min-width="130"
        ><template #default="{ row }"
          ><b>{{ s.area(row.RegionID).Name }}</b></template
        ></el-table-column
      >
      <el-table-column label="服务状态"
        ><template #default="{ row }"
          ><span v-if="s.area(row.RegionID).Enabled" class="pill green"
            >运营中</span
          ><span v-else>已停用</span></template
        ></el-table-column
      >
      <el-table-column label="今日订单" prop="Stats.Today" /><el-table-column
        label="活跃任务"
        prop="Stats.Active"
      /><el-table-column label="待派单" prop="Stats.Pending" />
      <el-table-column label="空闲 / 总底盘" min-width="110"
        ><template #default="{ row }"
          >{{
            bots.filter((b) => b.RegionID === row.RegionID && idle(b)).length
          }}
          /
          {{ bots.filter((b) => b.RegionID === row.RegionID).length }}</template
        ></el-table-column
      >
      <el-table-column label="柜体容量使用" min-width="130"
        ><template #default="{ row }"
          ><el-progress
            :percentage="
              Math.round(
                (100 *
                  boxes
                    .filter((b) => b.RegionID === row.RegionID)
                    .reduce((n, b) => n + b.Used, 0)) /
                  Math.max(
                    1,
                    boxes
                      .filter((b) => b.RegionID === row.RegionID)
                      .reduce((n, b) => n + b.Capacity, 0),
                  ),
              )
            " /></template
      ></el-table-column>
      <el-table-column label="操作" width="85" align="right"
        ><template #default="{ row }"
          ><router-link
            to="/dispatch"
            class="link"
            @click="s.region = row.RegionID"
            >去调度</router-link
          ></template
        ></el-table-column
      ></el-table
    >
  </section>
</template>
