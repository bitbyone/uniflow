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
  logs: (run: number) => ['runs', run, 'logs'] as const,
  workers: ['workers'] as const,
  projects: ['projects'] as const,
  personas: ['personas'] as const,
  envs: ['envs'] as const,
  envFiles: (repo: string) => ['env-files', repo] as const,
  slackManifest: ['slack-manifest'] as const,
  settings: ['settings'] as const,
}

export const q = {
  tasks: () => queryOptions({ queryKey: keys.tasks, queryFn: async () => (await api.tasks()) ?? [] }),
  task: (id: number) => queryOptions({ queryKey: keys.task(id), queryFn: () => api.task(id) }),
  logs: (run: number) => queryOptions({ queryKey: keys.logs(run), queryFn: async () => (await api.logs(run)) ?? [] }),
  workers: () => queryOptions({ queryKey: keys.workers, queryFn: async () => (await api.workers()) ?? [] }),
  projects: () => queryOptions({ queryKey: keys.projects, queryFn: async () => (await api.projects()) ?? [] }),
  personas: () => queryOptions({ queryKey: keys.personas, queryFn: async () => (await api.personas()) ?? [] }),
  envs: () => queryOptions({ queryKey: keys.envs, queryFn: async () => (await api.envs()) ?? [] }),
  envFiles: (repo: string) =>
    queryOptions({ queryKey: keys.envFiles(repo), queryFn: async () => (await api.envFiles(repo)) ?? [], staleTime: 0, retry: false }),
  slackManifest: () => queryOptions({ queryKey: keys.slackManifest, queryFn: () => api.slackManifest(), staleTime: Infinity }),
  settings: () => queryOptions({ queryKey: keys.settings, queryFn: () => api.settings() }),
}
