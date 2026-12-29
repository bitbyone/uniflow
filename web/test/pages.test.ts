import { expect, test } from '@playwright/test'
import { button, composer, dialog, field } from './helpers.ts'

test("the company's tabs stay where they are from one to another", async ({ page }) => {
  await page.goto('/company')
  const tabs = page.locator('main .tabs a.on').first()
  const places = new Set<number>()
  for (const name of ['For everyone', 'Personas', 'Rooms', 'Blocks', 'What uniflow says']) {
    await page.locator('main .tabs a', { hasText: name }).click()
    await expect(tabs).toHaveText(name)
    places.add(Math.round((await tabs.boundingBox())!.y + await page.evaluate(() => scrollY)))
    if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}-${test.info().project.name}-${name.replaceAll(' ', '')}.png` })
  }
  expect([...places]).toHaveLength(1)
})

test('what else one can do is in the menu beside the main button', async ({ page }) => {
  await page.goto('/company/personas')
  await expect(button(page, 'New persona')).toBeVisible()
  await expect(page.getByRole('menuitem', { name: 'New company agent' })).toBeHidden()
  await button(page, 'More actions').click()
  const item = page.getByRole('menuitem', { name: 'New company agent' })
  await expect(item).toBeVisible()
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}-${test.info().project.name}-menu.png` })
  await item.click()
  // The menu gives the focus back, but not from the dialog it opened.
  const form = test.info().project.name === 'phone' ? composer(page) : dialog(page, 'New company agent')
  await expect(field(form, 'Name')).toBeFocused()
})
