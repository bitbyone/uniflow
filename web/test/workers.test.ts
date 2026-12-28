import { expect, test } from '@playwright/test'
import { button, dialog } from './helpers.ts'

test('a sign-in has its place before the agent says a word', async ({ page }) => {
  const worker = {
    id: 'mac', hostname: 'mac', approved: true, registered_at: '2026-01-01T00:00:00Z',
    settings: { runner: 'unibox', slots: 1, mcp_listen: '', mcp_public_url: '', heartbeat_seconds: 10, demo_step_millis: 0 },
    status: {
      online: true, version: '1', running: [], last_seen: new Date().toISOString(), metrics: {},
      machine: { unibox: '1', problems: [], tokens: {}, envs: [{ name: 'dev', kit: 'k', agents: ['agy'], sandbox: 'dev', running: true, secrets: [], sign_ins: [{ agent: 'agy', state: 'signed_out' }] }] },
    },
    gaps: [{ kind: 'sign_in', env: 'dev', subject: 'agy', text: 'agy is not signed in' }],
  }
  const signIn = { id: 's1', worker_id: 'mac', env: 'dev', agent: 'agy', output: '', done: false, signed_in: false, error: '' }
  await page.route('**/api/workers', (r) => r.fulfill({ json: [worker] }))
  await page.route('**/api/workers/mac/sign-ins', (r) => r.fulfill({ json: signIn }))
  await page.route('**/api/sign-ins/s1', (r) => r.fulfill({ json: signIn }))
  await page.goto('/workers')
  await button(page, 'Sign in').click()

  const form = dialog(page, 'Sign agy in on mac')
  const log = form.locator('pre')
  await expect(log).toContainText('Starting agy in the sandbox')
  await expect(form.getByRole('textbox')).toBeDisabled()
  await page.waitForTimeout(500) // the dialog has opened
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}-${test.info().project.name}-wait.png` })
  const before = await log.boundingBox()

  signIn.output = '\nOpen https://accounts.example.com/auth\nand paste the code:'
  await expect(button(form, 'Open accounts.example.com').or(form.getByRole('link', { name: 'Open accounts.example.com' })).first()).toBeVisible()
  await expect(form.getByRole('textbox')).toBeEnabled()
  // Nothing has jumped.
  expect(await log.boundingBox()).toEqual(before)

  Object.assign(signIn, { done: true, signed_in: true })
  await expect(form).toContainText('agy is signed in.')
  if (process.env.SHOT) await page.screenshot({ path: `${process.env.SHOT}-${test.info().project.name}-done.png` })
})
