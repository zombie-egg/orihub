import { chromium } from 'playwright-core'
import assert from 'node:assert/strict'

const browser = await chromium.launch(
  process.env.CHROME_PATH
    ? { executablePath: process.env.CHROME_PATH }
    : { channel: 'chrome' },
)
const sizes = [
  [320, 568],
  [360, 640],
  [375, 667],
  [390, 844],
  [430, 932],
  [440, 956],
  [844, 390],
]
try {
  for (const role of ['app', 'courier']) {
    const url = 'http://127.0.0.1:8766/' + role + '/'
    const page = await browser.newPage({
      viewport: { width: 320, height: 568 },
      isMobile: true,
      hasTouch: true,
      deviceScaleFactor: 2,
    })
    page.setDefaultTimeout(8000)
    const button = (name) => page.getByRole('button', { name, exact: true })
    async function check(screen, selector, views = sizes) {
      await page.locator(selector).first().waitFor()
      for (const [width, height] of views) {
        await page.setViewportSize({ width, height })
        await page.evaluate(
          () =>
            new Promise((resolve) =>
              requestAnimationFrame(() =>
                requestAnimationFrame(() => resolve()),
              ),
            ),
        )
        const metrics = await page.evaluate((selector) => {
          const rect = (e) => e.getBoundingClientRect()
          const tab = document.querySelector('.van-tabbar')
          const action = rect(document.querySelector(selector))
          const art = document.querySelector('.hero .art')
          const title = document.querySelector('.hero h1')
          const overlap =
            art &&
            title &&
            rect(title).right > rect(art).left &&
            rect(title).bottom > rect(art).top
          return {
            width: document.documentElement.scrollWidth,
            tab: tab && rect(tab).bottom,
            left: action.left,
            right: action.right,
            bottom: action.bottom,
            overlap,
          }
        }, selector)
        const info =
          role +
          ' ' +
          screen +
          ' ' +
          width +
          '×' +
          height +
          ' ' +
          JSON.stringify(metrics)
        assert(
          metrics.width <= width + 1 &&
            metrics.left >= -1 &&
            metrics.right <= width + 1,
          info,
        )
        if (metrics.tab)
          assert(height - metrics.tab >= 7 && height - metrics.tab <= 17, info)
        if (screen === 'address') {
          assert(metrics.bottom <= height + 1, info)
          if (height === 305) {
            const room = await page.getByPlaceholder('如 301').boundingBox()
            const footer = await page
              .locator('.address-book .foot')
              .boundingBox()
            assert(
              room.y + room.height <= footer.y,
              'focused room obscured by footer',
            )
          }
        }
        if (screen === 'home') assert(!metrics.overlap, info)
        if (width === 320 || height === 390)
          await page.screenshot({
            path:
              '.local/view-' +
              role +
              '-' +
              screen +
              '-' +
              width +
              '-' +
              height +
              '.png',
            scale: 'css',
          })
      }
    }
    await page.goto(url)
    await check('login', '.login .van-button')
    await page
      .locator('input[type=password]')
      .fill(process.env.DEMO_PASSWORD || 'Orihub2026!')
    await button('登录').click()
    await check('home', '.hero')
    if (role === 'app') {
      await button('选择常用地址').click()
      await button('新增地址').click()
      await page.getByPlaceholder('如 301').fill('712')
      await page.waitForTimeout(350)
      await check('address', '.address-book .foot button', [
        ...sizes,
        [320, 305],
      ])
    }
    const routes =
      role === 'app'
        ? ['parcel', 'waste', 'orders', 'profile']
        : ['tasks', 'earnings', 'profile']
    for (const route of routes) {
      await page.goto(url + route)
      await check(
        route,
        route === 'profile'
          ? '.face'
          : route === 'parcel' || route === 'waste'
            ? '.van-form .van-button'
            : route === 'earnings'
              ? '.hero'
              : '.van-tabs',
      )
      if (route === 'orders') {
        await page.locator('.block').first().click()
        await check('track', '.hero')
      }
    }
    console.log(
      'PASS',
      role,
      'responsive screens, 320–440 portrait and 844 landscape',
    )
    await page.close()
  }
} finally {
  await browser.close()
}
