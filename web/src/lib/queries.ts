// Query keys and query options: the one place that says what is cached
// under which key. Pages prefetch them in load and read them with
// createQuery; live events invalidate them (live.ts).
import { QueryClient, queryOptions } from '@tanstack/svelte-query'
import { api } from './api'

export const queryClient = new QueryClient({
  defaultOptions: { queries: { staleTime: 30_000, refetchOnWindowFocus: false } },
})

export const keys = {
  now: ['now'] as const,
  threads: ['threads'] as const,
  thread: (id: number) => ['threads', id] as const,
  threadEvents: (id: number) => ['threads', id, 'events'] as const,
  logs: (run: number) => ['runs', run, 'logs'] as const,
  workers: ['workers'] as const,
  tokens: ['tokens'] as const,
  projects: ['projects'] as const,
  // A project's own: its threads and its overview, refetched as its threads
  // change.
  projectThreads: (id: number) => ['projects', id, 'threads'] as const,
  projectOverview: (id: number) => ['projects', id, 'overview'] as const,
  personas: ['personas'] as const,
  faces: ['faces'] as const,
  // The blocks, and under them what a level gives and who gets a block.
  blocks: ['blocks'] as const,
  preview: (project: number, persona: string) => ['blocks', 'preview', project, persona] as const,
  agents: ['blocks', 'agents'] as const,
  placeholders: (project: number, persona: string) => ['blocks', 'placeholders', project, persona] as const,
  reach: (id: number) => ['blocks', 'reach', id] as const,
  texts: ['texts'] as const,
  // The registry, and under it an item's files and a source's update.
  knowledge: ['knowledge'] as const,
  item: (id: number) => ['knowledge', 'items', id] as const,
  sourceChanges: (id: number) => ['knowledge', 'sources', id, 'changes'] as const,
  given: (run: number) => ['runs', run, 'knowledge'] as const,
  mcp: ['mcp'] as const,
  mcpFound: (query: string) => ['mcp-registry', query] as const,
  givenMCP: (run: number) => ['runs', run, 'mcp'] as const,
  slackManifest: ['slack-manifest'] as const,
  settings: ['settings'] as const,
  approvers: ['settings', 'approvers'] as const,
  slackApps: ['slack', 'apps'] as const,
  channels: ['slack-channels'] as const,
  plans: ['plans'] as const,
  plan: (id: number) => ['plans', id] as const,
}

export const q = {
  now: () => queryOptions({ queryKey: keys.now, queryFn: () => api.now() }),
  threads: () => queryOptions({ queryKey: keys.threads, queryFn: async () => (await api.threads()) ?? [] }),
  thread: (id: number) => queryOptions({ queryKey: keys.thread(id), queryFn: () => api.thread(id) }),
  threadEvents: (id: number) => queryOptions({ queryKey: keys.threadEvents(id), queryFn: async () => (await api.threadEvents(id)) ?? [] }),
  logs: (run: number) => queryOptions({ queryKey: keys.logs(run), queryFn: async () => (await api.logs(run)) ?? [] }),
  workers: () => queryOptions({ queryKey: keys.workers, queryFn: async () => (await api.workers()) ?? [] }),
  tokens: () => queryOptions({ queryKey: keys.tokens, queryFn: async () => (await api.tokens()) ?? [] }),
  projects: () => queryOptions({ queryKey: keys.projects, queryFn: async () => (await api.projects()) ?? [] }),
  projectThreads: (id: number) => queryOptions({ queryKey: keys.projectThreads(id), queryFn: async () => (await api.threads(id)) ?? [] }),
  projectOverview: (id: number) => queryOptions({ queryKey: keys.projectOverview(id), queryFn: () => api.projectOverview(id) }),
  blocks: () => queryOptions({ queryKey: keys.blocks, queryFn: () => api.blocks() }),
  preview: (project: number, persona: string) => queryOptions({ queryKey: keys.preview(project, persona), queryFn: () => api.preview(project, persona) }),
  placeholders: (project: number, persona: string) => queryOptions({ queryKey: keys.placeholders(project, persona), queryFn: () => api.placeholders(project, persona) }),
  agents: () => queryOptions({ queryKey: keys.agents, queryFn: () => api.agents() }),
  reach: (id: number) => queryOptions({ queryKey: keys.reach(id), queryFn: async () => (await api.reach(id)) ?? [] }),
  faces: () => queryOptions({ queryKey: keys.faces, queryFn: () => api.faces() }),
  personas: () => queryOptions({ queryKey: keys.personas, queryFn: async () => (await api.personas()) ?? [] }),
  texts: () => queryOptions({ queryKey: keys.texts, queryFn: () => api.texts() }),
  knowledge: () => queryOptions({ queryKey: keys.knowledge, queryFn: () => api.knowledge() }),
  item: (id: number) => queryOptions({ queryKey: keys.item(id), queryFn: () => api.item(id) }),
  sourceChanges: (id: number) => queryOptions({ queryKey: keys.sourceChanges(id), queryFn: async () => (await api.sourceChanges(id)) ?? [] }),
  given: (run: number) => queryOptions({ queryKey: keys.given(run), queryFn: () => api.given(run) }),
  mcp: () => queryOptions({ queryKey: keys.mcp, queryFn: () => api.mcp() }),
  mcpFound: (query: string) => queryOptions({ queryKey: keys.mcpFound(query), queryFn: () => api.searchMCP(query) }),
  givenMCP: (run: number) => queryOptions({ queryKey: keys.givenMCP(run), queryFn: () => api.givenMCP(run) }),
  slackManifest: () => queryOptions({ queryKey: keys.slackManifest, queryFn: () => api.slackManifest(), staleTime: Infinity }),
  slackApps: () => queryOptions({ queryKey: keys.slackApps, queryFn: () => api.slackApps() }),
  settings: () => queryOptions({ queryKey: keys.settings, queryFn: () => api.settings() }),
  channels: () => queryOptions({ queryKey: keys.channels, queryFn: () => api.channels(), staleTime: 60_000, retry: false }),
  approvers: () => queryOptions({ queryKey: keys.approvers, queryFn: () => api.approvers() }),
  plans: () => queryOptions({ queryKey: keys.plans, queryFn: async () => (await api.plans()) ?? [] }),
  plan: (id: number) => queryOptions({ queryKey: keys.plan(id), queryFn: () => api.plan(id) }),
}
