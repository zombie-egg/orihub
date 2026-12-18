import assert from 'node:assert/strict'
import { webkit } from 'playwright-core'
import { mkdir } from 'node:fs/promises'
const browser = await webkit.launch()
const directory = process.env.MOBILE_SHOTS || '.local/mobile'
await mkdir(directory, { recursive: true })
try {
  for (const role of ['app', 'courier']) {
    const page = await browser.newPage({
      viewport: { width: 393, height: 852 },
      isMobile: true,
      hasTouch: true,
      deviceScaleFactor: 2,
      reducedMotion: 'reduce',
    })
    page.setDefaultTimeout(8000)
    const url = 'http://127.0.0.1:8766/' + role + '/'
    const capture = async (name) => {
      await page.waitForTimeout(350)
      assert.equal(
        await page.evaluate(() => document.documentElement.scrollWidth),
        393,
      )
      await page.screenshot({
        path: directory + '/' + role + '-' + name + '.png',
      })
    }
    await page.goto(url)
    await capture('login')
    await page
      .locator('input[type=password]')
      .fill(process.env.DEMO_PASSWORD || 'Orihub2026!')
    await page.getByRole('button', { name: '登录', exact: true }).click()
    await page.locator('nav.dock').waitFor()
    const nav = page.locator('nav.dock button')
    assert.deepEqual(
      await nav.allInnerTexts(),
      role === 'app'
        ? ['首页', '订单', '我的']
        : ['接单', '任务', '收益', '我的'],
    )
    for (const t of await nav.all()) {
      const b = await t.boundingBox()
      assert(b.width >= 44 && b.height >= 44)
    }
    await capture('home')
    await page.emulateMedia({ colorScheme: 'dark' })
    await page.locator('.van-theme-dark').first().waitFor()
    await capture('dark')
    await nav.nth(1).click()
    await page.locator('.screen-title').waitFor()
    await capture('list')
    if (role === 'app') {
      await page.locator('button.block').first().click()
      await page.locator('.tracking').waitFor()
      await page.getByRole('button', { name: '放大' }).click()
      assert.equal(
        await page.locator('.map-pan svg').evaluate((el) => el.style.width),
        '150%',
      )
      await page.getByRole('button', { name: '还原' }).click()
      await capture('tracking')
      await page.getByRole('button', { name: '展开详情' }).click()
      await page.locator('.tracking.expanded').waitFor()
      await page.goto(url + 'profile')
    } else {
      await nav.nth(2).click()
      await capture('income')
      await nav.last().click()
    }
    await page.locator('.face').waitFor()
    await capture('profile')
    console.log(
      'PASS WebKit',
      role,
      'light/dark, reduced motion, dock targets, views',
    )
    await page.close()
  }
} finally {
  await browser.close()
}
