import { expect, test, type Locator, type Page } from '@playwright/test'

// Web Awesome's fields and buttons, by what the person reads on them.
export const button = (at: Page | Locator, name: string | RegExp) => at.getByRole('button', { name }).filter({ visible: true }).first()
export const field = (at: Page | Locator, label: string) => at.getByRole('textbox', { name: label })
// What a dialog holds is in the page, not in the dialog element of its
// shadow, so it is found by its host. A switch or a checkbox is pressed
// there too: its input lies under what is drawn.
export const dialog = (page: Page, title: string) => page.locator(`wa-dialog[open][label="${title}"]`)
export const toggle = (at: Page | Locator, name: string) => at.locator('wa-switch, wa-checkbox').filter({ hasText: name })

// A persona of a test's own, so that tests do not meet.
export async function persona(page: Page, name: string): Promise<string> {
  const id = `${name.toLowerCase()}-${Math.random().toString(36).slice(2, 7)}`
  const res = await page.request.put(`/api/personas/${id}`, { data: { display_name: name, agent: 'claude', face: 'robot', icon: ':robot_face:' } })
  expect(res.ok()).toBe(true)
  return id
}

// Instructions placed on a persona, in this order.
export async function tell(page: Page, id: string, texts: Record<string, string>) {
  const blocks = Object.entries(texts).map(([name, text], i) => ({ id: -1 - i, kind: 'text', project_id: 0, name, text }))
  const res = await page.request.post('/api/blocks/change', { data: { blocks, lists: [{ persona: id, project_id: 0, blocks: blocks.map((b) => b.id) }] } })
  expect(res.ok()).toBe(true)
}

// What a persona is told, as an agent would get it.
export async function prompt(page: Page, id: string): Promise<string> {
  const res = await page.request.get(`/api/blocks/preview?persona=${id}`)
  return ((await res.json()).parts as { text: string }[]).map((p) => p.text).join('')
}

// The names of the blocks in the level's own list, as they are on the page.
export const rows = (page: Page) => page.locator('[data-own] > .block > .row > .name b')

// A menu of a thing, and what is picked in it.
export async function choose(page: Page, thing: string, what: string) {
  await button(page, `What to do with ${thing}`).click()
  await page.getByRole('menuitem', { name: what }).filter({ visible: true }).click()
}

// What a field's text is written in on a phone.
export const composer = (page: Page) => page.locator('dialog:has(> .sheet)')
export async function written(page: Page) {
  await composer(page).getByRole('button', { name: 'Done' }).click()
  await expect(composer(page)).toHaveCount(0)
}
// The first field of a dialog for something new, which one starts in.
export async function begin(page: Page, form: Locator, label: string, text: string) {
  if (test.info().project.name !== 'phone') return field(form, label).fill(text)
  await composer(page).getByRole('textbox', { name: label }).fill(text)
  await written(page)
}
