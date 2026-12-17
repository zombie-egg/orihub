<script setup lang="ts">
// GVA superAdmin/user table, search and pagination adapted to Orihub entities
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Download, Plus, Search } from 'lucide-vue-next'
import {
  useUserStore,
  address,
  clock,
  money,
  tone,
  codes,
  kinds,
} from '../../packages/store'
import Kind from '../../packages/Kind.vue'
import { ui, detail, edit, apply, warn } from '../model'
const s = useUserStore(),
  name = String(useRoute().name)
const tabs: any = {
  devices: { Robots: '机器人底盘', Cabinets: '模块柜体', Commands: '指令反馈' },
  regions: { Regions: '运营区域', Nodes: '地址与拓扑' },
  logs: { Audits: '人工操作', Logs: '业务事件' },
}
const tab = ref(
  tabs[name]
    ? Object.keys(tabs[name])[0]
    : name[0].toUpperCase() + name.slice(1),
)
const config: any = {
  Orders:
    'ID 订单号 154,Kind 业务 86,Source 来源,Region 区域,Address 目的地址 120,Status 订单状态 110,Explanation 取消或异常原因 190,Cabinet 柜体,Robot 底盘,ETA 预计到达 120',
  Robots:
    'ID 底盘编号,Region 所属区域,Position 当前位置 130,Status 运行状态 106,Battery 电量,Health 健康状态,Heartbeat 最后心跳 118,Cabinet 关联柜体,Count 任务',
  Cabinets:
    'ID 柜体编号,Kind 模块 90,Region 区域,Position 位置 130,Storage 容量使用,Slots 占用格口 105,Robot 绑定底盘,Lock 锁紧反馈,Power 供电,Health 清洁与健康 115',
  Commands:
    'ID 指令编号 165,Device 设备,Action 操作 150,OrderID 关联订单 158,Status 反馈,At 接收时间 125,Expires 有效期至 130',
  Regions:
    'Name 区域名 135,Geo 地图标注,Status 运营状态,Services 服务,Auto 自动派单,Wait 等待秒数,Cycle 结算周期,Staff 区域管理员',
  Nodes:
    'Name 节点名称,Region 区域,Type 类型,Building 楼栋,Floor 楼层,ParentName 上级节点,Coord 坐标,Seconds 通行秒数,Status 安全状态',
  Schedules:
    'Name 班次名,Region 区域,Start 发车时间 135,Path 站点顺序 170,Robot 预留底盘,Reserve 预留秒数,Storage 容量,Status 班次状态',
  Staff:
    'Username 登录账号,NickName 姓名,Role 角色,Region 区域,Status 审核状态,Claims 已领取,Price 单笔佣金',
  Incidents:
    'At 发生时间 130,Region 区域,Device 设备,OrderID 订单号 154,Reason 原因 200,Status 处理状态,Handler 处理人,Note 处理备注 140',
  Finance:
    'ID 订单号 155,Region 区域,Person 快递员,Price 金额,Created 记账时间 135,Updated 变更时间 135,Status 结算状态',
  Audits: 'At 操作时间,Region 区域,Actor 账号,Action 操作,Target 目标',
  Logs: 'At 事件时间 150,Region 区域,OrderID 关联订单 155,Kind 类型,Message 事件内容 280',
}
const columns = computed(() =>
  config[tab.value].split(',').map((c) => c.split(' ')),
)
const create: any = {
  Robots: ['robot', '底盘'],
  Cabinets: ['cabinet', '柜体'],
  Regions: ['region', '区域'],
  Nodes: ['node', '节点'],
  Schedules: ['schedule', '班次'],
  Staff: ['staff', '人员'],
}
const page = ref(1),
  pageSize = ref(10),
  keyword = ref(''),
  state = ref(''),
  kind = ref('')
function enrich(a: any) {
  const k = tab.value
  const r = { ...a, Region: s.area(a.RegionID)?.Name, raw: a }
  const rt = s.data.Routes.find((d) => d.Robot === a.ID || d.Cabinet === a.ID)
  if (k === 'Robots' || k === 'Cabinets') {
    r.Health = a.Disabled
      ? '已停用'
      : a.Fault || (a.Clean === false ? '待清洁' : '正常')
    r.Position = address(s.node(a.Node))
    r.Robot = rt?.Robot
    r.Cabinet = rt?.Cabinet
    r.Battery = a.Battery + '%'
    r.Count = s.data.Tasks.filter((t) => t.RouteID === rt?.ID).length
    r.Power =
      a.Disabled || a.Fault ? '待检查' : a.Locked ? '随车供电' : '站内充电'
    r.Lock = a.Door ? '门开启' : a.Locked ? '已锁紧' : '已脱开'
    r.Slots = s.all
      .filter(
        (o) =>
          o.Cabinet === a.ID &&
          !['已完成', '已取消', '已退回'].includes(o.Status),
      )
      .map((o) => o.Slot)
      .join(' / ')
  }
  if (k === 'Orders')
    r.Explanation = a.CancelReason
      ? a.CancelBy + '取消 · ' + a.CancelReason
      : a.Reason
  if (k === 'Regions') {
    r.Geo = !a.MapPath?.length
      ? '未标注'
      : a.MapPath.length === 1
        ? '已选点'
        : '已圈选'
    r.Status = a.Enabled ? '运营中' : '已停用'
    r.Services = [
      a.Food ? '外卖' : '',
      a.Parcel ? '快递' : '',
      a.Waste ? '垃圾' : '',
    ]
      .filter(Boolean)
      .join(' / ')
    r.Auto = a.Auto ? '开启' : '关闭'
    r.Cycle = a.Cycle + ' 天'
    r.Staff = s.data.Staff.filter(
      (u) => u.RegionID === a.ID && u.AuthorityId === 2,
    )
      .map((u) => u.NickName)
      .join('、')
  }
  if (k === 'Nodes') {
    r.ParentName = s.node(a.Parent)?.Name
    r.Type = codes[a.Kind]
    r.Coord = a.X + ', ' + a.Y
    r.Status = a.Blocked ? '已阻断' : a.Safe ? '可停靠' : '禁停'
  }
  if (k === 'Schedules')
    r.Path = a.Stops.split(',')
      .map(
        (id) =>
          s.node(id)?.Name +
          ' ' +
          clock(s.data.Estimates[a.ID]?.[id]).slice(0, 5),
      )
      .join(' → ')
  if (k === 'Staff') {
    r.Role = a.AuthorityId === 2 ? '区域管理员' : '快递员'
    r.Status = a.Enabled ? '已启用' : '待审核 / 停用'
    r.Claims = s.all.filter((o) => o.Courier === a.ID).length
    r.Price = a.AuthorityId === 4 ? money(a.Fee) : '—'
  }
  if (k === 'Finance') {
    r.Person =
      s.data.Staff.find((u) => u.ID === r.Courier)?.NickName || r.Courier
    r.Price = money(a.Amount)
  }
  r.Storage = a.Used + ' / ' + a.Capacity
  return r
}
const data = computed<any[]>(() =>
  (tab.value === 'Orders' ? s.all : s.data[tab.value])
    .filter(
      (x) =>
        !s.region || (tab.value === 'Regions' ? x.ID : x.RegionID) === s.region,
    )
    .map(enrich),
)
const states = computed(() =>
  Array.from(new Set(data.value.map((r) => r.Status).filter(Boolean))),
)
const filtered = computed(() =>
  data.value.filter(
    (r) =>
      (!state.value || state.value === r.Status) &&
      (!kind.value || kind.value === r.Kind) &&
      columns.value.some(([k]) =>
        String(r[k] ?? '')
          .toLowerCase()
          .includes(keyword.value.trim().toLowerCase()),
      ),
  ),
)
const tableData = computed(() =>
  filtered.value.slice(
    (page.value - 1) * pageSize.value,
    page.value * pageSize.value,
  ),
)
const handleSizeChange = (v: number) => {
  pageSize.value = v
  page.value = 1
}
const handleCurrentChange = (v: number) => {
  page.value = v
}
function reset() {
  keyword.value = ''
  state.value = ''
  kind.value = ''
  page.value = 1
}
watch(tab, reset)
watch([keyword, state, kind], () => (page.value = 1))
const value = (row: any, k: string) =>
  ['At', 'Updated', 'Created', 'Start', 'Heartbeat', 'Expires', 'ETA'].includes(
    k,
  )
    ? k === 'ETA' && row.Status === '已取消'
      ? '—'
      : clock(row[k], true)
    : row[k] === 0
      ? 0
      : row[k] || '—'
function csv() {
  const line = (a: any[]) =>
    a
      .map(
        (x) =>
          '"' +
          String(x)
            .replace(/^[=+@-]/, "'")
            .replaceAll('"', '""') +
          '"',
      )
      .join(',')
  const a = document.createElement('a')
  a.href = URL.createObjectURL(
    new Blob(
      [
        '\ufeff' +
          [
            line(columns.value.map((c) => c[1])),
            ...filtered.value.map((r) =>
              line(columns.value.map((c) => value(r, c[0]))),
            ),
          ].join('\n'),
      ],
      { type: 'text/csv' },
    ),
  )
  a.download = 'Orihub-内部佣金.csv'
  a.click()
  URL.revokeObjectURL(a.href)
}
const finance = (r: any, Action: string) =>
  apply(
    'finance',
    { RegionID: r.RegionID, ID: r.ID, Action },
    '确认修改本笔内部账务？不涉及真实转账。',
  )
const topologyFile = ref<HTMLInputElement>()
async function importNodes() {
  const file = topologyFile.value?.files?.[0]
  if (!file) return
  topologyFile.value!.value = ''
  try {
    if (file.size > 100000) throw Error()
    const Nodes = JSON.parse(await file.text())
    if (!Array.isArray(Nodes)) throw Error()
    await apply(
      'topology',
      { Nodes, RegionID: s.current.ID },
      '确认向' + s.current.Name + '追加 ' + Nodes.length + ' 个节点？',
    )
  } catch {
    warn('请使用 100 KB 以内的 JSON 节点数组')
  }
}
</script>
<template>
  <section class="card panel">
    <el-tabs v-if="tabs[name]" v-model="tab"
      ><el-tab-pane
        v-for="(title, k) in tabs[name]"
        :key="k"
        :label="title"
        :name="k"
    /></el-tabs>
    <div v-if="tab === 'Finance'" class="flex wrap" style="margin-bottom: 16px">
      <span
        v-for="st in ['待结算', '待审核', '可结算', '已结算', '已冲正']"
        :key="st"
        class="pill blue"
        >{{ st }}
        {{
          money(
            data
              .filter((r) => r.Status === st)
              .reduce((v, r) => v + r.Amount, 0),
          )
        }}</span
      ><small>仅内部记账</small>
    </div>
    <el-form :inline="true" class="filters" @submit.prevent>
      <el-input v-model="keyword" placeholder="搜索当前列表" clearable
        ><template #prefix><Search :size="16" /></template
      ></el-input>
      <el-select
        v-if="['Orders', 'Cabinets'].includes(tab)"
        v-model="kind"
        clearable
        placeholder="全部业务"
        ><el-option v-for="(v, k) in kinds" :key="k" :value="k" :label="v"
      /></el-select>
      <el-select
        v-if="states.length"
        v-model="state"
        clearable
        placeholder="全部状态"
        ><el-option v-for="v in states" :key="v" :value="v" /></el-select
      ><el-button @click="reset">重置</el-button>
      <div class="grow" />
      <template v-if="tab === 'Nodes'"
        ><input
          ref="topologyFile"
          type="file"
          hidden
          accept=".json"
          @change="importNodes"
        /><el-button @click="topologyFile?.click()"
          >导入拓扑</el-button
        ></template
      >
      <el-button
        v-if="
          create[tab] &&
          (!['Regions', 'Staff'].includes(tab) || s.userInfo.AuthorityId === 1)
        "
        type="primary"
        @click="edit(create[tab][0])"
        ><Plus :size="16" />新增{{ create[tab][1] }}</el-button
      >
      <el-button v-if="tab === 'Finance'" @click="csv"
        ><Download :size="16" /> 导出 CSV</el-button
      >
    </el-form>
    <el-table
      :data="tableData"
      row-key="ID"
      empty-text="暂无匹配记录"
      :max-height="'65vh'"
    >
      <el-table-column
        v-for="[k, title, w] in columns"
        :key="k"
        :label="title"
        :min-width="Number(w) || 100"
        show-overflow-tooltip
      >
        <template #default="{ row }"
          ><Kind v-if="k === 'Kind' && kinds[row.Kind]" :kind="row.Kind" /><span
            v-else-if="['Status', 'Health'].includes(k)"
            :class="['pill', tone(row[k])]"
            >{{ row[k] }}</span
          ><span v-else>{{ value(row, k) }}</span></template
        >
      </el-table-column>
      <el-table-column
        v-if="!['Commands', 'Logs', 'Audits'].includes(tab)"
        label="操作"
        fixed="right"
        :width="['Regions', 'Robots', 'Cabinets'].includes(tab) ? 154 : 102"
      >
        <template #default="{ row }">
          <el-button
            v-if="tab === 'Orders'"
            type="primary"
            link
            @click="detail(row)"
            >订单详情</el-button
          >
          <el-button
            v-if="
              create[tab] && (tab !== 'Staff' || s.userInfo.AuthorityId === 1)
            "
            type="primary"
            link
            @click="edit(create[tab][0], row.raw)"
            >编辑</el-button
          >
          <el-button
            v-if="tab === 'Regions'"
            link
            type="primary"
            @click="ui.mapRegion = row.raw"
            >地图选区</el-button
          >
          <el-button
            v-if="['Robots', 'Cabinets'].includes(tab)"
            link
            type="primary"
            @click="edit('fault', row.raw)"
            >模拟</el-button
          >
          <el-button
            v-if="tab === 'Cabinets' && !row.Clean"
            link
            type="success"
            @click="
              apply(
                'clean',
                { RegionID: row.RegionID, Cabinet: row.ID },
                '确认清运、换袋和清洁均已完成？',
              )
            "
            >清洁</el-button
          >
          <el-button
            v-if="tab === 'Incidents'"
            link
            type="primary"
            @click="edit('incident', row.raw)"
            >处理记录</el-button
          >
          <template v-if="tab === 'Finance'">
            <el-button
              v-if="row.Status === '可结算'"
              type="primary"
              link
              @click="finance(row, 'settle')"
              >模拟结算</el-button
            >
            <el-button
              v-if="
                row.Status === '待审核' ||
                (row.Status === '待结算' &&
                  s.data.Incidents.some((i) => i.OrderID === row.ID))
              "
              type="primary"
              link
              @click="finance(row, 'approve')"
              >审批</el-button
            >
            <el-button
              v-if="['已结算', '待审核'].includes(row.Status)"
              type="danger"
              link
              @click="finance(row, 'reverse')"
              >冲正</el-button
            ></template
          >
        </template></el-table-column
      ></el-table
    >
    <el-pagination
      :current-page="page"
      :page-size="pageSize"
      :page-sizes="[10, 30, 50, 100]"
      :total="filtered.length"
      layout="total, sizes, prev, pager, next, jumper"
      @current-change="handleCurrentChange"
      @size-change="handleSizeChange"
    />
  </section>
</template>
