import { expect, test } from '@playwright/test'
import { expectNoErrors, watchErrors } from './helpers'

// The layout for a foldable phone (fold.ts), at the size of an open foldable iPhone.
test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('mediarium-fold', 'on')
    Object.defineProperty(navigator, 'standalone', { get: () => true })
  })
})

test('held sideways, the side strip holds the profile, theme and tool buttons', async ({ page }) => {
  const errors = watchErrors(page)
  await page.setViewportSize({ width: 951, height: 669 })
  await page.goto('/')
  // directly in the body: an iPhone cuts it off inside the header
  const rail = page.locator('body > .fold-rail')
  await expect(rail).toBeVisible()
  await expect(page.locator('.avatar')).toHaveCount(1)
  const strip = (await rail.boundingBox())!
  const main = (await page.locator('.content').boundingBox())!
  expect(strip.x, 'the strip does not cover the page').toBeGreaterThanOrEqual(main.x + main.width)
  for (const b of await rail.locator('button, a').all()) {
    const r = (await b.boundingBox())!
    expect(r.y).toBeGreaterThanOrEqual(strip.y)
    expect(r.y + r.height, 'every button fits in the strip').toBeLessThanOrEqual(strip.y + strip.height)
  }
  await rail.locator('.avatar').click()
  const menu = (await page.locator('.menu-pop').boundingBox())!
  expect(menu.x).toBeGreaterThanOrEqual(0)
  expect(menu.x + menu.width, 'the profile menu opens beside the strip').toBeLessThanOrEqual(strip.x)
  await page.keyboard.press('Escape')
  const play = rail.locator('.side-tool.play')
  if (await play.count()) {
    await play.click()
    const list = page.locator('.side-menu')
    await list.evaluate((el) => Promise.all(el.getAnimations().map((a) => a.finished)))
    const box = (await list.boundingBox())!
    expect(box.y, 'the players menu fits the screen').toBeGreaterThanOrEqual(0)
    expect(box.x + box.width, 'and opens beside the strip').toBeLessThanOrEqual(strip.x)
    await page.keyboard.press('Escape')
  }
  await rail.locator('.help-tool').click()
  await expect(page).toHaveURL(/\/help/)
  await expectNoErrors(errors)
})

test('on the closed phone held sideways the profile menu stays above the bottom bar', async ({ page }) => {
  await page.setViewportSize({ width: 678, height: 466 })
  await page.goto('/')
  await page.locator('.fold-rail .avatar').click()
  const menu = (await page.locator('.menu-pop').boundingBox())!
  const bar = (await page.locator('.bottom-nav').boundingBox())!
  expect(menu.y + menu.height).toBeLessThanOrEqual(bar.y)
})

test('turning the phone moves the buttons between the header and the strip', async ({ page }) => {
  await page.setViewportSize({ width: 669, height: 951 })
  await page.goto('/')
  await expect(page.locator('.topbar .avatar')).toBeVisible()
  await expect(page.locator('.fold-rail')).toHaveCount(0)
  await page.setViewportSize({ width: 951, height: 669 })
  await expect(page.locator('.fold-rail .avatar')).toBeVisible()
  await expect(page.locator('.topbar .avatar')).toHaveCount(0)
  await page.setViewportSize({ width: 669, height: 951 })
  await expect(page.locator('.topbar .avatar')).toBeVisible()
})

test('the app on an iPhone home screen asks for the whole screen and does not scroll', async ({ page }) => {
  await page.setViewportSize({ width: 669, height: 951 })
  await page.goto('/')
  await expect(page.locator('.bottom-nav')).toBeVisible()
  const seen = await page.evaluate(() => ({
    min: getComputedStyle(document.documentElement).minHeight,
    over: document.documentElement.scrollHeight - window.innerHeight,
    nav: window.innerHeight - document.querySelector('.bottom-nav')!.getBoundingClientRect().bottom,
  }))
  expect(seen).toEqual({ min: '951px', over: 0, nav: 0 })
})
