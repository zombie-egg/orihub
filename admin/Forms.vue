<script setup lang="ts">
import MapEditor from './MapEditor.vue'
import { ref, computed, reactive, watch } from 'vue'
import { useUserStore, address, codes, kinds } from '../packages/store'
import { ui, apply } from './model'
const s = useUserStore(),
  a = ui.form,
  old = ui.row,
  isEdit = !!old.ID
const selecting = ref(false)
const defaults: any = {
  food: {
    Owner: s.data.Customers[0]?.ID,
    Tail: '9527',
    Count: 1,
    External: 'MOCK-' + Date.now(),
  },
  region: {
    ...s.current,
    MapPath: [],
    MapRevision: 0,
    ID: '',
    Name: '',
    Enabled: true,
  },
  node: { Kind: 'hub', X: 50, Y: 50, Seconds: 8, Safe: true, Floor: '1' },
  robot: { Battery: 95 },
  cabinet: { Capacity: 8, Kind: 'food' },
  staff: { Fee: 100, Enabled: false, AuthorityId: 4 },
  schedule: {
    Start: String((s.current.Now + 600) * 1000),
    Reserve: 300,
    Capacity: 8,
    Enabled: true,
  },
  incident: { Handler: s.userInfo.NickName, Action: 'assign' },
  fault: { Fault: '' },
}
const f = reactive<any>({
  ...defaults[a],
  ...old,
  RegionID: old.RegionID || (a === 'region' ? old.ID || '' : s.current.ID),
})
if (a === 'incident') f.Handler = old.Handler || s.userInfo.NickName
if (a === 'schedule') {
  f.Stops = old.Stops?.split(',') || []
  if (isEdit) f.Start = String(old.Start * 1000)
}
const options = (arr: any[], title = (x: any) => x.Name) =>
  arr.map((v) => [v.ID, title(v)])
const fields = computed(() => {
  const local = (xs: any[]) => xs.filter((n) => n.RegionID === f.RegionID)
  const nodes = local(s.data.Nodes)
  const buildings = s.data.ServiceBuildings?.[f.RegionID] || []
  const list: any = {
    food: [
      ['External', '外部单号'],
      ['Owner', '客户', options(s.data.Customers, (v) => v.NickName)],
      ['Building', '送达楼栋', buildings.map((v: string) => [v, v])],
      ['Floor', '楼层（选填）'],
      ['Room', '房间号'],
      ['Tail', '手机尾号'],
      ['Count', '袋数', 8],
      ['Note', '备注'],
    ],
    region: [
      ['Name', '区域名称'],
      ...Object.entries({
        Enabled: '开放区域',
        Food: '外卖服务',
        Parcel: '快递服务',
        Waste: '垃圾服务',
        Auto: '自动派单',
      }).map(([k, l]) => [k, l, true]),
      ...Object.entries({
        Wait: '等待秒数',
        Retries: '补送次数',
        Batch: '合单等待秒数',
        Reserve: '电量下限 %',
        DistanceWeight: '距离权重',
        BatteryWeight: '电量权重',
        UrgencyWeight: '紧迫权重',
        ParcelPrice: '快递价格（分）',
        WastePrice: '垃圾价格（分）',
        Cycle: '结算周期（天）',
      }).map(([k, l]) => [k, l, 100000]),
    ],
    node: [
      ['Name', '名称 / 房间号'],
      ['Kind', '节点类型', Object.entries(codes), isEdit],
      ['Building', '楼栋'],
      ['Floor', '楼层'],
      [
        'Parent',
        '上级节点',
        options(
          nodes.filter((n) => n.ID !== old.ID),
          address,
        ),
      ],
      ['X', '横坐标 %', 100],
      ['Y', '纵坐标 %', 100],
      ['Seconds', '通行秒数', 120],
      ...(f.Kind === 'room' ? [] : [['Safe', '允许停靠', true]]),
      ['Blocked', '阻断通行', true],
    ],
    robot: [
      ['ID', '底盘编号', null, isEdit],
      ['Node', '当前位置', options(nodes, address)],
      ['Battery', '电量 %', 100],
      ['Disabled', '停用', true],
    ],
    cabinet: [
      ['ID', '柜体编号', null, isEdit],
      ['Kind', '模块类型', Object.entries(kinds), isEdit],
      ['Home', '存放站', options(nodes.filter((n) => n.Kind === f.Kind))],
      ['Capacity', '容量', 100],
      ['Disabled', '停用', true],
    ],
    schedule: [
      ['Name', '班次名称'],
      ['Start', '发车日期时间', 'date'],
      [
        'Stops',
        '停靠顺序',
        options(
          nodes.filter((n) => n.Kind === 'safe'),
          address,
        ),
      ],
      ['Robot', '预留底盘', options(local(s.data.Robots), (x) => x.ID)],
      ['Reserve', '预留秒数', 86400],
      ['Capacity', '容量', 100],
      ['Enabled', '启用班次', true],
    ],
    staff: [
      ['NickName', '姓名'],
      ['Username', '账号'],
      ...(!isEdit ? [['Password', '初始密码']] : []),
      [
        'AuthorityId',
        '角色',
        [
          [4, '快递员'],
          [2, '区域管理员'],
        ],
        isEdit,
      ],
      ['Fee', '佣金（分）', 100000],
      ['Enabled', '审核通过并启用', true],
    ],
    incident: [
      ['Handler', '处理人'],
      ['Note', '处理备注'],
      [
        'Action',
        '处理状态',
        [
          ['assign', '处理中'],
          ['close', '已关闭'],
        ],
      ],
    ],
    fault: [
      [
        'Fault',
        '设备反馈',
        [
          ['', '恢复正常'],
          ...(old.Home
            ? ['柜门未关', '锁紧失败', '离线', '装载异常']
            : ['离线', '低电量', '定位过期', '电梯失败', '路线受阻', '底盘故障']
          ).map((v) => [v, v]),
        ],
      ],
    ],
    nickname: [['Name', '姓名']],
    password: [['Password', '新密码']],
  }
  return list[a]
})
watch(
  () => f.RegionID,
  () => {
    for (const k of ['Node', 'Home', 'Parent', 'Robot']) delete f[k]
    if (a === 'food')
      for (const key of ['Building', 'Floor', 'Room']) delete f[key]
    f.Stops = []
  },
)
const titles: any = {
  food: '模拟外卖订单',
  region: '区域配置',
  node: '地址与拓扑节点',
  robot: '机器人底盘',
  cabinet: '模块柜体',
  schedule: '收运班次',
  staff: '人员与区域授权',
  incident: '异常处理',
  fault: '设备模拟 · ' + old.ID,
  nickname: '修改姓名',
  password: '修改密码',
}
async function submit() {
  const k: any = {
    region: 'Region',
    node: 'Node',
    robot: 'Bot',
    cabinet: 'Box',
    staff: 'User',
    schedule: 'Schedule',
  }
  const body = { ...f }
  if (a === 'schedule') {
    body.Start = Number(f.Start) / 1000
    body.Stops = f.Stops.join(',')
  }
  let x: any = { RegionID: f.RegionID, [k[a]]: body, Password: f.Password }
  if (a === 'fault')
    x = {
      RegionID: f.RegionID,
      [old.Home ? 'Cabinet' : 'Robot']: old.ID,
      Fault: f.Fault,
    }
  if (a === 'incident')
    x = {
      RegionID: f.RegionID,
      Number: f.ID,
      Note: f.Note,
      Handler: f.Handler,
      Action: f.Action,
    }
  if (['food', 'password', 'nickname'].includes(a)) x = body
  if (a === 'food') {
    const { Building, Floor, Room, ...order } = body
    x = { ...order, Address: { Building, Floor, Room } }
  }
  const result = await apply(
    a === 'fault'
      ? 'simulation/fault'
      : ['password', 'nickname'].includes(a)
        ? 'auth/' + a
        : a,
    x,
    isEdit && ['robot', 'cabinet'].includes(a) && f.RegionID !== old.RegionID
      ? '确认已在目标站点完成模拟交接和区域调拨？'
      : a === 'fault' || (a === 'schedule' && !f.Enabled)
        ? '确认提交变更？'
        : '',
  )
  if (result) {
    ui.form = ''
    if (a === 'food') ui.id = result.ID
    if (a === 'password') await s.logout()
  }
}
</script>
<template>
  <el-dialog
    :model-value="true"
    :title="titles[a]"
    width="490px"
    top="8vh"
    destroy-on-close
    @close="ui.form = ''"
  >
    <el-form label-width="134px" @submit.prevent="submit">
      <el-form-item
        v-if="!['region', 'password', 'nickname'].includes(a)"
        label="运营区域"
        ><el-select
          v-model="f.RegionID"
          :disabled="
            isEdit &&
            !(
              s.userInfo.AuthorityId === 1 &&
              ['staff', 'robot', 'cabinet'].includes(a)
            )
          "
          ><el-option
            v-for="r in s.data.Regions"
            :key="r.ID"
            :label="r.Name"
            :value="r.ID" /></el-select
      ></el-form-item>
      <el-alert
        v-if="a === 'node' && ['safe', 'room'].includes(f.Kind)"
        type="info"
        :closable="false"
        title="为楼栋设置可停靠、未阻断的安全点，即可开通整栋配送。房间节点仅用于细化路线。"
      />
      <el-form-item
        v-for="[k, label, t, disabled] in fields"
        :key="k"
        :label="label"
      >
        <el-switch v-if="t === true" v-model="f[k]" />
        <el-input-number
          v-else-if="typeof t === 'number'"
          v-model="f[k]"
          :min="0"
          :max="t"
          :precision="0"
        />
        <el-date-picker
          v-else-if="t === 'date'"
          v-model="f[k]"
          type="datetime"
          value-format="x"
        />
        <el-select
          v-else-if="Array.isArray(t)"
          v-model="f[k]"
          :disabled="disabled"
          :multiple="k === 'Stops'"
          :clearable="k === 'Parent'"
          :empty-values="[null, undefined]"
          filterable
          ><el-option
            v-for="[value, title] in t"
            :key="value"
            :label="title"
            :value="value"
        /></el-select>
        <el-input
          v-else
          v-model="f[k]"
          :disabled="disabled"
          :type="k === 'Password' ? 'password' : 'text'"
          :placeholder="k === 'Password' ? '10–72 字节' : ''"
        />
      </el-form-item>
      <el-form-item v-if="a === 'region' && !isEdit" label="地图标注">
        <el-button @click="selecting = true">{{
          f.MapPath.length ? '修改标注' : '地图选区'
        }}</el-button>
      </el-form-item></el-form
    >
    <MapEditor
      v-if="selecting"
      :region="f"
      @close="selecting = false"
      @confirm="f.MapPath = $event"
    />
    <template #footer
      ><el-button @click="ui.form = ''">取消</el-button
      ><el-button type="primary" :loading="s.busy" @click="submit"
        >确认提交</el-button
      ></template
    ></el-dialog
  >
</template>
