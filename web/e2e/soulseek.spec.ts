import { expect, test } from '@playwright/test'
import { expectNoErrors, watchErrors } from './helpers'

// Settings > Downloading > Download rules > Soulseek: automatic searches, the
// order of the sources and the longest wait are saved with the card and shown
// again. slskd itself is not there, so its answers are made up here.
for (const lang of ['en', 'de', 'ru']) {
  test(`the Soulseek card saves its automatic searches (${lang})`, async ({ page }, info) => {
    const errors = watchErrors(page)
    let saved: Record<string, unknown> = { automatic: false, sourceOrder: '', queueMinutes: 360 }
    let sent: Record<string, unknown> | undefined
    await page.route(/\/api\/modules$/, async (route) => {
      const response = await route.fetch()
      const json = await response.json()
      json.music = { enabled: true, available: true }
      await route.fulfill({ response, json })
    })
    await page.route(/\/api\/settings\/soulseek$/, (route) => {
      if (route.request().method() === 'PUT') {
        sent = route.request().postDataJSON()
        saved = { automatic: sent!.automatic, sourceOrder: sent!.sourceOrder, queueMinutes: sent!.queueMinutes }
      }
      return route.fulfill({ json: { url: 'http://192.168.1.10:5030', hasKey: true, folder: '/data/slskd/downloads', version: '0.22.5', ...saved } })
    })
    await page.addInitScript((l) => localStorage.setItem('mediarium-lang', l), lang)
    await page.goto('/settings/download-rules')
    const card = page.locator('fieldset.group', { has: page.getByPlaceholder('http://192.168.1.10:5030') })
    const wait = card.locator('select').last()
    await expect(wait).toHaveValue('360')
    await expect(card.locator('select')).toHaveCount(1) // the order shows only with the switch on
    await card.getByRole('checkbox').check()
    await card.locator('select').first().selectOption('soulseek,usenet,torrent')
    await wait.selectOption('60')
    await card.locator('button.primary').click()
    await expect.poll(() => sent).toMatchObject({ automatic: true, sourceOrder: 'soulseek,usenet,torrent', queueMinutes: 60, folder: '/data/slskd/downloads' })
    await page.reload()
    await expect(card.getByRole('checkbox')).toBeChecked()
    await expect(card.locator('select').first()).toHaveValue('soulseek,usenet,torrent')
    await expect(wait).toHaveValue('60')
    expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)
    await info.attach('card', { body: await card.screenshot(), contentType: 'image/png' })
    await expectNoErrors(errors)
  })
}
