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
  await expect(form.locator('.faces .on')).toHaveAttribute('title', 'Your picture')
  await button(form, 'Delete').click()
  await button(ask, 'Delete').click()
  await expect(form.locator('.faces .on')).toHaveAttribute('title', 'The Slack emoji')
})
