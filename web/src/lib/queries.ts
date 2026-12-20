// Query keys and query options: the one place that says what is cached
// under which key. Pages prefetch them in load and read them with
// createQuery; live events invalidate them (live.ts).
import { QueryClient, queryOptions } from '@tanstack/svelte-query'
import { api } from './api'

export const queryClient = new QueryClient({
  defaultOptions: { queries: { staleTime: 30_000, refetchOnWindowFocus: false } },
})

export const keys = {
  tasks: ['tasks'] as const,
  task: (id: number) => ['tasks', id] as const,
  taskEvents: (id: number) => ['tasks', id, 'events'] as const,
  logs: (run: number) => ['runs', run, 'logs'] as const,
  workers: ['workers'] as const,
  tokens: ['tokens'] as const,
  projects: ['projects'] as const,
  // A project's own: its tasks and its overview, refetched as its tasks
  // change.
  projectTasks: (id: number) => ['projects', id, 'tasks'] as const,
  projectOverview: (id: number) => ['projects', id, 'overview'] as const,
  personas: ['personas'] as const,
  slackManifest: ['slack-manifest'] as const,
  settings: ['settings'] as const,
  plans: ['plans'] as const,
  plan: (id: number) => ['plans', id] as const,
}

export const q = {
  tasks: () => queryOptions({ queryKey: keys.tasks, queryFn: async () => (await api.tasks()) ?? [] }),
  task: (id: number) => queryOptions({ queryKey: keys.task(id), queryFn: () => api.task(id) }),
  taskEvents: (id: number) => queryOptions({ queryKey: keys.taskEvents(id), queryFn: async () => (await api.taskEvents(id)) ?? [] }),
  logs: (run: number) => queryOptions({ queryKey: keys.logs(run), queryFn: async () => (await api.logs(run)) ?? [] }),
  workers: () => queryOptions({ queryKey: keys.workers, queryFn: async () => (await api.workers()) ?? [] }),
  tokens: () => queryOptions({ queryKey: keys.tokens, queryFn: async () => (await api.tokens()) ?? [] }),
  projects: () => queryOptions({ queryKey: keys.projects, queryFn: async () => (await api.projects()) ?? [] }),
  projectTasks: (id: number) => queryOptions({ queryKey: keys.projectTasks(id), queryFn: async () => (await api.tasks(id)) ?? [] }),
  projectOverview: (id: number) => queryOptions({ queryKey: keys.projectOverview(id), queryFn: () => api.projectOverview(id) }),
  personas: () => queryOptions({ queryKey: keys.personas, queryFn: async () => (await api.personas()) ?? [] }),
  slackManifest: () => queryOptions({ queryKey: keys.slackManifest, queryFn: () => api.slackManifest(), staleTime: Infinity }),
  settings: () => queryOptions({ queryKey: keys.settings, queryFn: () => api.settings() }),
  plans: () => queryOptions({ queryKey: keys.plans, queryFn: async () => (await api.plans()) ?? [] }),
  plan: (id: number) => queryOptions({ queryKey: keys.plan(id), queryFn: () => api.plan(id) }),
}
