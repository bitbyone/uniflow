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

test.describe('on Android', () => {
  test.use({ userAgent: 'Mozilla/5.0 (Linux; Android 16; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Mobile Safari/537.36' })

  test("a project's channel is opened in Slack's app, by a tap on the link itself", async ({ page }) => {
    const projects = await (await page.request.get('/api/projects')).json()
    projects[0].slack_channel = 'C0ABCDEF1'
    await page.route('**/api/projects', (r) => r.fulfill({ json: projects }))
    await page.route('**/api/slack/channels', (r) => r.fulfill({ json: [{ id: 'C0ABCDEF1', name: 'shop', about: '', private: false, people: 2, member: true, team: 'T1', url: 'https://x.slack.com/archives/C0ABCDEF1' }] }))
    await page.goto(`/projects/${projects[0].id}`)
    await page.evaluate(() => {
      const w = window as unknown as { taps: string[] }
      w.taps = []
      addEventListener('click', (e) => {
        const a = e.composedPath().find((x) => x instanceof HTMLAnchorElement)
        if (!a?.href.startsWith('intent:')) return
        e.preventDefault()
        w.taps.push(`${e.isTrusted} ${a.target} ${a.href}`)
      }, true)
    })
    const taps = () => page.evaluate(() => (window as unknown as { taps: string[] }).taps)
    const to = 'intent://channel?team=T1&id=C0ABCDEF1#Intent;scheme=slack;package=com.Slack;S.browser_fallback_url=https%3A%2F%2Fx.slack.com%2Farchives%2FC0ABCDEF1;end'
    await button(page, 'More actions').click()
    // Beside its words, too.
    const item = page.getByRole('menuitem', { name: 'Open in Slack' })
    await item.click({ position: { x: 6, y: 6 } })
    await expect(item).toBeHidden()
    expect(await taps()).toEqual([`true  ${to}`])
    // And by the keyboard.
    await button(page, 'More actions').click()
    await expect(item).toBeVisible()
    await page.keyboard.press('ArrowDown')
    await page.keyboard.press('Enter')
    await expect.poll(taps).toHaveLength(2)
  })
  test('a thread is opened in it by the address of its page', async ({ page }) => {
    const [project] = await (await page.request.get('/api/projects')).json()
    const at = new Date().toISOString()
    await page.route('**/api/threads/28', (r) => r.fulfill({ json: {
      thread: { id: 28, project_id: project.id, title: 'A chart of the week', state: 'RUNNING', status_text: '', lead: 'engineer', flow: 'free', created_by: 'Jan', from_thread: 0,
        slack_channel: 'C0ABCDEF1', slack_thread_ts: '1700000000.000100', slack_status_ts: '', created_at: at, updated_at: at },
      project, messages: [], questions: [], flow: null, runs: [],
    } }))
    await page.route('**/api/slack/channels', (r) => r.fulfill({ json: [{ id: 'C0ABCDEF1', name: 'shop', about: '', private: false, people: 2, member: true, team: 'T1', url: 'https://x.slack.com/archives/C0ABCDEF1' }] }))
    await page.goto('/threads/28')
    const link = page.locator('a[href*="slack.com"]').first()
    await expect(link).toHaveAttribute('href', 'https://x.slack.com/archives/C0ABCDEF1/p1700000000000100?thread_ts=1700000000.000100&cid=C0ABCDEF1')
    await expect(link).not.toHaveAttribute('target', '_blank')
  })
})
