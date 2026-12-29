// The only place the web UI talks HTTP.
import type { AgentText, AgentTool, Approver, Approvers, BlockAgent, BlockChange, Given, Item, ItemDetail, KnowledgeChange, KnowledgeKind, Layout, LiveEvent, LogLine, Look, MCPFound, MCPGiven, MCPRegistry, MCPServer, MCPServerChange, Now, Overview, Persona, PersonaPreview, Placeholder, Plan, PlanCheck, PlanSpec, Project, Registry, Settings, SettingsChange, SignIn, SlackApp, SlackChannel, Source, Thread, ThreadDetail, ThreadEvent, Token, Worker, WorkerSettings } from './types'

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const file = body instanceof Blob
  const res = await fetch(path, {
    method,
    headers: body === undefined ? {} : { 'Content-Type': file ? body.type : 'application/json' },
    body: body === undefined ? undefined : file ? body : JSON.stringify(body),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error ?? res.statusText)
  }
  return res.status === 204 ? (undefined as T) : res.json()
}

export const api = {
  now: () => call<Now>('GET', '/api/overview'),
  threads: (project?: number) => call<Thread[] | null>('GET', `/api/threads${project ? `?project=${project}` : ''}`),
  thread: (id: number) => call<ThreadDetail>('GET', `/api/threads/${id}`),
  threadEvents: (id: number) => call<ThreadEvent[] | null>('GET', `/api/threads/${id}/events`),
  openThread: (project_id: number, text: string, lead = '', flow = '') => call<Thread>('POST', '/api/threads', { project_id, text, lead, flow }),
  post: (id: number, text: string) => call<unknown>('POST', `/api/threads/${id}/messages`, { text }),
  close: (id: number) => call<void>('POST', `/api/threads/${id}/close`, {}),
  answer: (questionID: number, answer: string) => call<void>('POST', `/api/questions/${questionID}/answer`, { answer }),
  logs: (runID: number, after = 0) => call<LogLine[] | null>('GET', `/api/runs/${runID}/logs?after=${after}`),
  attachmentURL: (id: number) => `/api/attachments/${id}`,

  workers: () => call<Worker[] | null>('GET', '/api/workers'),
  approveWorker: (id: string) => call<void>('POST', `/api/workers/${encodeURIComponent(id)}/approve`),
  configureWorker: (id: string, s: WorkerSettings) => call<void>('PUT', `/api/workers/${encodeURIComponent(id)}/settings`, s),
  removeWorker: (id: string) => call<void>('DELETE', `/api/workers/${encodeURIComponent(id)}`),

  tokens: () => call<Token[] | null>('GET', '/api/tokens'),
  setToken: (service: string, env: string, value: string) => call<void>('PUT', '/api/tokens', { service, env, value }),
  removeToken: (service: string, env: string) => call<void>('DELETE', '/api/tokens', { service, env }),
  checkSignIns: (worker: string, env: string) =>
    call<void>('POST', `/api/workers/${encodeURIComponent(worker)}/sign-ins/check`, { env }),
  startSignIn: (worker: string, env: string, agent: string) =>
    call<SignIn>('POST', `/api/workers/${encodeURIComponent(worker)}/sign-ins`, { env, agent }),
  signIn: (id: string) => call<SignIn>('GET', `/api/sign-ins/${id}`),
  typeIntoSignIn: (id: string, text: string) => call<void>('POST', `/api/sign-ins/${id}/input`, { text }),
  stopSignIn: (id: string) => call<void>('POST', `/api/sign-ins/${id}/stop`),

  settings: () => call<Settings>('GET', '/api/settings'),
  saveSettings: (c: SettingsChange) => call<Settings>('PUT', '/api/settings', c),

  projects: () => call<Project[] | null>('GET', '/api/projects'),
  projectOverview: (id: number) => call<Overview>('GET', `/api/projects/${id}/overview`),
  checkFlow: (id: number, source: string) => call<{ flow: unknown; errors: string[] }>('POST', `/api/projects/${id}/flows/check`, { source }),
  flowExample: () => call<{ source: string }>('GET', '/api/flows/example'),
  plans: () => call<Plan[] | null>('GET', '/api/plans'),
  plan: (id: number) => call<{ plan: Plan; check?: PlanCheck }>('GET', `/api/plans/${id}`),
  uniflowState: () => call<PlanSpec>('GET', '/api/state'),
  checkPlan: (spec: unknown) => call<PlanCheck>('POST', '/api/plans/check', spec),
  proposePlan: (spec: unknown) => call<{ plan: Plan; check: PlanCheck }>('POST', '/api/plans', { spec }),
  applyPlan: (id: number) => call<Plan>('POST', `/api/plans/${id}/apply`, {}),
  rejectPlan: (id: number) => call<Plan>('POST', `/api/plans/${id}/reject`, {}),
  saveProject: (p: Project) =>
    p.id ? call<Project>('PUT', `/api/projects/${p.id}`, p) : call<Project>('POST', '/api/projects', p),

  slackApps: () => call<SlackApp[]>('GET', '/api/slack/apps'),
  giveSlackApp: (persona: string) => call<void>('PUT', `/api/slack/apps/${encodeURIComponent(persona)}`),
  takeSlackApp: (persona: string) => call<void>('DELETE', `/api/slack/apps/${encodeURIComponent(persona)}`),
  slackManifest: async () => (await fetch('/api/slack/manifest')).text(),

  personas: () => call<Persona[] | null>('GET', '/api/personas'),
  // What a level gives: a persona in a project gets all a run of it would.
  preview: (project: number, persona: string) =>
    call<PersonaPreview>('GET', `/api/blocks/preview?project=${project || ''}&persona=${encodeURIComponent(persona)}`),
  // What a text may hold, with the values for a persona in a project.
  placeholders: (project: number, persona: string) =>
    call<Placeholder[]>('GET', `/api/blocks/placeholders?project=${project || ''}&persona=${encodeURIComponent(persona)}`),
  blocks: () => call<Layout>('GET', '/api/blocks'),
  changeBlocks: (c: BlockChange) => call<{ made: Record<string, number> }>('POST', '/api/blocks/change', c),
  shareBlock: (id: number) => call<void>('POST', `/api/blocks/${id}/share`),
  agents: () => call<BlockAgent[]>('GET', '/api/blocks/agents'),
  reach: (id: number) => call<{ project_id: number; persona: string }[]>('GET', `/api/blocks/${id}/reach`),
  texts: () => call<{ texts: AgentText[]; tools: AgentTool[] }>('GET', '/api/texts'),
  saveText: (key: string, text: string) => call<void>('PUT', `/api/texts/${key}`, { text }),
  channels: () => call<SlackChannel[]>('GET', '/api/slack/channels'),
  approvers: () => call<Approvers>('GET', '/api/approvers'),
  saveApprovers: (as: Approver[]) => call<void>('PUT', '/api/approvers', as),
  savePersona: (p: Persona) => call<Persona>('PUT', `/api/personas/${encodeURIComponent(p.name)}`, p),
  // The pictures uploaded for personas, the newest last.
  faces: () => call<string[]>('GET', '/api/faces'),
  removeFace: (face: string) => call<void>('DELETE', `/api/faces/${face}`),
  uploadFace: (png: Blob) => call<{ face: string }>('POST', '/api/faces', png),

  knowledge: () => call<Registry>('GET', '/api/knowledge'),
  look: (url: string, ref: string) => call<Look>('POST', '/api/knowledge/look', { url, ref }),
  describeSource: (id: number, name: string, description: string) => call<void>('PUT', `/api/knowledge/sources/${id}`, { name, description }),
  addSource: (s: Pick<Source, 'kind' | 'project_id' | 'url' | 'ref' | 'dir'> & Partial<Pick<Source, 'name' | 'description'>>) => call<Source>('POST', '/api/knowledge/sources', s),
  removeSource: (id: number) => call<void>('DELETE', `/api/knowledge/sources/${id}`),
  checkSource: (id: number) => call<void>('POST', `/api/knowledge/sources/${id}/check`),
  shareSource: (id: number) => call<void>('POST', `/api/knowledge/sources/${id}/share`),
  sourceChanges: (id: number) => call<KnowledgeChange[] | null>('GET', `/api/knowledge/sources/${id}/changes`),
  updateSource: (id: number, commit: string) => call<void>('POST', `/api/knowledge/sources/${id}/update`, { commit }),
  item: (id: number) => call<ItemDetail>('GET', `/api/knowledge/items/${id}`),
  writeItem: (i: { id: number; kind: KnowledgeKind; project_id: number; name: string; text: string }) =>
    i.id ? call<Item>('PUT', `/api/knowledge/items/${i.id}`, i) : call<Item>('POST', '/api/knowledge/items', i),
  removeItem: (id: number) => call<void>('DELETE', `/api/knowledge/items/${id}`),
  shareItem: (id: number) => call<void>('POST', `/api/knowledge/items/${id}/share`),
  given: (run: number) => call<Given[]>('GET', `/api/runs/${run}/knowledge`),

  mcp: () => call<MCPRegistry>('GET', '/api/mcp'),
  searchMCP: (query: string) => call<MCPFound[]>('GET', `/api/mcp/search?q=${encodeURIComponent(query)}`),
  addMCP: (s: MCPServerChange) => call<MCPServer>('POST', '/api/mcp/servers', s),
  changeMCP: (id: number, s: MCPServerChange) => call<void>('PUT', `/api/mcp/servers/${id}`, s),
  removeMCP: (id: number) => call<void>('DELETE', `/api/mcp/servers/${id}`),
  checkMCP: (id: number) => call<void>('POST', `/api/mcp/servers/${id}/check`),
  shareMCP: (id: number) => call<void>('POST', `/api/mcp/servers/${id}/share`),
  // By name, the hash of each tool agents may use.
  allowMCP: (id: number, tools: Record<string, string>) => call<void>('PUT', `/api/mcp/servers/${id}/tools`, tools),
  signInToMCP: (id: number) => call<{ url: string }>('POST', `/api/mcp/servers/${id}/sign-in`),
  givenMCP: (run: number) => call<MCPGiven[]>('GET', `/api/runs/${run}/mcp`),
}

// onEvents calls back with every live event until the returned function is
// called. missed is called when it is connected again: a phone asleep, or
// the server restarted, and what happened since is not told. lost is called
// with when the connection was lost, once that is not for a moment only,
// and with 0 when it is back.
export function onEvents(f: (e: LiveEvent) => void, missed: () => void, lost: (at: number) => void): () => void {
  let src: EventSource
  let before = false
  let hidden = 0
  let down = 0
  let telling = 0
  let trying = 0
  // One in the background is told only once it is looked at.
  function tell() {
    clearTimeout(telling)
    telling = window.setTimeout(() => !document.hidden && lost(down), 3000)
  }
  function connect() {
    clearTimeout(trying)
    src?.close()
    src = new EventSource('/api/events')
    src.onmessage = (m) => f(JSON.parse(m.data))
    src.onopen = () => {
      clearTimeout(telling)
      down = 0
      lost(0)
      if (before) missed()
      before = true
    }
    src.onerror = () => {
      if (!down) {
        down = Date.now()
        tell()
      }
      if (src.readyState === EventSource.CLOSED) trying = window.setTimeout(connect, 5000)
    }
  }
  // The browser connects again on its own, unless it gave up; and one that
  // slept may hold a dead connection for an open one.
  function shown() {
    if (document.hidden) {
      hidden = Date.now()
      return
    }
    if (down) tell()
    if (down || Date.now() - hidden > 30_000) connect()
  }
  connect()
  document.addEventListener('visibilitychange', shown)
  // Another network: the connection over the last one may only look open.
  window.addEventListener('online', connect)
  window.addEventListener('offline', connect)
  return () => {
    document.removeEventListener('visibilitychange', shown)
    window.removeEventListener('online', connect)
    window.removeEventListener('offline', connect)
    clearTimeout(telling)
    clearTimeout(trying)
    src.close()
  }
}
