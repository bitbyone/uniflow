import { expect, test, type Page } from '@playwright/test'
import { button, dialog, field, persona, prompt, rows, tell } from './helpers.ts'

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

// The browsers of a test have no keyboard, only what it does.
const seen = (page: Page, height?: number) => page.evaluate((h) => {
  if (h) Object.defineProperty(visualViewport, 'height', { value: h, configurable: true })
  else delete (visualViewport as { height?: number }).height
  visualViewport!.dispatchEvent(new Event('resize'))
}, height)

test('on a phone a text is written on the whole screen, over the keyboard', async ({ page, isMobile }) => {
  test.skip(!isMobile)
  const id = await persona(page, 'Written')
  await tell(page, id, { Role: 'You write at length.\n'.repeat(40) })
  await page.goto(`/company/personas/${id}`)
  await rows(page).filter({ hasText: 'Role' }).click()
  const role = dialog(page, 'Role')
  const text = role.getByRole('textbox', { name: 'What the agent is told' })
  await text.click()
  await page.keyboard.press('ControlOrMeta+End')
  await seen(page, 330)
  const all = role.locator('[data-full]')
  await expect(async () => {
    expect(await all.boundingBox()).toEqual({ x: 0, y: 0, width: page.viewportSize()!.width, height: 330 })
    expect((await page.locator('.editor').boundingBox())!.height).toBeGreaterThan(250)
    const caret = (await page.locator('.cm-cursor-primary').boundingBox())!
    expect(caret.y).toBeGreaterThan(40)
    expect(caret.y + caret.height).toBeLessThanOrEqual(330)
  }).toPass({ timeout: 5000 })
  await button(role, '{{ }}').click()
  await page.getByRole('option', { name: /me\.name/ }).click()
  if (process.env.SHOT) await page.screenshot({ path: process.env.SHOT })

  // Going back leaves the whole screen only, with what was written.
  await page.keyboard.press('Escape')
  await expect(all).toHaveCount(0)
  await seen(page)
  await expect(button(role, 'Save')).toBeInViewport()
  await expect(role.locator('.uf-placeholder')).toHaveCount(1)
  await text.click()
  await button(role, 'Done').click()
  await expect(all).toHaveCount(0)
  await button(role, 'Save').click()
  await expect(role).toHaveCount(0)
  expect(await prompt(page, id)).toContain('Written')
})

test('over a keyboard a dialog fits in what is seen', async ({ page, isMobile }) => {
  test.skip(!isMobile)
  const id = await persona(page, 'Fitted')
  await page.goto(`/company/personas/${id}`)
  await button(page, 'Edit persona').click()
  const form = dialog(page, 'Persona Fitted')
  await field(form, 'Slack emoji').click()
  await seen(page, 330)
  await expect(async () => {
    const [box, save] = [(await field(form, 'Slack emoji').boundingBox())!, (await button(form, 'Save').boundingBox())!]
    expect(box.y).toBeGreaterThan(40)
    expect(box.y + box.height).toBeLessThan(save.y)
    expect(save.y + save.height).toBeLessThanOrEqual(330)
  }).toPass({ timeout: 5000 })
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}2.png` })
})

test('on a phone a longer field is written on the whole screen too', async ({ page, isMobile }) => {
  test.skip(!isMobile)
  const id = await persona(page, 'Described')
  await page.goto(`/company/personas/${id}`)
  await button(page, 'Edit persona').click()
  const form = dialog(page, 'Persona Described')
  await field(form, 'Description').click()
  await seen(page, 330)
  await page.keyboard.type('Looks after\nthe words.')
  await expect(async () => {
    const box = (await field(form, 'Description').boundingBox())!
    expect(box.width).toBeGreaterThan(page.viewportSize()!.width - 40)
    expect(box.height).toBeGreaterThan(180)
    expect(box.y + box.height).toBeLessThanOrEqual(330)
  }).toPass({ timeout: 5000 })
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}3.png` })
  await button(form, 'Done').click()
  await seen(page)
  await expect(form.locator('[data-full]')).toHaveCount(0)
  // As tall as its words again.
  await expect(async () => expect((await field(form, 'Description').boundingBox())!.height).toBeLessThan(90)).toPass({ timeout: 5000 })
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}4.png` })
  await button(form, 'Save').click()
  await expect(form).toHaveCount(0)
  const all = await (await page.request.get('/api/personas')).json()
  expect(JSON.stringify(all)).toContain('"Looks after the words."')
})
