import fs from 'node:fs'
const paths = {}
const desc = {
  admin: '运营后台',
  customer: '客户',
  courier: '快递员',
  auth: '身份与账号',
  simulation: '模拟时钟',
  integrations: '平台适配',
  devices: '柜机身份',
  realtime: '授权推送',
}
function route(path, summary, example, query = []) {
  const op = {
    summary,
    tags: [desc[path.split('/')[0]] || '服务'],
    parameters: [],
    responses: {},
  }
  if (path === 'health' || path === 'auth/login') op.security = []
  for (const [code, description] of Object.entries({
    200: '成功。JSON 返回 code、msg、data',
    400: '请求格式错误',
    401: '请登录',
    403: '权限不足',
    404: '资源不存在',
    409: '业务冲突',
  }))
    op.responses[code] = { description }
  if (path.includes('{id}'))
    op.parameters.push({
      name: 'id',
      in: 'path',
      required: true,
      schema: { type: 'string' },
    })
  for (const k of query)
    op.parameters.push({
      name: k,
      in: 'query',
      schema: { type: k.startsWith('page') ? 'integer' : 'string' },
    })
  if (example) {
    op.parameters.push({
      name: 'Idempotency-Key',
      in: 'header',
      schema: { type: 'string', maxLength: 64 },
      description: '同一次业务请求重试时复用。取件授权始终校验有效性。',
    })
    op.requestBody = {
      required: true,
      content: {
        'application/json': {
          schema: {
            type: 'object',
            properties: Object.fromEntries(
              Object.entries(example).map(([k, v]) => [
                k,
                Array.isArray(v)
                  ? { type: 'array', items: { type: 'object' } }
                  : { type: typeof v === 'number' ? 'integer' : typeof v },
              ]),
            ),
          },
          example,
        },
      },
    }
  }
  if (path.startsWith('realtime'))
    op.responses[200] = {
      description: '每 2 秒发送 snapshot 事件。重连获取完整范围内快照。',
      content: { 'text/event-stream': { schema: { type: 'string' } } },
    }
  const item = (paths['/' + path] ??= {})
  item[example ? 'post' : 'get'] = op
}
const region = { RegionID: 'R1' }
const food = {
  ...region,
  Owner: 3,
  External: 'EXT-2026-01',
  Address: { Building: 'A栋', Floor: '9', Room: '908' },
  Count: 1,
  Tail: '9527',
}
route('health', '服务状态')
route('auth/login', '本地账号登录，复制 data.Token 到 Authorize', {
  Username: 'student',
  Password: 'Orihub2026!',
})
route('auth/logout', '退出当前会话', {})
route('auth/password', '更新密码，注销已有会话', { Password: '' })
route('auth/address', '保存并使用当前客户的地址，编辑时传入 Address.ID', {
  Address: {
    ...region,
    Building: 'A栋',
    Floor: '3',
    Room: '301',
    Place: '',
    Pin: [],
  },
})
route('auth/locate', '检查高德选点是否处于机器人服务区域', {
  Address: { Pin: [[110.04, 18.51]] },
})
route('auth/address-select', '选择本人常用地址', { ID: 'AD…' })
route('auth/address-delete', '删除本人常用地址', { ID: 'AD…' })
route('auth/nickname', '修改本人显示姓名，最多 24 个字符', { Name: '林同学' })
route('auth/map-config', '已登录用户的地图开关、浏览器 Key 与代理会话')
route(
  'admin/region-map',
  '保存地图标注，使用最新 MapRevision 和 GCJ-02 经纬度。空数组清除，单点定位，3–120 点自动闭合。',
  { ...region, Region: { MapRevision: 0, MapPath: [[110.04, 18.51]] } },
)
route('auth/avatar', '当前账号的头像与最近一张图库照片')
route(
  'auth/avatar',
  'Preset 1–4 为默认头像，0 为图库，Photo 使用 JPEG data URI',
  { Preset: 2, Photo: '', Delete: false },
)
route('realtime/stream', '实时事件流', undefined, ['region'])
for (const group of ['admin', 'courier', 'customer', 'devices']) {
  const res = group === 'courier' ? 'tasks' : 'orders'
  route(group + '/snapshot', '角色快照', undefined, ['region'])
  route(group + '/' + res, '分页查询', undefined, [
    'page',
    'pageSize',
    'kind',
    'status',
    'keyword',
    'region',
  ])
  route(group + '/' + res + '/{id}/tracking', '订单与柜体位置、事件')
}
for (const k of [
  'regions',
  'nodes',
  'robots',
  'cabinets',
  'schedules',
  'finance',
  'incidents',
  'audits',
  'logs',
  'commands',
  'staff',
  'tasks',
  'routes',
])
  route('admin/' + k, '区域内资源 · ' + k, undefined, ['region'])
for (const [resource, body] of Object.entries({
  food,
  region: {
    ...region,
    Region: {
      Name: '生活三区',
      Enabled: true,
      Food: true,
      Parcel: true,
      Waste: true,
      Auto: true,
      Wait: 90,
      Retries: 1,
      Batch: 12,
      Reserve: 20,
      Cycle: 7,
      DistanceWeight: 3,
      BatteryWeight: 2,
      UrgencyWeight: 4,
      ParcelPrice: 300,
      WastePrice: 150,
    },
  },
  robot: { Bot: { ID: 'OR-105', Node: 'R1-H', Battery: 99 } },
  cabinet: { Box: { ID: 'P-106', Kind: 'parcel', Home: 'R1-P', Capacity: 8 } },
  node: {
    Node: {
      Kind: 'room',
      Name: '302',
      Building: 'A栋',
      Floor: '3',
      X: 81,
      Y: 20,
      Seconds: 8,
      Safe: true,
      Parent: 'R1-A',
    },
  },
  schedule: {
    Schedule: {
      Name: '临时班次',
      Start: Math.floor(Date.now() / 1000) + 7200,
      Capacity: 6,
      Reserve: 600,
      Robot: 'OR-104',
      Stops: 'R1-A,R1-B',
      Enabled: true,
    },
  },
  staff: {
    User: {
      Username: 'runner',
      NickName: '待审核人员',
      AuthorityId: 4,
      Fee: 100,
      Enabled: false,
    },
    Password: '',
  },
  finance: { ID: 'OH...', Action: 'settle' },
  incident: { Number: 1, Note: '已核查', Handler: '值班员', Action: 'close' },
  clean: { Cabinet: 'W-103' },
  dispatch: {},
  'route-resume': { Cabinet: 'W-103' },
}))
  route('admin/' + resource, '提交 · ' + resource, { ...region, ...body })
route('admin/topology', '导入节点，父节点在前，追加至指定区域', {
  ...region,
  Nodes: [
    {
      ID: 'H',
      Kind: 'hub',
      Name: '中心',
      Seconds: 10,
      Safe: true,
      X: 50,
      Y: 50,
    },
  ],
})
route('customer/schedules', '班次', undefined, ['region'])
route('courier/commissions', '本人佣金')
route('customer/orders', '快递代取或垃圾收运', {
  ...region,
  Kind: 'parcel',
  AddressID: '替换为本人常用地址 ID',
  Point: 'R1-P',
  Size: '小',
  Count: 1,
  Code: 'DEMO',
  Note: '',
})
for (const [prefix, actions] of Object.entries({
  'admin/orders':
    'load-open load-confirm dispatch pause resume takeover reassign retry redeliver cancel',
  'customer/orders': 'cancel feedback pickup-requests withdraw ticket collect',
  'courier/tasks': 'claim giveup fail pickup-confirm load-open load-confirm',
  'devices/orders': 'load-open load-confirm ticket collect',
})) {
  for (const action of actions.split(' ')) {
    const extra = {
      'load-open': { Tail: '9527', Cabinet: 'F-101', External: 'MOCK-R101' },
      'load-confirm': { Weight: 500, Count: 1 },
      dispatch: { Robot: 'OR-101' },
      reassign: { Robot: 'OR-102' },
      collect: { Token: '' },
      cancel: { CancelReason: '机器人超时未到' },
      feedback: { Note: '请求核验' },
      fail: { Note: '无法找到包裹' },
    }[action]
    route(prefix + '/{id}/' + action, '订单事件 · ' + action, {
      ...(prefix.startsWith('devices') ? { Cabinet: 'F-101' } : {}),
      ...extra,
    })
  }
}
route('simulation/speed', '0 暂停，支持 1、5、15 倍速', { ...region, Speed: 1 })
route('simulation/step', '推进 1 到 300 秒', { ...region, Steps: 10 })
route('simulation/fault', '指定 Robot 或 Cabinet，空 Fault 恢复', {
  ...region,
  Robot: 'OR-101',
  Fault: '离线',
})
route('integrations/food/orders', '模拟接收', food)
route('integrations/food/callbacks', '模拟状态应答，禁止直接改状态', {
  ...region,
  External: food.External,
})
fs.writeFileSync(
  'docs/openapi.yaml',
  JSON.stringify(
    {
      openapi: '3.0.3',
      info: {
        title: 'Orihub 校园调度 API',
        version: '1.0.0',
        description:
          '仅本地模拟。时间为 Unix 秒，金额为分。授权后通过 x-token 调用。',
      },
      servers: [{ url: '/api' }],
      components: {
        securitySchemes: {
          token: { type: 'apiKey', in: 'header', name: 'x-token' },
        },
      },
      security: [{ token: [] }],
      paths,
    },
    null,
    2,
  ),
)
