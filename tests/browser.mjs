import { chromium } from 'playwright-core'
import assert from 'node:assert/strict'
const base = 'http://127.0.0.1:8766/'
const browser = await chromium.launch(
  process.env.CHROME_PATH
    ? { executablePath: process.env.CHROME_PATH }
    : { channel: 'chrome' },
)
const errors = [],
  pages = []
const button = (p, name) => p.getByRole('button', { name, exact: true })
const hit = (p, name) => button(p, name).first().click()
const has = (p, t) =>
  p.getByText(t, { exact: true }).first().waitFor({ state: 'visible' })
async function check(p) {
  const dims = await p.evaluate(() => [
    document.documentElement.scrollWidth,
    innerWidth,
  ])
  assert(dims[0] <= dims[1], p.url() + ' overflow ' + dims)
}
async function login(role) {
  const p = await browser.newPage({
    viewport:
      role === 'admin'
        ? { width: 1366, height: 900 }
        : { width: 375, height: 812 },
  })
  pages.push(p)
  p.setDefaultTimeout(6000)
  p.on('pageerror', (e) => errors.push(role + ' ' + e.message))
  p.on('console', (m) => {
    if (['warning', 'error'].includes(m.type()))
      errors.push(role + ' ' + m.text().slice(0, 220))
  })
  p.on('response', (r) => {
    if (r.status() >= 400) errors.push(role + ' ' + r.url() + ' ' + r.status())
  })
  await p.goto(base + role + '/')
  await p
    .locator('[type=password]')
    .fill(process.env.DEMO_PASSWORD || 'Orihub2026!')
  await hit(p, '登录')
  await has(p, '生活三区')
  await check(p)
  return p
}
async function avatar(page, role) {
  const trigger = () => hit(page, '更换头像')
  await trigger()
  await button(page, '默认头像 2').waitFor()
  assert.equal(await button(page, '图库头像').count(), 0)
  await hit(page, '默认头像 4')
  await hit(page, '保存头像')
  await page.locator('dialog').waitFor({ state: 'hidden' })
  await page.reload()
  await trigger()
  assert.equal(
    await button(page, '默认头像 4').getAttribute('aria-pressed'),
    'true',
  )
  const img = await page.locator('.main-face').screenshot()
  const input = page.locator('dialog input[type=file]')
  await input.setInputFiles({
    name: 'fake.txt',
    mimeType: 'text/plain',
    buffer: Buffer.from('invalid'),
  })
  await page.getByRole('alert').filter({ hasText: 'JPG' }).waitFor()
  await input.setInputFiles({
    name: 'local.png',
    mimeType: 'image/png',
    buffer: img,
  })
  await page.getByLabel('照片缩放').fill('1.25')
  await check(page)
  await page.waitForTimeout(850)
  await page.screenshot({ path: '.local/avatar-' + role + '.png' })
  await hit(page, '保存头像')
  await page.locator('dialog').waitFor({ state: 'hidden' })
  await page.reload()
  await page.locator('img[alt=个人头像][src^="data:image/jpeg"]').waitFor()
  await trigger()
  await hit(page, '默认头像 1')
  await hit(page, '保存头像')
  await page.locator('dialog').waitFor({ state: 'hidden' })
  await trigger()
  await hit(page, '图库头像')
  await hit(page, '移除图库头像')
  await hit(page, '保存头像')
  await page.locator('dialog').waitFor({ state: 'hidden' })
  await trigger()
  await button(page, '默认头像 1').waitFor()
  assert.equal(await button(page, '图库头像').count(), 0)
  await hit(page, '关闭头像设置')
  console.log(
    'PASS ' +
      role +
      ' avatar presets, validation, gallery upload, zoom, persistence and removal',
  )
}
async function api(path, data) {
  const r = await fetch(base + 'api/' + path, {
    method: data ? 'POST' : 'GET',
    headers: { 'x-token': token },
    body: data ? JSON.stringify({ RegionID: 'R1', ...data }) : undefined,
  })
  const res = await r.json()
  assert(r.ok, res.msg)
  return res.data
}
const step = (n) => api('simulation/step', { Steps: n })
let token
try {
  const a = await login('admin')
  await avatar(a, 'admin')
  token = await a.evaluate(() => localStorage.getItem('orihub-admin'))
  await api('simulation/speed', { Speed: 0 })
  await hit(a, '放大')
  await hit(a, '还原')
  await a.getByText('集中调度', { exact: true }).click()
  await a.waitForURL('**/dispatch')
  await a.reload()
  await has(a, '底盘运行')
  await check(a)
  await a.getByText('订单中心', { exact: true }).click()
  await a.getByPlaceholder('搜索当前列表').fill('301')
  await a.locator('.el-table__body-wrapper tbody tr').first().waitFor()
  await hit(a, '重置')
  await hit(a, '模拟外卖订单')
  const dialog = a.locator('.el-dialog:visible')
  await dialog.locator('.el-select').last().click()
  await a
    .locator('.el-select-dropdown__item:visible')
    .filter({ hasText: 'B栋' })
    .first()
    .click()
  await dialog
    .locator('.el-form-item')
    .filter({ hasText: '房间号' })
    .locator('input')
    .fill('812')
  await hit(a, '确认提交')
  await a.getByPlaceholder('手机尾号').fill('9527')
  await hit(a, '核验并开门')
  await hit(a, '确认装载并关门')
  await has(a, '待调度')
  const id = await a.locator('.el-drawer .bar b').first().innerText()
  await step(30)
  const c = await login('app')
  await c.getByText('我的订单', { exact: true }).click()
  await c.locator('.block').filter({ hasText: id }).click()
  await c.reload()
  await hit(c, '申请提前取餐')
  await has(c, '撤回提前取件')
  await step(25)
  await hit(c, '授权开门并确认取件')
  await hit(c, '确认')
  await has(c, '已完成')
  await check(c)
  await step(80)
  console.log(
    'PASS browser admin map, queue, filters, mock food, load, H5 early pickup',
  )
  await c.goto(base + 'app/parcel')
  await c.getByPlaceholder('请输入虚构取件码').fill('T-55')
  await c.getByText('授权接单快递员使用取件信息').click()
  await hit(c, '确认下单')
  await hit(c, '确认')
  await c.waitForURL('**/orders/*')
  await has(c, '待接单')
  await check(c)
  const pid = c.url().split('/').pop()
  const k = await login('courier')
  const job = k.locator('.card').filter({ hasText: pid })
  await hit(job, '立即接单')
  await hit(k, '确认')
  await k.waitForURL('**/tasks/*')
  await k.reload()
  await check(k)
  await hit(k, '核验并确认取件')
  await hit(k, '确认')
  await hit(k, '申请开启指定格口')
  await hit(k, '确认装载并关门')
  await has(k, '待调度')
  await step(85)
  await hit(c, '授权开门并确认取件')
  await hit(c, '确认')
  await has(c, '已完成')
  await k.goto(base + 'courier/earnings')
  await k.locator('.block').filter({ hasText: '可结算' }).waitFor()
  await check(k)
  console.log(
    'PASS browser customer parcel, courier claim, handoff, delivery, earnings',
  )
  await c.goto(base + 'app/waste')
  await hit(c, '确认下单')
  await hit(c, '确认')
  await c.waitForURL('**/orders/*')
  await has(c, '接柜中')
  await step(30)
  await has(c, '收运中')
  await hit(c, '取消订单')
  await hit(c, '暂不取消')
  await hit(c, '取消订单')
  await hit(c, '确认取消')
  await has(c, '请选择取消原因')
  await c.getByRole('radio', { name: '机器人超时未到' }).click()
  await c.waitForTimeout(350)
  await c.screenshot({ path: '.local/cancel-preset.png' })
  await hit(c, '确认取消')
  await c.locator('.hero h1').filter({ hasText: '已取消' }).waitFor()
  await c.reload()
  await c
    .locator('.cancellation')
    .filter({ hasText: '机器人超时未到' })
    .waitFor()
  assert.equal(await button(c, '取消订单').count(), 0)
  await step(100)
  await c.goto(base + 'app/waste')
  await hit(c, '确认下单')
  await hit(c, '确认')
  await has(c, '接柜中')
  await step(65)
  await hit(c, '确认投放并关盖')
  await hit(c, '确认')
  await has(c, '已收集')
  assert.equal(await button(c, '取消订单').count(), 0)
  await step(80)
  await has(c, '已完成')
  await c.goto(base + 'app/waste')
  await c.getByText('预约班次', { exact: true }).click()
  await c.getByLabel('选择班次').selectOption({ index: 1 })
  await hit(c, '确认下单')
  await hit(c, '确认')
  await has(c, '已预约')
  await hit(c, '取消订单')
  await c.getByRole('radio', { name: '其他', exact: true }).click()
  await hit(c, '确认取消')
  await has(c, '请填写具体取消原因')
  const text = '临时出差，回来再预约'
  await c.getByPlaceholder('请填写具体原因，请勿包含隐私信息').fill(text)
  await c.screenshot({ path: '.local/cancel-other.png' })
  await hit(c, '确认取消')
  await c.locator('.hero h1').filter({ hasText: '已取消' }).waitFor()
  await a.goto(base + 'admin/orders')
  await a.getByPlaceholder('搜索当前列表').fill(text)
  const row = a
    .locator('.el-table__body-wrapper tbody tr')
    .filter({ hasText: text })
    .first()
  await row.getByText('已取消').waitFor()
  await hit(row, '订单详情')
  await a.locator('.el-drawer').getByText(text, { exact: true }).waitFor()
  await a
    .locator('.el-drawer')
    .getByText('已预约', { exact: true })
    .first()
    .waitFor()
  await a.waitForTimeout(450)
  await a.screenshot({ path: '.local/cancel-admin.png' })
  console.log('PASS browser immediate waste + reservation and cancellation')
  for (const path of [
    'devices',
    'regions',
    'schedules',
    'staff',
    'finance',
    'incidents',
    'logs',
  ]) {
    await a.goto(base + 'admin/' + path)
    await a.locator('.el-table').waitFor()
    await check(a)
    if (path === 'regions') {
      await a.getByText('地址与拓扑').click()
      await hit(a, '新增节点')
      await hit(a, '取消')
    }
    if (path === 'finance') {
      const ev = a.waitForEvent('download')
      await hit(a, '导出 CSV')
      assert((await ev).suggestedFilename().endsWith('.csv'))
    }
  }
  for (const [page, role] of [
    [c, 'app'],
    [k, 'courier'],
  ]) {
    await page.goto(base + role + '/profile')
    await check(page)
    await avatar(page, role)
    await hit(page, '退出登录')
    await hit(page, '确认')
    await button(page, '登录').waitFor()
  }
  await a.locator('header .account').hover()
  await a.getByText('退出登录', { exact: true }).click()
  await button(a, '登录').waitFor()
  assert.deepEqual(errors, [])
  console.log(
    'PASS browser all entries, 375px, deep links, admin tables/export, logout, console',
  )
} catch (e) {
  console.error(errors)
  for (const [i, p] of pages.entries()) {
    console.log(i, p.url(), (await p.locator('body').innerText()).slice(-420))
    await p.screenshot({ path: '.local/failure-' + i + '.png' })
  }
  throw e
} finally {
  await browser.close()
}
