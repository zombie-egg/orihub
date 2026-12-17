import { chromium } from 'playwright-core'
import assert from 'node:assert/strict'
const browser = await chromium.launch(
  process.env.CHROME_PATH
    ? { executablePath: process.env.CHROME_PATH }
    : { channel: 'chrome' },
)
const errors = []
async function login(role) {
  const p = await browser.newPage({
    viewport:
      role === 'admin'
        ? { width: 1366, height: 900 }
        : { width: 375, height: 812 },
  })
  p.setDefaultTimeout(14000)
  p.on('pageerror', (e) =>
    errors.push(e.message.slice(0, 120).replace(/[a-f0-9]{32}/gi, '***')),
  )
  p.on('response', (r) => {
    if (r.status() >= 400) errors.push([new URL(r.url()).pathname, r.status()])
  })
  await p.goto('http://127.0.0.1:8766/' + role + '/')
  await p
    .locator('input[type=password]')
    .fill(process.env.DEMO_PASSWORD || 'Orihub2026!')
  await p.getByRole('button', { name: '登录' }).click()
  await p.getByText('生活三区', { exact: true }).first().waitFor()
  return p
}
try {
  const p = await login('admin')
  const click = (t) => p.getByText(t, { exact: true }).first().click()
  const edit = async () => {
    await click('地图选区')
    await p.locator('.geo-edit .ori-search input').waitFor()
    await p.waitForTimeout(550)
  }
  const save = async () => {
    const saved = p.waitForResponse((r) =>
      r.url().endsWith('/api/admin/region-map'),
    )
    await click('保存标注')
    const response = await saved
    assert.equal(response.status(), 200)
    return (await response.json()).data
  }
  const canvas = p.locator('.geo-edit .ori-geo-base')
  const pick = async (x, y) => {
    await canvas.click({ position: { x, y } })
    await p.waitForTimeout(105)
  }
  await click('区域管理')
  await edit()
  await click('选点')
  await p.locator('.ori-search input').fill('陵水')
  await p.locator('.ori-search input').press('Enter')
  await p.locator('.ori-search section button').first().click()
  await p.waitForTimeout(700)
  await pick(392, 239)
  const point = await save()
  assert.equal(point.MapPath.length, 1)
  console.log('PASS live place search and point')
  await p.reload()
  await p.getByText('已选点', { exact: true }).waitFor()
  await edit()
  await click('圈选')
  const rect = await canvas.boundingBox()
  await p.mouse.move(rect.x + 250, rect.y + 210)
  await p.mouse.down()
  await p.mouse.move(rect.x + 360, rect.y + 240, { steps: 10 })
  await p.mouse.up()
  await p.waitForTimeout(650)
  assert.match(await p.locator('.geo-notes strong').innerText(), /^0 /)
  await pick(260, 180)
  await pick(510, 160)
  assert.equal(
    await p.getByRole('button', { name: '保存标注' }).isDisabled(),
    true,
  )
  await pick(580, 355)
  await click('撤销')
  await pick(555, 340)
  await pick(260, 330)
  await p.waitForTimeout(500)
  await p.screenshot({ path: '.local/region-polygon.png' })
  const polygon = await save()
  assert.equal(polygon.MapPath.length, 4)
  console.log('PASS polygon and undo')
  await p.reload()
  await p.getByText('已圈选', { exact: true }).waitFor()
  await click('运营总览')
  await p.locator('.ori-geo-label').first().waitFor()
  await p.waitForTimeout(2200)
  await p.screenshot({ path: '.local/geo-overview.png' })
  await p.locator('.ori-geo-label').first().click()
  await click('模拟拓扑')
  await p.locator('.canvas svg').first().waitFor()
  for (const role of ['app', 'courier']) {
    const m = await login(role)
    if (role === 'app')
      await m.getByRole('button', { name: '选择常用地址' }).click()
    else await m.getByText('我的', { exact: true }).last().click()
    await m
      .getByText(role === 'app' ? '地图选址' : '查看配送区域', { exact: true })
      .click()
    await m.locator('.ori-geo-label').first().waitFor()
    await m.waitForTimeout(2300)
    await m.screenshot({ path: '.local/geo-' + role + '.png' })
    if (role === 'app') {
      const search = m.locator('.ori-search input')
      assert.equal(
        await search.evaluate((el) => getComputedStyle(el).fontSize),
        '16px',
      )
      const scale = await m.evaluate(() => visualViewport.scale)
      await search.fill('北京市天安门')
      assert.equal(await m.evaluate(() => visualViewport.scale), scale)
      await m.locator('.ori-search input').press('Enter')
      await m.locator('.ori-search section button').first().click()
      await m
        .getByText('机器人暂未部署该区域，敬请期待', { exact: true })
        .waitFor()
      await m.getByRole('button', { name: '还原' }).click()
      await m.locator('.ori-geo-label').first().click()
      await m.locator('.ori-geo').waitFor({ state: 'hidden' })
    }
    await m.close()
    console.log('PASS ' + role + ' map')
  }
  await click('区域管理')
  await edit()
  await click('清空')
  await click('保存标注')
  await click('确定')
  await p.getByText('未标注', { exact: true }).first().waitFor()
  assert.deepEqual(errors, [])
  console.log('PASS clear and topology switch')
} finally {
  console.log(errors)
  await browser.close()
}
