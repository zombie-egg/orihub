import assert from 'node:assert/strict'
import { chromium, webkit } from 'playwright-core'

const engine = process.argv.includes('--webkit') ? webkit : chromium
const browser = await engine.launch(
  engine === webkit
    ? {}
    : process.env.CHROME_PATH
      ? { executablePath: process.env.CHROME_PATH }
      : { channel: 'chrome' },
)
try {
  for (const role of ['app', 'courier']) {
    const url = 'http://127.0.0.1:8766/' + role + '/'
    const p = await browser.newPage({
      isMobile: true,
      hasTouch: true,
      viewport: { width: 375, height: 667 },
      deviceScaleFactor: 2,
    })
    p.setDefaultTimeout(8000)
    const btn = (name) => p.getByRole('button', { name, exact: true })
    const screen = () =>
      p.evaluate(() => [
        innerWidth,
        visualViewport.scale,
        document.documentElement.scrollWidth,
      ])
    async function focusFields(selector) {
      const fields = p.locator(selector)
      await fields.first().waitFor()
      for (const field of await fields.all()) {
        const before = await screen()
        const size = await field.evaluate((el) =>
          parseFloat(getComputedStyle(el).fontSize),
        )
        assert(size >= 16, selector + ' is ' + size + 'px')
        await field.focus()
        await p.waitForTimeout(80)
        assert.deepEqual(
          await screen(),
          before,
          selector + ' changed viewport on focus',
        )
        await field.blur()
      }
    }
    await p.goto(url)
    assert.doesNotMatch(
      await p.locator('meta[name=viewport]').getAttribute('content'),
      /maximum-scale|user-scalable=no/,
    )
    await focusFields('.login input')
    await p
      .locator('input[type=password]')
      .fill(process.env.DEMO_PASSWORD || 'Orihub2026!')
    await btn('登录').click()
    await p.locator('.mobile-head').waitFor()
    if (role === 'app') {
      await btn('选择常用地址').click()
      await focusFields('.address-book .van-search input')
      await btn('新增地址').click()
      await focusFields('.address-book .fields input')
      await p.getByPlaceholder('如 301').focus()
      await p.setViewportSize({ width: 375, height: 300 })
      await p.waitForTimeout(180)
      assert.deepEqual(await screen(), [375, 1, 375])
      assert.equal(
        await p
          .locator('.van-tabbar-item')
          .first()
          .evaluate((el) => getComputedStyle(el).flexDirection),
        'column',
      )
      await p.setViewportSize({ width: 375, height: 667 })
      await p.goto(url + 'parcel')
      await focusFields('.van-form input, .van-form select')
      await p.goto(url + 'orders')
      await p
        .locator('button.block')
        .filter({ hasText: '待接单' })
        .first()
        .click()
      await btn('取消订单').click()
      await p.getByRole('radio', { name: '其他', exact: true }).click()
      await focusFields('.cancel-dialog textarea')
      await btn('暂不取消').click()
      await btn('问题反馈').click()
      await focusFields('.van-dialog:visible textarea')
    }
    await p.goto(url + 'profile')
    await btn('编辑姓名').click()
    await focusFields('.van-dialog:visible input')
    await btn('取消').click()
    await p.getByText('修改密码', { exact: true }).first().click()
    await focusFields('.van-dialog:visible input')
    console.log(
      'PASS',
      engine.name(),
      role,
      'mobile field sizes and focus scale',
    )
    await p.close()
  }
} finally {
  await browser.close()
}
