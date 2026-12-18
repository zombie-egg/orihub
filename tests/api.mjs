import assert from 'node:assert/strict'
import fs from 'node:fs'
const url = 'http://127.0.0.1:8766/api/'
const tokens = {}
const password = process.env.DEMO_PASSWORD || 'Orihub2026!'
async function call(name, path, x, status = 200, key, client) {
  const r = await fetch(url + path, {
    method: x ? 'POST' : 'GET',
    headers: {
      'Content-Type': 'application/json',
      'x-token': tokens[name] || '',
      ...(key ? { 'Idempotency-Key': key } : {}),
      ...(client ? { 'X-Orihub-Client': client } : {}),
    },
    body: x ? JSON.stringify(x) : undefined,
  })
  const body = await r.json()
  if (status !== r.status)
    throw Error(
      name +
        ' ' +
        path +
        ' expected ' +
        status +
        ' got ' +
        r.status +
        ' ' +
        body.msg,
    )
  return body.data
}
for (const name of [
  'admin',
  'student',
  'student2',
  'manager',
  'courier',
  'courier2',
  'terminal',
]) {
  tokens[name] = (
    await call(null, 'auth/login', { Username: name, Password: password })
  ).Token
}
const api = (p, x, status, key) => call('admin', p, x, status, key)
const snap = () => api('admin/snapshot')
const A = (a, x = {}, status) =>
  api('admin/' + a, { RegionID: 'R1', ...x }, status)
const step = (Steps) => api('simulation/step', { RegionID: 'R1', Steps })
const fault = (x, Fault) =>
  api('simulation/fault', { RegionID: 'R1', ...x, Fault })
const ord = (id) => 'orders/' + id + '/'
const track = async (id) => (await api('admin/' + ord(id) + 'tracking')).Order
const customer = (a, x = {}, status, key) =>
  call('student', 'customer/' + a, { RegionID: 'R1', ...x }, status, key)
const act = (id, a, x = {}, status) => customer(ord(id) + a, x, status)
const until = async (id, state) => {
  for (let i = 0; i < 44; i++) {
    let o = await track(id)
    if (o.Status === state) return o
    await step(5)
  }
  assert.fail(id + ' ' + (await track(id)).Status + ' expected ' + state)
}
const collect = async (id) => {
  const { Token } = await act(id, 'ticket')
  await act(id, 'collect', { Token })
  await act(id, 'collect', { Token }, 409)
}
const load = async (o) => {
  const path = ord(o.ID)
  await A(path + 'load-open', {
    Cabinet: o.Cabinet,
    Tail: '9527',
    External: o.External,
  })
  await A(path + 'load-confirm', { Weight: 660, Count: 1 })
}
const food = (n, dest = 'R1-A1') =>
  A('food', {
    Owner: 3,
    External: 'TEST-' + n,
    Tail: '9527',
    Count: 1,
    Destination: dest,
  })
if (process.argv.includes('restart')) {
  const { ID } = JSON.parse(fs.readFileSync('.local/restart.json'))
  const before = await snap()
  assert.equal((await track(ID)).Status, '待装柜')
  assert.equal(before.Cabinets.find((b) => b.Door === ID)?.Door, ID)
  const commands = before.Commands.filter(
    (c) => c.OrderID === ID && c.Action.includes('开门'),
  ).length
  await step(10)
  assert.equal(
    (await snap()).Commands.filter(
      (c) => c.OrderID === ID && c.Action.includes('开门'),
    ).length,
    commands,
  )
  await A(ord(ID) + 'load-confirm', { Weight: 580, Count: 1 })
  console.log('PASS restart, persisted door, no duplicate unlock')
  process.exit(0)
}
await api('simulation/speed', { RegionID: 'R1', Speed: 0 })
let d = await snap()
const r = d.Regions.find((r) => r.ID === 'R1')
const created = await A('region', {
  RegionID: '',
  Region: { ...r, Name: '测试区域' },
})
const config = await api('auth/map-config')
assert.deepEqual(
  Object.keys(config).sort(),
  config.Enabled ? ['Enabled', 'WebKey'] : ['Enabled'],
)
await call(null, 'auth/map-config', undefined, 401)
await call('terminal', 'auth/map-config', undefined, 403)
assert.equal(
  (await fetch(new URL('/_AMapService/v3/place/text', url))).status,
  403,
)
const updateMap = (MapPath, MapRevision = 0, status = 200) =>
  A(
    'region-map',
    { RegionID: created.ID, Region: { MapPath, MapRevision } },
    status,
  )
for (const invalid of [
  undefined,
  [[181, 10]],
  [[10]],
  [
    [30, 4],
    [40, 5],
  ],
  [
    [1, 1],
    [2, 2],
    [3, 3],
  ],
  [
    [1, 1],
    [1, 1],
    [4, 3],
  ],
  [
    [1, 1],
    [4, 4],
    [1, 4],
    [5, 1],
  ],
  Array(121).fill([10, 20]),
]) {
  await updateMap(invalid, 0, 409)
}
const firstPoint = [[110.04, 18.51]]
const firstResult = await updateMap(firstPoint)
assert.equal(firstResult.MapRevision, 1)
await updateMap([], 0, 409)
await A('region', { RegionID: created.ID, Region: created })
assert.deepEqual(
  (await snap()).Regions.find((x) => x.ID === created.ID).MapPath,
  firstPoint,
)
const boundary = [
  [110.01, 18.49],
  [110.02, 18.49],
  [110.04, 18.51],
]
assert.deepEqual((await updateMap(boundary, 1)).MapPath, boundary)
for (const actor of ['student', 'courier', 'manager']) {
  await call(
    actor,
    'admin/region-map',
    { RegionID: created.ID, Region: { MapRevision: 2, MapPath: [] } },
    403,
  )
}
assert.deepEqual(
  (await call('student', 'customer/snapshot')).Regions.find(
    (x) => x.ID === created.ID,
  ).MapPath,
  boundary,
)
const studentAuth = (action, data, status = 200) =>
  call('student', 'auth/' + action, data, status)
const addressSnapshot = async () =>
  (await call('student', 'customer/snapshot')).Addresses
const original = (await addressSnapshot())[0]
assert.equal(original.Destination, 'R1-A1')
const userAddress = { RegionID: 'R1', Building: 'B栋', Floor: '2', Room: '201' }
const checkPin = (Pin) => studentAuth('locate', { Address: { Pin } })
assert.equal(await checkPin(firstPoint), '')
await studentAuth(
  'address',
  { Address: { ...userAddress, RegionID: created.ID } },
  409,
)
await studentAuth(
  'address',
  { Address: { ...userAddress, Pin: firstPoint } },
  409,
)
await A('region-map', { Region: { MapPath: boundary, MapRevision: 0 } })
assert.equal(await checkPin(firstPoint), 'R1')
assert.equal(await checkPin([[110.021, 18.494]]), 'R1')
assert.equal(await checkPin([[116, 39]]), '')
const newID = await studentAuth('address', {
  Address: { ...userAddress, Pin: firstPoint },
})
assert.equal((await addressSnapshot())[0].Destination, 'R1-B1')
await call('student2', 'auth/address-select', { ID: newID }, 403)
await call('student2', 'auth/address-delete', { ID: newID }, 403)
await call(
  'student2',
  'auth/address',
  { Address: { ...userAddress, ID: newID } },
  403,
)
await call('courier', 'auth/address', { Address: userAddress }, 403)
await call('terminal', 'auth/nickname', { Name: 'test' }, 403)
await studentAuth('nickname', { Name: '  ' }, 409)
await studentAuth('nickname', { Name: 'A'.repeat(25) }, 409)
await A('region-map', { Region: { MapPath: [], MapRevision: 1 } })
assert.equal((await addressSnapshot())[0].Available, false)
await studentAuth('address-select', { ID: newID }, 409)
await customer(
  'orders',
  { Kind: 'waste', Count: 1, Size: '其他垃圾', AddressID: newID },
  409,
)
await studentAuth('address', {
  Address: { ...userAddress, Room: '自填房间', ID: newID },
})
await customer(
  'orders',
  {
    Kind: 'waste',
    Count: 1,
    Size: '其他垃圾',
    AddressID: newID,
    Destination: 'R1-A1',
  },
  409,
)
assert.deepEqual(
  (await call('student', 'customer/snapshot')).ServiceBuildings.R1,
  ['A栋', 'B栋'],
)
assert.equal((await addressSnapshot())[0].Destination, 'R1-B')
const roomOrder = await customer('orders', {
  Kind: 'parcel',
  Size: '小',
  Code: 'test',
  Point: 'R1-P',
  Count: 1,
  AddressID: newID,
})
assert.equal(roomOrder.Address, 'B栋 2层 自填房间')
await act(roomOrder.ID, 'cancel', { CancelReason: '下错单了' })
await studentAuth('address', {
  Address: { ...userAddress, ID: newID, Building: '未开通楼' },
})
await customer(
  'orders',
  {
    Kind: 'parcel',
    Size: '小',
    Code: 'test',
    Point: 'R1-P',
    Count: 1,
    AddressID: newID,
  },
  409,
)
assert.equal((await track(roomOrder.ID)).Address, 'B栋 2层 自填房间')
await studentAuth('address-delete', { ID: newID })
assert.equal((await addressSnapshot())[0].ID, original.ID)
console.log(
  'PASS address migration, coverage, access isolation, routing checks, name validation and fallback',
)
assert.equal((await updateMap([], 2)).MapRevision, 3)
console.log(
  'PASS map authorization, validation, revisions, persistence and clearing',
)
const hub = await A('node', {
  RegionID: created.ID,
  Node: { Kind: 'hub', Name: '测试站', Safe: true, Seconds: 8 },
})
const station = await A('node', {
  RegionID: created.ID,
  Node: {
    Kind: 'food',
    Name: '餐柜点',
    Parent: hub.ID,
    Safe: true,
    Seconds: 8,
  },
})
await A('node', {
  RegionID: created.ID,
  Node: {
    Kind: 'room',
    Name: '202',
    Building: 'C栋',
    Floor: '2',
    Parent: hub.ID,
    Safe: true,
    Seconds: 8,
  },
})
await A('robot', {
  RegionID: created.ID,
  Bot: { ID: 'TESTBOT', Battery: 70, Node: hub.ID },
})
await A('cabinet', {
  RegionID: created.ID,
  Box: { ID: 'TESTBOX', Kind: 'food', Home: station.ID, Capacity: 6 },
})
await call('manager', 'admin/snapshot?region=R2', undefined, 403)
await call('manager', 'admin/region', { RegionID: 'R2', Region: r }, 403)
await call('student', 'admin/snapshot', undefined, 403)
await api('devices/snapshot', undefined, 403)
assert.equal((await call('manager', 'admin/snapshot')).Regions.length, 1)
assert.equal((await api('admin/orders?pageSize=2')).list.length, 2)
const imported = await A('topology', {
  RegionID: created.ID,
  Nodes: JSON.parse(fs.readFileSync('docs/topology.json')),
})
assert(imported.room && imported.root)
await call(
  'manager',
  'admin/robot',
  { RegionID: 'R1', Bot: { ID: 'TESTBOT', Node: 'R1-H', Battery: 70 } },
  403,
)
await A('robot', { Bot: { ID: 'TESTBOT', Node: 'R1-H', Battery: 70 } })
await A('robot', {
  RegionID: created.ID,
  Bot: { ID: 'TESTBOT', Node: hub.ID, Battery: 70 },
})
await A('cabinet', {
  Box: { ID: 'TESTBOX', Kind: 'food', Home: 'R1-F', Capacity: 6 },
})
await A('cabinet', {
  RegionID: created.ID,
  Box: { ID: 'TESTBOX', Kind: 'food', Home: station.ID, Capacity: 6 },
})
assert.equal((await call('manager', 'admin/snapshot')).Customers.length, 1)
console.log('PASS topology import, role checks and idle equipment transfer')
console.log('PASS new region, nodes, robot, cabinet, paging and access control')
const first = d.Orders.find((v) => v.Order.External === 'MOCK-R101').Order
const second = await food(2, 'R1-A2')
assert.equal((await food(2, 'R1-A2')).ID, second.ID)
assert.equal(first.Cabinet, second.Cabinet)
assert.notEqual(first.Slot, second.Slot)
await A(
  ord(first.ID) + 'load-open',
  { Cabinet: first.Cabinet, Tail: '1111' },
  409,
)
await A(
  ord(first.ID) + 'load-open',
  { Cabinet: first.Cabinet, Tail: '9527' },
  409,
)
await call('terminal', 'devices/' + ord(first.ID) + 'load-open', {
  Cabinet: first.Cabinet,
  Tail: '9527',
  External: first.External,
})
await call('terminal', 'devices/' + ord(first.ID) + 'load-confirm', {
  Cabinet: first.Cabinet,
  Weight: 320,
  Count: 1,
})
await load(second)
await until(first.ID, '到达待取')
assert(
  (await api('admin/' + ord(first.ID) + 'tracking')).Events.some(
    (e) => e.Kind === '模拟电话',
  ),
)
await step(89)
assert.equal((await track(first.ID)).Status, '到达待取')
await step(1)
assert.equal((await track(first.ID)).Status, '待补送')
await until(second.ID, '到达待取')
await collect(second.ID)
await until(first.ID, '到达待取')
await collect(first.ID)
await step(90)
console.log(
  'PASS food, collision, device auth, 90 second timeout, next stop and redelivery',
)
const early = await food(3)
await load(early)
await until(early.ID, '配送中')
await call('student2', 'customer/' + ord(early.ID) + 'tracking', undefined, 403)
await call('student2', 'customer/' + ord(early.ID) + 'ticket', {}, 403)
await act(early.ID, 'pickup-requests')
await act(early.ID, 'pickup-requests')
await until(early.ID, '提前待取')
await collect(early.ID)
assert(!(await snap()).Tasks.some((t) => t.OrderID === early.ID))
console.log(
  'PASS early pickup, user isolation, old stop cancelled and replay rejected',
)
await step(100)
const indoorID = await studentAuth('address', {
  Address: { RegionID: 'R1', Building: 'A栋', Floor: '9', Room: '908' },
})
const parcel = {
  Kind: 'parcel',
  AddressID: indoorID,
  Point: 'R1-P',
  Count: 1,
  Size: '大',
  Code: 'sensitive-demo',
  Note: 'private-note',
}
const p = await call(
  'student',
  'customer/orders',
  { RegionID: 'R1', ...parcel },
  200,
  'parcel-1',
  'ios',
)
assert.equal((await track(p.ID)).Source, '客户 iOS')
assert.equal((await customer('orders', parcel, 200, 'parcel-1')).ID, p.ID)
await customer('orders', { ...parcel, Count: 2 }, 409, 'parcel-1')
const pool = JSON.stringify(await call('courier', 'courier/snapshot'))
assert(!pool.includes('sensitive-demo') && !pool.includes('private-note'))
const task = 'courier/tasks/' + p.ID + '/'
const names = ['courier', 'courier2']
const race = await Promise.all(
  names.map((name) =>
    fetch(url + task + 'claim', {
      method: 'POST',
      headers: { 'x-token': tokens[name] },
      body: '{}',
    }),
  ),
)
assert.deepEqual(race.map((x) => x.status).sort(), [200, 409])
const winner = names[race.findIndex((v) => v.ok)]
assert.equal(
  (await call(winner, task + 'tracking')).PickupCode,
  'sensitive-demo',
)
await call(winner, task + 'pickup-confirm', {})
await act(p.ID, 'cancel', { CancelReason: '已取件不可取消' }, 409)
await A(ord(p.ID) + 'cancel', { CancelReason: '管理员也不能撤销运输' }, 409)
await call(winner, task + 'load-open', {})
for (let i = 0; i < 2; i++)
  await call(
    winner,
    task + 'load-confirm',
    { Weight: 1000, Count: 1 },
    200,
    'handoff',
  )
assert.equal((await snap()).Finance.find((v) => v.ID === p.ID).Status, '待结算')
const arrived = await until(p.ID, '到达待取')
assert.equal(arrived.Address, 'A栋 9层 908')
assert.equal(arrived.Destination, 'R1-A')
const tracked = await call(winner, task + 'tracking')
assert.equal(tracked.Order.Address, 'A栋')
assert(tracked.Events.some((e) => e.Message === '已到达指定房间'))
assert(!tracked.Events.some((e) => e.Message.includes('908')))
await collect(p.ID)
const commissions = (await snap()).Finance.filter((v) => v.ID === p.ID)
assert.equal(commissions.length, 1)
assert.equal(commissions[0].Amount, 100)
assert.equal(commissions[0].Status, '可结算')
await A('finance', { ID: p.ID, Action: 'settle' })
await A('finance', { ID: p.ID, Action: 'settle' }, 409)
await A('finance', { ID: p.ID, Action: 'reverse' })
console.log(
  'PASS concurrent claim, redaction, pickup, handoff, single 100 cent commission, settlement, reversal',
)
await step(100)
const waste = {
  Kind: 'waste',
  AddressID: indoorID,
  Count: 1,
  Size: '其他垃圾',
}
const why = { CancelReason: '机器人超时未到' }
const pre = await customer('orders', waste)
assert.equal(pre.Status, '接柜中')
for (const CancelReason of ['', '   ', '其他', 'a'.repeat(121)])
  await act(pre.ID, 'cancel', { CancelReason }, 409)
await call('student2', 'customer/' + ord(pre.ID) + 'cancel', why, 403)
await act(pre.ID, 'cancel', why)
assert(!(await snap()).Routes.some((r) => r.Cabinet === pre.Cabinet))
const paused = await customer('orders', waste)
await A(ord(paused.ID) + 'pause')
await A(ord(paused.ID) + 'cancel', { CancelReason: '无需再次派车' })
assert.equal((await track(paused.ID)).CancelBy, '管理员')
await A('route-resume', { Cabinet: paused.Cabinet })
await step(1)
assert(!(await snap()).Routes.some((rt) => rt.Cabinet === paused.Cabinet))
const delayed = await customer('orders', waste)
await until(delayed.ID, '收运中')
const assigned = (await snap()).Routes.find(
  (r) => r.Cabinet === delayed.Cabinet,
)
await step(10)
await fault({ Robot: assigned.Robot }, '离线')
await step(90)
assert(
  (await snap()).Regions.find((r) => r.ID === 'R1').Now >
    (await track(delayed.ID)).ETA,
)
const cancelPath = ord(delayed.ID) + 'cancel'
assert((await api('admin/' + ord(delayed.ID) + 'tracking')).CanCancel)
for (let i = 0; i < 2; i++) await customer(cancelPath, why, 200, 'late-cancel')
await customer(cancelPath, why, 409)
const cancelled = await track(delayed.ID)
assert.equal(cancelled.Status, '已取消')
assert.equal(cancelled.CancelReason, why.CancelReason)
assert.equal(cancelled.CancelFrom, '收运中')
assert.equal(cancelled.CancelBy, '客户')
assert(cancelled.CancelAt > 0)
const afterCancel = await snap()
assert(!afterCancel.Tasks.some((t) => t.OrderID === delayed.ID))
assert.equal(afterCancel.Cabinets.find((c) => c.ID === delayed.Cabinet).Used, 0)
assert(
  afterCancel.Routes.some(
    (r) => r.ID === assigned.ID && r.Paused && r.Phase === '归还中',
  ),
)
await fault({ Robot: assigned.Robot }, '')
await A('route-resume', { Cabinet: delayed.Cabinet })
await step(90)
assert.equal((await track(delayed.ID)).Status, '已取消')
assert((await snap()).Cabinets.find((c) => c.ID === delayed.Cabinet).Clean)
const atDoor = await customer('orders', waste)
await until(atDoor.ID, '等待投放')
const oldTicket = await act(atDoor.ID, 'ticket')
await act(atDoor.ID, 'cancel', { CancelReason: '已自行处理' })
await act(atDoor.ID, 'collect', oldTicket, 409)
await step(110)
assert.equal((await track(atDoor.ID)).Status, '已取消')
console.log(
  'PASS pre-lock, paused late arrival, safe return, idempotency and ticket invalidation',
)
const w = await customer('orders', waste)
assert.equal(w.Status, '接柜中')
const waiting = await customer('orders', waste)
assert.equal(waiting.Status, '待调度')
await act(waiting.ID, 'cancel', { CancelReason: '等待时间太长' })
await until(w.ID, '等待投放')
await collect(w.ID)
await act(w.ID, 'cancel', why, 409)
assert.equal((await api('admin/' + ord(w.ID) + 'tracking')).CanCancel, false)
await until(w.ID, '已完成')
const dirty = (await snap()).Cabinets.find((v) => v.ID === w.Cabinet)
assert.equal(dirty.Kind, 'waste')
assert.equal(dirty.Clean, false)
const blocked = await customer('orders', waste)
assert.equal(blocked.Status, '待调度')
await act(blocked.ID, 'cancel', { CancelReason: '计划有变' })
await A('clean', { Cabinet: w.Cabinet })
console.log(
  'PASS immediate waste, queue, cancellation, collection, cleaning gate',
)
await step(100)
const start = (await snap()).Regions.find((v) => v.ID === 'R1').Now + 35
await A('schedule', {
  Schedule: {
    Name: '混合测试',
    Stops: 'R1-A',
    Robot: 'OR-104',
    Start: start,
    Reserve: 60,
    Capacity: 1,
    Enabled: true,
  },
})
const run = (await snap()).Schedules.find((v) => v.Name === '混合测试')
const reserved = await customer('orders', { ...waste, Run: run.ID })
await customer('orders', { ...waste, Run: run.ID }, 409)
await A('schedule', { Schedule: { ...run, Capacity: 2 } })
const shared = await customer('orders', { ...waste, Run: run.ID })
const f = await food(4)
await load(f)
const par = await customer('orders', parcel)
for (const op of ['claim', 'pickup-confirm', 'load-open', 'load-confirm'])
  await call('courier', 'courier/tasks/' + par.ID + '/' + op, {
    Weight: 720,
    Count: 1,
  })
await A(ord(f.ID) + 'dispatch', { Robot: 'OR-104' }, 409)
await A(ord(f.ID) + 'dispatch', { Robot: 'OR-201' }, 409)
await A(ord(f.ID) + 'dispatch', { Robot: 'OR-101' })
await A(ord(f.ID) + 'reassign', { Robot: 'OR-102' })
await step(35)
const mixed = (await snap()).Routes.filter((rt) => rt.RegionID === 'R1')
assert.equal(mixed.length, 3)
assert.equal(new Set(mixed.map((rt) => rt.Robot)).size, 3)
assert.equal(new Set(mixed.map((rt) => rt.Cabinet)).size, 3)
assert.equal(mixed.find((rt) => rt.Run === run.ID).Robot, 'OR-104')
await until(shared.ID, '收运中')
await act(shared.ID, 'cancel', { CancelReason: '临时要出门' })
const reduced = await snap()
assert.equal(reduced.Schedules.find((s) => s.ID === run.ID).Used, 1)
assert(reduced.Tasks.some((t) => t.OrderID === reserved.ID))
assert(!reduced.Tasks.some((t) => t.OrderID === shared.ID))
await act(f.ID, 'cancel', why, 409)
await until(f.ID, '到达待取')
await collect(f.ID)
await until(par.ID, '到达待取')
await collect(par.ID)
await until(reserved.ID, '等待投放')
await collect(reserved.ID)
await step(110)
assert.equal((await track(reserved.ID)).Status, '已完成')
console.log(
  'PASS scheduled capacity, mixed dispatch, exclusive resources, protected vehicle, reassignment',
)
const fail = await food(5)
await load(fail)
await until(fail.ID, '配送中')
const rt = (await snap()).Routes.find((v) => v.Cabinet === fail.Cabinet)
for (const type of [
  '离线',
  '低电量',
  '定位过期',
  '电梯失败',
  '柜门未关',
  '锁紧失败',
]) {
  const device = ['柜门未关', '锁紧失败'].includes(type)
    ? { Cabinet: rt.Cabinet }
    : { Robot: rt.Robot }
  const pos = (await snap()).Robots.find((v) => v.ID === rt.Robot).Node
  await fault(device, type)
  await step(10)
  const after = await snap()
  assert.equal(after.Robots.find((v) => v.ID === rt.Robot).Node, pos)
  assert(after.Routes.find((v) => v.ID === rt.ID).Paused)
  await A(ord(fail.ID) + 'resume', {}, 409)
  await fault(device, '')
  await A(ord(fail.ID) + 'resume')
}
await until(fail.ID, '到达待取')
await collect(fail.ID)
await step(100)
console.log(
  'PASS offline, low battery, stale pose, elevator, door and lock interlocks',
)
const loaded = await food('split1')
const unloaded = await food('split2')
assert.equal(loaded.Cabinet, unloaded.Cabinet)
await load(loaded)
await step(22)
const moved = await track(unloaded.ID)
assert.equal(moved.Status, '待装柜')
assert(moved.Cabinet && moved.Cabinet !== loaded.Cabinet)
assert.notEqual((await track(loaded.ID)).Status, '待调度')
await act(unloaded.ID, 'cancel', { CancelReason: '地址填错了' })
await until(loaded.ID, '到达待取')
await collect(loaded.ID)
await step(100)
const concurrent = await food('race')
await load(concurrent)
const attempts = await Promise.allSettled(
  [1, 2, 3].map(() => A(ord(concurrent.ID) + 'dispatch')),
)
assert.equal(attempts.filter((v) => v.status === 'fulfilled').length, 1)
assert.equal(
  (await snap()).Routes.filter((v) => v.Cabinet === concurrent.Cabinet).length,
  1,
)
await until(concurrent.ID, '到达待取')
await collect(concurrent.ID)
await step(110)
console.log(
  'PASS batch release, reassigned unopened slot and concurrent dispatch',
)
await A('clean', { Cabinet: w.Cabinet })
const loneStart = (await snap()).Regions.find((v) => v.ID === 'R1').Now + 10
await A('schedule', {
  Schedule: {
    Name: '保留固定站点',
    Stops: 'R1-A',
    Robot: 'OR-104',
    Start: loneStart,
    Reserve: 60,
    Capacity: 2,
    Enabled: true,
  },
})
const loneRun = (await snap()).Schedules.find((v) => v.Name === '保留固定站点')
const only = await customer('orders', { ...waste, Run: loneRun.ID })
await until(only.ID, '收运中')
await act(only.ID, 'cancel', why)
const activeRun = await snap()
const fixed = activeRun.Routes.find((rt) => rt.Run === loneRun.ID)
assert(
  activeRun.Tasks.some(
    (t) => t.RouteID === fixed.ID && t.Kind === '固定停靠' && !t.OrderID,
  ),
)
await step(210)
const done = (await snap()).Schedules.find((v) => v.ID === loneRun.ID)
assert.equal(done.Status, '已完成')
assert.equal(done.Done, 0)
const contest = await customer('orders', waste)
await until(contest.ID, '等待投放')
const ticket = await act(contest.ID, 'ticket')
const outcomes = await Promise.all(
  ['cancel', 'collect'].map((action) =>
    fetch(url + 'customer/' + ord(contest.ID) + action, {
      method: 'POST',
      headers: { 'x-token': tokens.student },
      body: JSON.stringify(action === 'cancel' ? why : ticket),
    }),
  ),
)
assert.deepEqual(outcomes.map((r) => r.status).sort(), [200, 409])
const finalStatus = outcomes[0].ok ? '已取消' : '已完成'
await step(110)
assert.equal((await track(contest.ID)).Status, finalStatus)
console.log('PASS simultaneous cancellation and deposit only commit once')
const restart = await food(6)
await A(ord(restart.ID) + 'load-open', {
  Cabinet: restart.Cabinet,
  Tail: '9527',
})
fs.writeFileSync('.local/restart.json', JSON.stringify({ ID: restart.ID }))
