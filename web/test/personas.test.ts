import { expect, test } from '@playwright/test'
import { begin, button, dialog, field, persona } from './helpers.ts'

test("a new persona's id follows its name until it is written", async ({ page }) => {
  await page.goto('/company/personas')
  await button(page, 'New persona').click()
  const form = dialog(page, 'New persona')
  await begin(page, form, 'Name', 'Šéf bezpečnosti 2')
  await expect(field(form, 'ID')).toHaveValue('sef-bezpecnosti-2')
  await field(form, 'ID').fill('security')
  await field(form, 'Name').fill('Someone else')
  await expect(field(form, 'ID')).toHaveValue('security')
})

test("a persona's id does not change, its name does", async ({ page }) => {
  const id = await persona(page, 'Before')
  await page.goto(`/company/personas/${id}`)
  await button(page, 'Edit persona').click()
  const form = dialog(page, 'Persona Before')
  await expect(field(form, 'ID')).toBeDisabled()
  await field(form, 'Name').fill('After')
  await button(form, 'Save').click()
  await expect(page.getByRole('heading', { name: 'After', exact: true }).first()).toBeVisible()
})

test('a picture is placed, given to a persona and deleted', async ({ page }) => {
  const id = await persona(page, 'Painted')
  await page.goto(`/company/personas/${id}`)
  await button(page, 'Edit persona').click()
  const form = dialog(page, 'Persona Painted')
  await form.locator('input[type=file]').setInputFiles({ name: 'photo.svg', mimeType: 'image/svg+xml',
    buffer: Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" width="300" height="400"><rect width="300" height="400" fill="teal"/><circle cx="150" cy="120" r="80"/></svg>') })

  const place = dialog(page, 'Place the picture')
  const picture = place.locator('.frame img')
  await expect(picture).toHaveAttribute('style', /width: 100%/)
  // The slider goes with the hand, not to its end.
  const track = (await place.locator('wa-slider').locator('#track').boundingBox())!
  await page.mouse.move(track.x + 2, track.y + track.height / 2)
  await page.mouse.down()
  await page.mouse.move(track.x + track.width / 2, track.y + track.height / 2, { steps: 5 })
  await page.mouse.up()
  await expect(picture).toHaveAttribute('style', /width: (29|30|31)\d/)
  await button(place, 'Use it').click()
  await expect(place).toBeHidden()
  await button(form, 'Save').click()
  await expect(form).toBeHidden()
  await expect(page.locator('main img.avatar.large').first()).toHaveAttribute('src', /^\/avatars\/[0-9a-f]{64}\.png$/)

  await button(page, 'Edit persona').click()
  await button(form, 'Delete').click()
  const ask = dialog(page, 'Delete this picture?')
  await expect(ask).toContainText('Painted will have the emoji instead.')
  await button(ask, 'Cancel').click()
  await expect(form.locator('.strip .on')).toHaveAttribute('title', 'Your picture')
  await button(form, 'Delete').click()
  await button(ask, 'Delete').click()
  await expect(form.locator('.strip .on')).toHaveAttribute('title', 'The Slack emoji')
})

test('the faces are in one row on a phone, the last in sight cut in half', async ({ page, isMobile }) => {
  test.skip(!isMobile)
  const id = await persona(page, 'Faced')
  await page.goto(`/company/personas/${id}`)
  await button(page, 'Edit persona').click()
  const form = dialog(page, 'Persona Faced')
  const row = form.locator('.things')
  const all = row.locator('button')
  await expect(form.locator('.strip')).toHaveClass(/after|before/)
  const ys = await all.evaluateAll((els) => new Set(els.map((e) => Math.round(e.getBoundingClientRect().y))).size)
  expect(ys).toBe(1)
  await row.evaluate((e) => (e.scrollLeft = 0))
  await expect(form.locator('.strip')).toHaveClass(/after/)
  const edge = await row.evaluate((e) => e.getBoundingClientRect().right)
  const cut = await all.evaluateAll((els, edge) => els.map((e) => e.getBoundingClientRect()).filter((b) => b.left < edge && b.right > edge).map((b) => (edge - b.left) / b.width), edge)
  expect(cut).toHaveLength(1)
  expect(cut[0]).toBeCloseTo(0.5, 1)
  const [a, b] = [(await all.nth(0).boundingBox())!, (await all.nth(1).boundingBox())!]
  expect(b.x - a.x - a.width).toBeLessThan(9)
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}6.png` })
  // The chosen one is in sight when it opens again.
  await all.last().scrollIntoViewIfNeeded()
  await all.nth(await all.count() - 2).click()
  await expect(form.locator('.strip')).not.toHaveClass(/after/)
})
