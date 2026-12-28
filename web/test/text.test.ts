import { expect, test, type Page } from '@playwright/test'
import { button, dialog, persona, prompt, rows, tell, toggle } from './helpers.ts'

const text = (page: Page) => page.getByRole('textbox', { name: 'What the agent is told' })
const badges = (page: Page) => page.locator('.uf-placeholder')
// A row of what may be put in, beside the text.
const value = (page: Page, name: string) => page.locator('.values .rows button').filter({ has: page.locator('b').getByText(name, { exact: true }) })

// A phone gives writing the whole screen until it is done.
async function done(page: Page) {
  if (test.info().project.name === 'phone') await button(page, 'Done').click()
}

async function edit(page: Page, name: string, said: string): Promise<string> {
  const id = await persona(page, name)
  await tell(page, id, { Role: said })
  await page.goto(`/company/personas/${id}`)
  await rows(page).filter({ hasText: 'Role' }).click()
  await expect(text(page)).toBeVisible()
  return id
}

test('a placeholder is put in by a click, and filled in for the agent', async ({ page }) => {
  const id = await edit(page, 'Writer', 'You are ')
  await text(page).click()
  await page.keyboard.press('End')
  await done(page)
  await value(page, 'The agent itself').click()
  await value(page, 'Name').click()
  await page.keyboard.type(', and Chief is ')
  await button(page, 'Back').click()
  await value(page, 'Rooms').click()
  await value(page, 'all-hands').click()
  await value(page, 'Lead').click()
  await expect(badges(page)).toHaveText(['me.name', 'rooms.all-hands.lead'])
  await button(dialog(page, 'Role'), 'Save').click()
  await expect(dialog(page, 'Role')).toBeHidden()
  expect(await prompt(page, id)).toContain('You are Writer, and Chief is Chief')
})

test('a placeholder is offered after two braces, and goes whole', async ({ page }) => {
  await edit(page, 'Typist', 'Ask ')
  await text(page).click()
  await page.keyboard.press('End')
  await page.keyboard.type('{{chiefna')
  await page.getByRole('option', { name: 'personas.chief.name' }).click()
  await expect(badges(page)).toHaveText(['personas.chief.name'])
  await page.keyboard.press('Backspace')
  await expect(badges(page)).toHaveCount(0)
  await expect(text(page)).toHaveText('Ask')
})

test('badges show their values, all or one', async ({ page }) => {
  await edit(page, 'Shower', 'You are {{me.name}} of {{project.name}}, led by {{personas.chief.name}}.')
  await expect(badges(page)).toHaveText(['me.name', 'project.name', 'personas.chief.name'])
  // Off, its knob is there too.
  const knob = await toggle(page, 'Show values').evaluate((el) => getComputedStyle(el.shadowRoot!.querySelector('[part~=thumb]')!).backgroundColor)
  expect(knob).not.toMatch(/, 0\)$|\/ 0\)$/)
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}5.png` })
  await toggle(page, 'Show values').click()
  // Its project is not one here.
  await expect(badges(page)).toHaveText(['Shower', 'project.name', 'Chief'])
  await badges(page).first().dblclick()
  await expect(badges(page)).toHaveText(['me.name', 'project.name', 'Chief'])
  await toggle(page, 'Show values').click()
  await expect(badges(page)).toHaveText(['me.name', 'project.name', 'personas.chief.name'])
})

test('one that stands for nothing is not saved', async ({ page }) => {
  await edit(page, 'Misspeller', 'You are ')
  await text(page).click()
  await page.keyboard.press('End')
  await page.keyboard.insertText('{{me.nmae}}')
  await expect(badges(page)).toHaveClass(/bad/)
  await done(page)
  await button(dialog(page, 'Role'), 'Save').click()
  await expect(dialog(page, 'Role')).toContainText('{{me.nmae}} stands for nothing there is')
})

test('a thing is dragged in, and writing goes on after it', async ({ page, isMobile }) => {
  test.skip(isMobile, 'a finger taps')
  await edit(page, 'Puller', 'Ask')
  await text(page).click()
  await page.keyboard.press('End')
  await page.keyboard.type(' ')
  await value(page, 'Personas').click()
  await value(page, 'Chief').dragTo(text(page), { targetPosition: { x: 60, y: 18 } })
  await expect(badges(page)).toHaveText(['personas.chief.name'])
  await page.keyboard.type(' first')
  await expect(text(page)).toHaveText('Ask personas.chief.name first')
  // And moved within the text.
  await badges(page).first().dragTo(text(page), { targetPosition: { x: 11, y: 18 } })
  await expect(text(page)).toHaveText(/^personas\.chief\.name\s*Ask\s+first$/)
})

test('what is offered stays within the editor', async ({ page }) => {
  const id = await persona(page, 'Offered')
  await tell(page, id, { Role: 'You are one of the people who look after the company' })
  await page.goto(`/company/personas/${id}`)
  await rows(page).filter({ hasText: 'Role' }).click()
  await text(page).click()
  await page.keyboard.press('ControlOrMeta+End')
  await page.keyboard.type(' {{')
  const offers = page.locator('.cm-tooltip-autocomplete')
  await expect(offers).toBeVisible()
  await expect(async () => {
    const [o, e] = [(await offers.boundingBox())!, (await page.locator('.editor').boundingBox())!]
    expect(o.x).toBeGreaterThanOrEqual(e.x)
    expect(o.x + o.width).toBeLessThanOrEqual(e.x + e.width)
  }).toPass()
})
