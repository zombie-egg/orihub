import { chromium } from 'playwright-core'
import assert from 'node:assert/strict'
const b = await chromium.launch(
  process.env.CHROME_PATH
    ? { executablePath: process.env.CHROME_PATH }
    : { channel: 'chrome' },
)
let p
try {
  for (const role of ['app', 'courier']) {
    p = await b.newPage({
      viewport: { width: 375, height: 812 },
      isMobile: true,
      hasTouch: true,
    })
    p.setDefaultTimeout(6500)
    const errors = []
    p.on('pageerror', (e) => errors.push(e.message))
    const btn = (name) => p.getByRole('button', { name, exact: true })
    const txt = (text) => p.getByText(text, { exact: true }).first()
    const edit = (val) => p.getByPlaceholder('如 301').fill(val)
    await p.goto('http://127.0.0.1:8766/' + role + '/')
    await p
      .locator('input[type=password]')
      .fill(process.env.DEMO_PASSWORD || 'Orihub2026!')
    await btn('登录').click()
    await p.locator('.mobile-head').waitFor()
    if (role === 'app') {
      const trigger = btn('选择常用地址')
      assert.match(await trigger.innerText(), /301/)
      await trigger.click()
      await btn('新增地址').click()
      await p.getByPlaceholder('如 A栋、创新B栋').fill('逸夫楼')
      await edit('508')
      await btn('保存并使用').click()
      await p.locator('.address-book').waitFor({ state: 'hidden' })
      await p.reload()
      await trigger.waitFor()
      assert.match(await trigger.innerText(), /508/)
      await trigger.click()
      await txt('该楼栋暂未开通配送').waitFor()
      await btn('编辑地址 逸夫楼 508').click()
      await txt('地图选址').click()
      await p.locator('.regions button').filter({ hasText: '双创中心' }).click()
      await btn('创新B栋').click()
      await p.getByPlaceholder('选填，如 3').fill('9')
      await edit('908')
      assert.equal(await btn('创新B栋 201').count(), 0)
      assert.equal(await btn('创新B栋').getAttribute('aria-pressed'), 'true')
      await p.waitForTimeout(350)
      await p.screenshot({ path: '.local/addr-edit.png' })
      await btn('保存并使用').click()
      await p.locator('.address-book').waitFor({ state: 'hidden' })
      assert.match(await trigger.innerText(), /双创中心/)
      await txt('快递代取').click()
      const addr = p
        .locator('.van-cell')
        .filter({ hasText: '送达地址' })
        .first()
      await addr.waitFor()
      assert.match(await addr.innerText(), /创新B栋.*908/)
      await addr.click()
      await p.waitForTimeout(400)
      await p.screenshot({ path: '.local/addr-list.png' })
      await p.locator('.use').filter({ hasText: '301' }).click()
      await p.locator('.address-book').waitFor({ state: 'hidden' })
      assert.match(await addr.innerText(), /生活三区/)
      await addr.click()
      await btn('编辑地址 创新B栋 908').click()
      await btn('删除地址').click()
      await btn('删除').click()
      await txt('1 个地址').waitFor()
      await btn('关闭地址簿').click()
      await p.goto('http://127.0.0.1:8766/app/')
      console.log(
        'PASS saved addresses, free text, reloading, checkout switch, deletion',
      )
    }
    await txt('我的').click()
    await btn('编辑姓名').click()
    await p.getByPlaceholder('请输入姓名').fill('新姓名' + role)
    await btn('保存').click()
    await txt('新姓名' + role).waitFor()
    await p.reload()
    await txt('新姓名' + role).waitFor()
    assert.deepEqual(errors, [])
    assert(await p.evaluate(() => document.body.scrollWidth <= innerWidth))
    console.log('PASS', role, 'profile name')
    await p.close()
  }
} catch (e) {
  await p.screenshot({ path: '.local/addr-error.png' })
  throw e
} finally {
  await b.close()
}
