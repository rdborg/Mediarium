import { expect, test, type Page } from '@playwright/test'
import { expectNoErrors, watchErrors } from './helpers'

// What is set stays set: every switch on these pages is flipped, the page is
// loaded again, and each one has to show the new state. Then all go back.
const switches = (page: Page) => page.locator('main input[type="checkbox"]')
const states = (page: Page) => switches(page).evaluateAll((all) => all.map((e) => (e as HTMLInputElement).checked))

// Opens the page and numbers its switches: one is disabled while it saves, so
// counting only the enabled ones would press the wrong one.
async function open(page: Page, path: string) {
  await page.goto(path)
  await expect(switches(page).first()).toBeEnabled()
  await page.waitForLoadState('networkidle')
  await page.evaluate(() => document.querySelectorAll('main details').forEach((d) => ((d as HTMLDetailsElement).open = true)))
  await switches(page).evaluateAll((all) => all.forEach((e, i) => e.setAttribute('data-e2e', String(i))))
}

async function flipAll(page: Page) {
  const n = await switches(page).count()
  for (let i = 0; i < n; i++) {
    const one = page.locator(`main [data-e2e="${i}"]`)
    await expect(one).toBeEnabled()
    const on = await one.isChecked()
    await one.evaluate((e) => (e as HTMLInputElement).click())
    await expect(one).toBeChecked({ checked: !on })
    // Pages with a Save button for a card keep the change until it is pressed; the others save at once.
    const save = one.locator('xpath=ancestor::*[self::fieldset or self::section][1]').getByRole('button', { name: 'Save', exact: true })
    if ((await save.count()) > 0 && (await save.first().isEnabled())) {
      const saved = page.waitForResponse((r) => r.request().method() === 'PUT')
      await save.first().evaluate((e) => (e as HTMLButtonElement).click())
      expect((await saved).ok()).toBe(true)
    }
    await expect(one).toBeEnabled()
    await page.waitForLoadState('networkidle')
  }
}

for (const path of ['/settings/automation', '/settings/naming']) {
  test(`every switch on ${path} is kept`, async ({ page }) => {
    test.setTimeout(60_000)
    const errors = watchErrors(page)
    await open(page, path)
    const before = await states(page)
    expect(before.length).toBeGreaterThan(1)
    await flipAll(page)
    await open(page, path)
    expect(await states(page)).toEqual(before.map((on) => !on))
    await flipAll(page)
    await open(page, path)
    expect(await states(page)).toEqual(before)
    await expectNoErrors(errors)
  })
}

test('the look for new browsers counts until somebody picks one', async ({ page, browser, baseURL }) => {
  await page.goto('/settings/general')
  const saved = page.waitForResponse((r) => r.request().method() === 'PUT' && r.url().endsWith('/api/settings'))
  await page.getByLabel('Look for new browsers').selectOption('light simple')
  const answer = await saved

  const context = await browser.newContext({ baseURL, storageState: { cookies: [], origins: [] } }) // nobody is signed in and nothing is saved
  const other = await context.newPage()
  try {
    expect(answer.ok()).toBe(true)
    const root = other.locator('html')
    await other.goto('/')
    await expect(root).toHaveAttribute('data-theme', 'light')
    await expect(root).toHaveAttribute('data-look', 'simple')
    await other.evaluate(() => {
      localStorage.setItem('mediarium-theme', 'dark')
      localStorage.setItem('mediarium-simple', '0')
    })
    await other.reload()
    await expect(root).toHaveAttribute('data-theme', 'dark')
    await expect(root).not.toHaveAttribute('data-look', 'simple')
  } finally {
    await context.close()
    await page.request.put('/api/settings', { data: { defaultLook: '' } })
  }
})

// Mediarium keeps using the anime folders with Anime switched off, so their
// fields have to stay reachable (discussion #269).
test('a missing anime folder can be removed while Anime is off', async ({ page }) => {
  const errors = watchErrors(page)
  try {
    expect((await page.request.put('/api/settings/anime', { data: { path: '/no-such-anime' } })).ok()).toBe(true)
    await page.goto('/settings/media')
    await page.getByText('The anime library also uses').getByRole('link', { name: 'Media types' }).click()
    const card = page.locator('.anime-settings')
    await expect(card.getByText('Anime is switched off')).toBeVisible()
    await card.getByPlaceholder('/anime', { exact: true }).fill('')
    await card.getByRole('button', { name: 'Save' }).click()
    await expect(card).toHaveCount(0)
    expect((await (await page.request.get('/api/settings/anime')).json()).path).toBe('')
  } finally {
    await page.request.put('/api/settings/anime', { data: { path: '' } })
  }
  await expectNoErrors(errors)
})
