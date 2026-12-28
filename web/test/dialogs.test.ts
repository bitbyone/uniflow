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

test('nor does a text opened on the Blocks page', async ({ page }) => {
  const name = `Seen ${Math.random().toString(36).slice(2, 7)}`
  await page.request.post('/api/blocks/change', { data: { blocks: [{ id: -1, kind: 'text', project_id: 0, name, text: 'Words.', library: true }] } })
  await page.goto('/company/blocks')
  await button(page, name).click()
  await expect(dialog(page, name).getByRole('textbox', { name: 'What the agent is told' })).toBeVisible()
  await page.waitForTimeout(500)
  expect(await writing(page)).toBe(false)
  // Nor its frame, which some browsers take for the first thing to focus.
  await expect(page.locator('.editor:focus-within')).toHaveCount(0)
})

test('a persona with no blocks has a page', async ({ page }) => {
  const id = await persona(page, 'Bare')
  await page.goto(`/company/personas/${id}`)
  await expect(page.getByRole('heading', { name: 'Bare' }).first()).toBeVisible()
  await expect(page.getByText('Nothing here yet.')).toBeVisible()
})

test('the search moves nothing as it opens', async ({ page }) => {
  await page.goto('/company/personas')
  const search = page.locator('button.open').filter({ visible: true }).first()
  const before = await search.boundingBox()
  await search.click()
  await expect(page.getByPlaceholder('A task, a project or a page').filter({ visible: true }).first()).toBeVisible()
  expect(await search.boundingBox()).toEqual(before)
})
