import { expect, test } from '@playwright/test'
import { button, choose, dialog, persona, prompt, rows, tell } from './helpers.ts'

test('blocks are moved, by the menu and by the keyboard', async ({ page }) => {
  const id = await persona(page, 'Mover')
  await tell(page, id, { One: 'First.', Two: 'Second.', Three: 'Third.' })
  await page.goto(`/company/personas/${id}`)
  await expect(rows(page)).toHaveText(['One', 'Two', 'Three'])
  await choose(page, 'One', 'Move down')
  await expect(rows(page)).toHaveText(['Two', 'One', 'Three'])
  await page.getByRole('button', { name: /^Move Three/ }).press('ArrowUp')
  await expect(rows(page)).toHaveText(['Two', 'Three', 'One'])
  expect(await prompt(page, id)).toMatch(/Second\.\s+Third\.\s+First\./)
})

test('a block is dragged by its grip', async ({ page }) => {
  const id = await persona(page, 'Dragger')
  await tell(page, id, { One: 'First.', Two: 'Second.', Three: 'Third.' })
  await page.goto(`/company/personas/${id}`)
  const grip = (await page.getByRole('button', { name: /^Move Three/ }).boundingBox())!
  const first = (await rows(page).first().boundingBox())!
  await page.mouse.move(grip.x + 5, grip.y + 5)
  await page.mouse.down()
  await page.mouse.move(first.x, first.y - 4, { steps: 6 })
  await page.mouse.up()
  await expect(rows(page)).toHaveText(['Three', 'One', 'Two'])
})

test('picked blocks become a group', async ({ page }) => {
  const id = await persona(page, 'Grouper')
  await tell(page, id, { One: 'First.', Two: 'Second.', Three: 'Third.' })
  await page.goto(`/company/personas/${id}`)
  await button(page, 'Select').click()
  await page.locator('wa-checkbox[aria-label="Select One"]').click()
  await page.locator('wa-checkbox[aria-label="Select Two"]').click()
  await button(page, 'Make a group of 2').click()
  const form = dialog(page, 'Group 2 blocks')
  await form.getByRole('textbox', { name: 'Name' }).fill('Both')
  await button(form, 'Make the group').click()
  await expect(rows(page)).toHaveText(['Both', 'Three'])
  await choose(page, 'Both', 'Take the group apart')
  await expect(rows(page)).toHaveText(['One', 'Two', 'Three'])
})

test('a reusable block is on the Blocks page, which asks before it goes', async ({ page }) => {
  const id = await persona(page, 'Sharer')
  const name = `Manners of ${id}`
  await tell(page, id, { [name]: 'Be kind.' })
  await page.goto(`/company/personas/${id}`)
  await choose(page, name, 'Make reusable')
  await expect.poll(async () => (await (await page.request.get('/api/blocks')).json()).blocks.find((b: { name: string }) => b.name === name).library).toBe(true)

  await page.goto('/company/blocks')
  await choose(page, name, 'Remove')
  const ask = dialog(page, `Remove ${name}?`)
  await expect(ask).toContainText('It is in Sharer.')
  await button(ask, 'Remove').click()
  await expect(page.getByText(name)).toHaveCount(0)
  expect(await prompt(page, id)).not.toContain('Be kind.')
})

test('a group is made and changed on the Blocks page', async ({ page }) => {
  const mark = Math.random().toString(36).slice(2, 7)
  await page.goto('/company/blocks')
  await button(page, 'New block').click()
  await page.getByRole('menuitem', { name: 'Group', exact: true }).click()
  await dialog(page, 'New group').getByRole('textbox', { name: 'Name' }).fill(`Group ${mark}`)
  await button(dialog(page, 'New group'), 'Make the group').click()

  const group = page.locator('.block').filter({ hasText: `Group ${mark}` })
  await group.locator('.name').first().click()
  for (const name of ['First', 'Second']) {
    await button(page, `Add to Group ${mark}`).click()
    await button(dialog(page, `Add to Group ${mark}`), 'Write instructions').click()
    const form = dialog(page, 'New instructions')
    await form.getByRole('textbox', { name: 'Name' }).fill(`${name} ${mark}`)
    await form.getByRole('textbox', { name: 'What the agent is told' }).fill('Words.')
    await button(form, 'Save').click()
    await expect(group.locator('.kids .name b').filter({ hasText: `${name} ${mark}` })).toBeVisible()
  }
  await choose(page, `Second ${mark}`, 'Move up')
  await expect(group.locator('.kids .name b')).toHaveText([`Second ${mark}`, `First ${mark}`])
  await choose(page, `First ${mark}`, 'Take out of')
  await expect(group.locator('.kids .name b')).toHaveText([`Second ${mark}`])
})

test('a document is written, and one is told who names it before it goes', async ({ page }) => {
  const mark = Math.random().toString(36).slice(2, 7)
  await page.goto('/company/blocks')
  await button(page, 'New block').click()
  await page.getByRole('menuitem', { name: 'Document', exact: true }).click()
  const form = dialog(page, 'Write a document')
  await form.getByRole('textbox', { name: 'Name' }).fill(`rules-${mark}.md`)
  await form.getByRole('textbox', { name: 'Text' }).fill('# Rules\nBe kind.')
  await button(form, 'Save').click()
  await expect(page.locator('.block').filter({ hasText: `rules-${mark}.md` })).toContainText('no one gets it')

  // The engineer works in a project, so it is known what it gets there.
  await tell(page, 'engineer', { Role: `Read @rules-${mark} first.` })
  await page.reload()
  await choose(page, `rules-${mark}.md`, 'Remove')
  const ask = dialog(page, `Remove rules-${mark}.md?`)
  await expect(ask).toContainText('Role names it.')
  await button(ask, 'Cancel').click()
  await expect(page.locator('.block').filter({ hasText: `rules-${mark}.md` })).toBeVisible()
})
