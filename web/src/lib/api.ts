// The only place the web UI talks HTTP.
import type { Env, EnvFile, LiveEvent, LogLine, Persona, Project, Settings, SettingsChange, Task, TaskDetail, Worker, WorkerSettings } from './types'

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error ?? res.statusText)
  }
  return res.status === 204 ? (undefined as T) : res.json()
}

export const api = {
  tasks: (project?: number) => call<Task[] | null>('GET', `/api/tasks${project ? `?project=${project}` : ''}`),
  task: (id: number) => call<TaskDetail>('GET', `/api/tasks/${id}`),
  openTask: (project_id: number, text: string) => call<Task>('POST', '/api/tasks', { project_id, text }),
  post: (id: number, text: string) => call<unknown>('POST', `/api/tasks/${id}/messages`, { text }),
  close: (id: number) => call<void>('POST', `/api/tasks/${id}/close`, {}),
  answer: (questionID: number, answer: string) => call<void>('POST', `/api/questions/${questionID}/answer`, { answer }),
  logs: (runID: number, after = 0) => call<LogLine[] | null>('GET', `/api/runs/${runID}/logs?after=${after}`),
  attachmentURL: (id: number) => `/api/attachments/${id}`,

  workers: () => call<Worker[] | null>('GET', '/api/workers'),
  approveWorker: (id: string) => call<void>('POST', `/api/workers/${encodeURIComponent(id)}/approve`),
  configureWorker: (id: string, s: WorkerSettings) => call<void>('PUT', `/api/workers/${encodeURIComponent(id)}/settings`, s),
  removeWorker: (id: string) => call<void>('DELETE', `/api/workers/${encodeURIComponent(id)}`),

  settings: () => call<Settings>('GET', '/api/settings'),
  saveSettings: (c: SettingsChange) => call<Settings>('PUT', '/api/settings', c),

  projects: () => call<Project[] | null>('GET', '/api/projects'),
  saveProject: (p: Project) =>
    p.id ? call<Project>('PUT', `/api/projects/${p.id}`, p) : call<Project>('POST', '/api/projects', p),

  envs: () => call<Env[] | null>('GET', '/api/envs'),
  saveEnv: (e: Env) => call<Env>('PUT', `/api/envs/${encodeURIComponent(e.name)}`, e),
  removeEnv: (name: string) => call<void>('DELETE', `/api/envs/${encodeURIComponent(name)}`),
  envFiles: (repo: string) => call<EnvFile[] | null>('GET', `/api/env-files?repo=${encodeURIComponent(repo)}`),
  slackManifest: async () => (await fetch('/api/slack/manifest')).text(),

  personas: () => call<Persona[] | null>('GET', '/api/personas'),
  savePersona: (p: Persona) => call<Persona>('PUT', `/api/personas/${encodeURIComponent(p.name)}`, p),
}

// onEvents calls back with every live event until the returned function is
// called; the browser reconnects on its own.
export function onEvents(f: (e: LiveEvent) => void): () => void {
  const src = new EventSource('/api/events')
  src.onmessage = (m) => f(JSON.parse(m.data))
  return () => src.close()
}
