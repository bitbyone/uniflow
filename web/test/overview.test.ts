import { expect, test, type Page } from '@playwright/test'
import { button } from './helpers.ts'

const ago = (seconds: number) => new Date(Date.now() - seconds * 1000).toISOString()

// What goes on, as the server would say it.
async function goingOn(page: Page, now: Record<string, unknown>) {
  const [project] = await (await page.request.get('/api/projects')).json()
  const inThread = (id: number, title: string) => ({ thread_id: id, title, project_id: project.id })
  const work = (id: number, title: string, more = {}) => ({
    ...inThread(id, title), run_id: id + 100, persona: 'engineer', state: 'running', agent: 'claude', env: 'dev', worker_id: 'mac', step: 'work', text: '', since: ago(5), usually: null, lost: false, waits: null, ...more,
  })
  const state = { asks: [], agents: [], ended: [], slots: { mac: 2 }, ...now }
  await page.route('**/api/overview', (r) => r.fulfill({ json: state }))
  return { state, inThread, work }
}
const shot = async (page: Page, name: string) => {
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}-${test.info().project.name}-${name}.png`, fullPage: true })
}
const row = (page: Page, text: string) => page.locator('main li').filter({ has: page.locator('.title') }).filter({ hasText: text })

test('it opens with what goes on: who starts, how far, and who waits for what', async ({ page }) => {
  const { state, work } = await goingOn(page, {})
  Object.assign(state, { agents: [
    work(32, 'Add a search field', { step: 'code' }),
    work(33, 'Notes on pricing', { state: 'queued', step: '', since: ago(48), waits: { for: 'slot', workers: ['mac'], askers: ['engineer'] } }),
    work(34, 'Fix the build', { step: 'sandbox', since: ago(64), usually: ago(30) }),
    work(35, 'Write the docs', { lost: true, since: ago(40) }),
    work(36, 'Read the logs', { text: 'Reading the logs of last night' }),
  ] })
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Overview' })).toBeVisible()
  await expect(page.getByText('Live', { exact: true })).toBeVisible()

  const starts = row(page, 'Add a search field')
  await expect(starts).toContainText('Cloning shop')
  await expect(starts.locator('[aria-current=step]')).toHaveText('Code')
  await expect(starts).toContainText(/0:0\d/)
  await expect(row(page, 'Notes on pricing')).toContainText('Waits for a free slot on mac. Engineer holds one until you answer.')
  await expect(row(page, 'Fix the build')).toContainText('longer than usual')
  await expect(row(page, 'Write the docs')).toContainText('mac is out of reach')
  await expect(row(page, 'Read the logs')).toContainText('Reading the logs of last night')
  await expect(row(page, 'Read the logs').locator('ol')).toHaveCount(0)
  await shot(page, 'going')
})

test('an agent is answered right there', async ({ page }) => {
  const { state, inThread } = await goingOn(page, {})
  Object.assign(state, {
    asks: [{ ...inThread(31, 'Export of orders'), persona: 'engineer', question: { id: 7, run_id: 131, text: 'Should the export keep the old column names?', options: [{ label: 'Keep them' }, { label: 'Rename them' }], answer: '', answered_by: '', answered_at: null, created_at: ago(250) } }],
    ended: [{ ...inThread(30, 'Fix the date format'), run_id: 130, persona: 'engineer', state: 'finished', text: 'All tests pass.', at: ago(400) },
      { ...inThread(29, 'Upgrade the server'), run_id: 129, persona: 'engineer', state: 'failed', text: 'The agent\'s session ended before it finished', at: ago(900) }],
  })
  const answered = page.waitForRequest('**/api/questions/7/answer')
  await page.route('**/api/questions/7/answer', (r) => r.fulfill({ status: 204 }))
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Waits for you' })).toBeVisible()
  await expect(row(page, 'Fix the date format')).toContainText('All tests pass.')
  await shot(page, 'asks')
  await button(page, 'Rename them').click()
  expect((await answered).postDataJSON()).toEqual({ answer: 'Rename them' })
})

test('with nothing going on it says so', async ({ page }) => {
  await goingOn(page, {})
  await page.goto('/')
  await expect(page.getByText('Nothing is going on and nothing waits for you.')).toBeVisible()
  await shot(page, 'quiet')
})

test('a lost connection is told, and that it is back', async ({ page }) => {
  await goingOn(page, {})
  let up = false
  await page.route('**/api/events', (r) => (up ? r.continue() : r.abort()))
  await page.goto('/')
  await expect(page.getByText('Lost the connection to uniflow')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByText('Reconnecting')).toBeVisible()
  await shot(page, 'lost')
  up = true
  await expect(page.getByText('Lost the connection to uniflow')).toBeHidden({ timeout: 15_000 })
  await expect(page.getByText('Live', { exact: true })).toBeVisible()
})
