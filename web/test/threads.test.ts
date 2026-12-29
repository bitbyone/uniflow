import { expect, test } from '@playwright/test'

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString()

test('an agent is there once, however often it started', async ({ page }) => {
  const run = (id: number, persona: string, state: string, minutes: number, more = {}) => ({
    id, thread_id: 28, persona, state, worker_id: 'mac', agent: 'claude', model: 'opus', env: 'dev', summary: '', error: '', attach_command: `unibox resume uf-28-${id}`,
    usage: { turns: 1, cost: 0.25, currency: 'USD', context_used: 40_000, context_size: 1_000_000 }, created_at: ago(minutes), started_at: ago(minutes), finished_at: null, ...more,
  })
  const [project] = await (await page.request.get('/api/projects')).json()
  await page.route('**/api/threads/28', (r) => r.fulfill({ json: {
    thread: { id: 28, project_id: project.id, title: 'A chart of the week', state: 'RUNNING', status_text: 'Drawing', lead: 'engineer', flow: 'free', created_by: 'Jan', from_thread: 0,
      slack_channel: '', slack_thread_ts: '', slack_status_ts: '', created_at: ago(90), updated_at: ago(1) },
    project, messages: [], questions: [], flow: null,
    runs: [run(41, 'engineer', 'finished', 80, { summary: 'Drew the chart.' }), run(42, 'engineer', 'finished', 60, { summary: 'Drew it anew.' }),
      run(43, 'reviewer', 'finished', 30, { summary: 'It is right.' }), run(44, 'engineer', 'running', 2)],
  } }))
  await page.route('**/api/runs/*/*', (r) => r.fulfill({ json: [] }))
  // Links from when they were called tasks lead there.
  await page.goto('/tasks/28')
  await expect(page).toHaveURL(/\/threads\/28$/)

  const agents = page.locator('.agent')
  await expect(agents).toHaveCount(2)
  const engineer = agents.filter({ hasText: 'Engineer' })
  await expect(engineer).toContainText('lead')
  await expect(engineer).toContainText('$0.75')
  await expect(engineer).toContainText('Working')
  await expect(page.getByText('unibox resume')).toHaveCount(0)
  await engineer.getByRole('button', { name: /Engineer/ }).click()
  await expect(engineer).toContainText('Started 3 times')
  await expect(engineer).toContainText('Drew it anew.')
  // The way in, only to the sandbox there is.
  await expect(engineer.getByText('unibox resume')).toHaveText('unibox resume uf-28-44')
  if (process.env.SHOT) {
    await engineer.scrollIntoViewIfNeeded()
    await page.screenshot({ path: `${process.env.SHOT}-${test.info().project.name}-agents.png`, fullPage: true })
  }
  await engineer.locator('li').filter({ hasText: 'Drew it anew.' }).getByRole('button').click()
  await expect(page.getByRole('heading', { name: 'Log' })).toBeVisible()
})

test('an agent that starts says how far it is, not that it works', async ({ page }) => {
  const [project] = await (await page.request.get('/api/projects')).json()
  await page.route('**/api/overview', (r) => r.fulfill({ json: { asks: [], ended: [], slots: { mac: 1 }, agents: [{ thread_id: 28, title: 'A chart', project_id: project.id, run_id: 41, persona: 'engineer',
    state: 'running', agent: 'claude', env: 'dev', worker_id: 'mac', step: 'agent', text: '', since: ago(0.1), usually: null, lost: false, waits: null }] } }))
  await page.route('**/api/threads/28', (r) => r.fulfill({ json: {
    thread: { id: 28, project_id: project.id, title: 'A chart', state: 'RUNNING', status_text: '', lead: 'engineer', flow: 'free', created_by: 'Jan', from_thread: 0,
      slack_channel: '', slack_thread_ts: '', slack_status_ts: '', created_at: ago(1), updated_at: ago(1) },
    project, messages: [], questions: [], flow: null,
    runs: [{ id: 41, thread_id: 28, persona: 'engineer', state: 'running', worker_id: 'mac', agent: 'claude', model: 'opus', env: 'dev', summary: '', error: '', attach_command: '', usage: {}, created_at: ago(1), started_at: ago(1), finished_at: null }],
  } }))
  await page.route('**/api/runs/*/*', (r) => r.fulfill({ json: [] }))
  await page.goto('/threads/28')
  const agent = page.locator('.agent')
  await expect(agent).toContainText('Starting claude')
  await expect(agent.locator('[aria-current=step]')).toHaveText('Agent')
  await expect(agent.getByText('Working')).toHaveCount(0)
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}-${test.info().project.name}-starting.png`, fullPage: true })
})
