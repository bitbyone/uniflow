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
