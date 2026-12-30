import { expect, test, type Page } from '@playwright/test'
import { button, composer, dialog, field, persona, rows, tell, written } from './helpers.ts'

test.use({ viewport: { width: 1180, height: 820 }, hasTouch: true, isMobile: true })

const shot = async (page: Page, name: string) => {
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}-${test.info().project.name}-${name}.png` })
}
const menu = (page: Page) => page.locator('[data-menu]')
const main = async (page: Page) => (await page.locator('main').boundingBox())!.x

// Not every browser of a test makes touches of its own.
const swipe = (page: Page, from: number, to: number) => page.evaluate(([a, b]) => {
  const at = document.elementFromPoint(a, 400)!
  for (const [type, x] of [['touchstart', a], ['touchend', b]] as const) {
    const touches = [{ clientX: x, clientY: 400 }]
    at.dispatchEvent(Object.assign(new Event(type, { bubbles: true }), { changedTouches: touches }, type === 'touchstart' ? { touches } : {}))
  }
}, [from, to])

test('the menu is kept whole, as icons or hidden', async ({ page }) => {
  await page.goto('/company/personas')
  await expect.poll(() => main(page)).toBe(236)
  await shot(page, 'full')
  await button(page, "Only the menu's icons").click()
  await expect.poll(() => main(page)).toBe(56)
  await shot(page, 'icons')
  // The icons have their names, and lead where they did.
  await menu(page).getByRole('link', { name: 'Workers' }).click()
  await expect(page).toHaveURL(/\/workers$/)
  await button(page, 'Hide the menu').click()
  await expect.poll(() => main(page)).toBe(10)
  await expect(menu(page)).toBeHidden()
  await page.reload()
  await expect(menu(page)).toBeHidden()

  // Over the page it moves nothing, and goes once one has picked.
  await button(page, 'Open the menu').click()
  await expect(menu(page)).toBeInViewport({ ratio: 1 })
  expect(await main(page)).toBe(10)
  await shot(page, 'over')
  await menu(page).getByRole('link', { name: 'Settings' }).click()
  await expect(page).toHaveURL(/\/settings$/)
  await expect(menu(page)).toBeHidden()

  await button(page, 'Open the menu').click()
  await button(page, 'Keep the menu open').click()
  await expect.poll(() => main(page)).toBe(236)
})

test('the menu comes and goes by a swipe', async ({ page }) => {
  await page.goto('/company/personas')
  await expect(menu(page)).toBeVisible()
  await swipe(page, 200, 60)
  await expect.poll(() => main(page)).toBe(56)
  await swipe(page, 50, 200)
  await expect(button(page, 'Keep the menu open')).toBeVisible()
  await swipe(page, 600, 400)
  await expect(button(page, 'Keep the menu open')).toHaveCount(0)
  expect(await main(page)).toBe(56)
  await swipe(page, 52, 0)
  await expect(menu(page)).toBeHidden()
  await swipe(page, 60, 220)
  await expect(menu(page)).toBeInViewport({ ratio: 1 })
  await page.mouse.click(900, 400)
  await expect(menu(page)).toBeHidden()
})

test('a text and a field are written large on a tablet, in the middle', async ({ page }) => {
  const id = await persona(page, 'Tablet')
  await tell(page, id, { Role: 'You write at length.\n'.repeat(12) })
  await page.goto(`/company/personas/${id}`)
  const middle = async (what: ReturnType<Page['locator']>) => {
    await expect(async () => {
      const b = (await what.boundingBox())!
      expect(b.width).toBeGreaterThan(800)
      expect(b.width).toBeLessThan(900)
      expect(Math.abs(b.x + b.width / 2 - 590)).toBeLessThanOrEqual(1)
    }).toPass({ timeout: 5000 })
  }
  await rows(page).filter({ hasText: 'Role' }).click()
  const role = dialog(page, 'Role')
  await role.getByRole('textbox', { name: 'What the agent is told' }).click()
  await middle(role.locator('[data-full] .frame'))
  await shot(page, 'text')
  await button(role, 'Done').click()
  await expect(role.locator('[data-full]')).toHaveCount(0)
  await button(role, 'Cancel').click()
  await expect(role).toHaveCount(0)

  await button(page, 'Edit persona').click()
  const form = dialog(page, 'Persona Tablet')
  await field(form, 'Description').click()
  await middle(composer(page).locator('.frame'))
  await shot(page, 'long')
  await written(page)
  await field(form, 'Name').click()
  await middle(composer(page).locator('.frame'))
  await shot(page, 'line')
  await written(page)
})
