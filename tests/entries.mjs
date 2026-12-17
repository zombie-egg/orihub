import { chromium } from 'playwright-core'
import { spawn } from 'node:child_process'
import assert from 'node:assert/strict'
const browser = await chromium.launch(
  process.env.CHROME_PATH
    ? { executablePath: process.env.CHROME_PATH }
    : { channel: 'chrome' },
)
const errors = []
try {
  for (const [i, r] of ['admin', 'app', 'courier'].entries()) {
    const dev = 5180 + i
    const vite = spawn(
      'node_modules/.bin/vite',
      ['--mode', r, '--port', String(dev), '--strictPort'],
      { stdio: 'inherit' },
    )
    try {
      for (const port of [8765, dev]) {
        const p = await browser.newPage({
          viewport:
            r === 'admin'
              ? { width: 1366, height: 850 }
              : { width: 375, height: 812 },
        })
        async function checkBrand(dark = false) {
          const logo = p.getByRole('img', { name: 'OriHub', exact: true })
          await logo.waitFor()
          const url = await logo.evaluate(
            (el) => getComputedStyle(el).backgroundImage,
          )
          assert.ok(url.includes('orihub.svg' + (dark ? '#inverse' : '')))
          const res = await p.request.get(
            new URL('/' + r + '/assets/brand/orihub.svg', p.url()).href,
          )
          assert.ok(res.ok())
          const svg = await res.text()
          assert.match(svg, /<path /)
          assert.doesNotMatch(svg, /<image|<text|data:image/)
        }
        p.on('pageerror', (e) => errors.push(e.message))
        p.on('response', (res) => {
          if (res.status() > 399)
            errors.push(new URL(res.url()).pathname + ' ' + res.status())
        })
        await p.goto('http://127.0.0.1:' + port + '/' + r + '/')
        await checkBrand()
        await p
          .locator('[type=password]')
          .fill(process.env.DEMO_PASSWORD || 'Orihub2026!', { timeout: 12000 })
        await p.getByRole('button', { name: '登录' }).click()
        await p
          .getByText('生活三区', { exact: true })
          .first()
          .waitFor({ timeout: 10000 })
        await checkBrand(r === 'admin')
        if (r !== 'admin') await p.locator('.van-tabbar-item').last().click()
        await p.getByRole('button', { name: '更换头像' }).click()
        await p
          .getByRole('button', { name: '默认头像 2' })
          .waitFor({ timeout: 10000 })
        await p.close()
        console.log('PASS', r, port, 'SVG + login + avatar picker')
      }
    } finally {
      vite.kill()
    }
  }
  const doc = await browser.newPage()
  await doc.goto('http://127.0.0.1:8765/swagger/index.html')
  await doc.locator('.opblock').first().waitFor({ timeout: 6000 })
  console.log(
    'PASS Swagger UI operations',
    await doc.locator('.opblock').count(),
  )
  assert.deepEqual(errors, [])
} finally {
  await browser.close()
}
