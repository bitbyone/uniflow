import { expect, test, type Page } from '@playwright/test'
import { button, dialog, field, persona, rows, tell } from './helpers.ts'

// Whether the person would write now: a phone shows its keyboard then.
const writing = (page: Page) => page.evaluate(() => {
  let at = document.activeElement
  while (at?.shadowRoot?.activeElement) at = at.shadowRoot.activeElement
  return !!at && (at.matches('input, textarea') || (at as HTMLElement).isContentEditable)
})

test('a dialog for something new starts in its first field', async ({ page }) => {
  await page.goto('/company/personas')
  await button(page, 'New persona').click()
  await expect(field(dialog(page, 'New persona'), 'Name')).toBeFocused()
})

test('a dialog for what there is takes no focus', async ({ page }) => {
  const id = await persona(page, 'Looked')
  await tell(page, id, { Role: 'You look.' })
  await page.goto(`/company/personas/${id}`)
  await button(page, 'Edit persona').click()
  await expect(field(dialog(page, 'Persona Looked'), 'Name')).toBeVisible()
  await page.waitForTimeout(500) // the focus came late
  expect(await writing(page)).toBe(false)
  await button(dialog(page, 'Persona Looked'), 'Cancel').click()

  await rows(page).filter({ hasText: 'Role' }).click()
  await expect(field(dialog(page, 'Role'), 'Name')).toBeVisible()
  await page.waitForTimeout(500)
  expect(await writing(page)).toBe(false)
})

test('a persona with no blocks has a page', async ({ page }) => {
  const id = await persona(page, 'Bare')
  await page.goto(`/company/personas/${id}`)
  await expect(page.getByRole('heading', { name: 'Bare' }).first()).toBeVisible()
  await expect(page.getByText('Nothing here yet.')).toBeVisible()
})
