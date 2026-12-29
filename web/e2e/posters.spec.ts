import { expect, test } from '@playwright/test'

// Posters start to load before they scroll into view, and a long page does not ask for all of them at once.
// The demo library is used.
test('posters load ahead of the scroll, and not all at once', async ({ page }) => {
  await page.goto('/')
  await page.evaluate(() => localStorage.setItem('mediarium-demo', '1'))
  await page.goto('/discover')
  await expect(page.locator('.pcard').first()).toBeVisible()
  const read = () =>
    page.evaluate(() => {
      const box = document.querySelector('.content')!
      const cards = [...document.querySelectorAll('.pcard')]
      const h = window.innerHeight
      // a title without a poster shows the placeholder at once
      const filled = (c: Element) => !!c.querySelector('.pcard-art img, .poster-fallback')
      const top = (c: Element) => c.getBoundingClientRect().top
      return {
        scrolls: box.scrollHeight - box.clientHeight,
        nearEmpty: cards.filter((c) => top(c) < h + 600 && c.getBoundingClientRect().bottom > 0 && !filled(c)).length,
        nearFilled: cards.filter((c) => top(c) >= h && top(c) < h + 600 && c.querySelector('.pcard-art img')).length,
        farFilled: cards.filter((c) => top(c) > h + 1700 && c.querySelector('.pcard-art img')).length,
      }
    })
  await expect.poll(async () => (await read()).scrolls).toBeGreaterThan(2500)
  await expect.poll(async () => (await read()).nearEmpty).toBe(0)
  const seen = await read()
  expect(seen.nearFilled, 'cards below the screen have their picture already').toBeGreaterThan(0)
  await page.waitForTimeout(2500)
  expect((await read()).farFilled, 'cards far down the page wait').toBe(0)
  await page.evaluate(() => document.querySelector('.content')!.scrollBy(0, 1500))
  await expect.poll(async () => (await read()).nearEmpty).toBe(0)
})
