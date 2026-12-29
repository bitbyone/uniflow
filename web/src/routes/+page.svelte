<script lang="ts">
  // What goes on in all of uniflow: what waits for the person, who is at
  // work, and what ended last.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { connection } from '#lib/connection.svelte.ts'
  import { q } from '#lib/queries.ts'
  import type { Question } from '#lib/types.ts'
  import Answers from '#lib/ui/Answers.svelte'
  import AtWork from '#lib/ui/AtWork.svelte'
  import Card from '#lib/ui/Card.svelte'
  import Doing from '#lib/ui/Doing.svelte'
  import Empty from '#lib/ui/Empty.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import NewThread from '#lib/ui/NewThread.svelte'
  import Page from '#lib/ui/Page.svelte'
  import State from '#lib/ui/State.svelte'
  import { waiting } from '#lib/waiting.ts'
  import OverviewRow from './OverviewRow.svelte'

  const now = createQuery(() => q.now())
  const plans = createQuery(() => q.plans())
  const workers = createQuery(() => q.workers())
  const personas = createQuery(() => q.personas())
  const projects = createQuery(() => q.projects())

  const yours = $derived(waiting(now.data, plans.data, workers.data, personas.data, projects.data))
  const agents = $derived(now.data?.agents ?? [])
  const ended = $derived(now.data?.ended ?? [])
  const machines = $derived((workers.data ?? []).filter((w) => w.approved))

  const answer = createMutation(() => ({
    mutationFn: ({ question, option }: { question: Question; option: string }) => api.answer(question.id, option),
  }))
  const lacking: Record<string, string> = { sign_in: 'Sign in', token: 'Add the token', token_failed: 'Look at it' }
</script>

<Page title="Overview">
  {#snippet subtitle()}
    {#if connection.lost}<State tone="failed" label="Reconnecting" />{:else}<State tone="done" label="Live" />{/if}
    {#each machines as w (w.id)}
      <a class="machine small" href="/workers"><span class={['dot', { online: w.status.online }]}></span>{w.id}
        <span class="quiet">{w.status.online ? `${now.data?.slots[w.id] ?? 0} of ${w.settings.slots} slots` : 'offline'}</span></a>
    {:else}
      <a class="machine small" href="/workers"><span class="dot"></span>No worker yet</a>
    {/each}
  {/snippet}
  {#snippet actions()}<NewThread />{/snippet}

  <ErrorNote error={answer.error ?? now.error} />

  <div class="two">
    <div class="stack">
      {#if yours.count}
        <Card title="Waits for you" flush>
          {#snippet actions()}<State tone="waiting" label={String(yours.count)} />{/snippet}
          <ul class="plain">
            {#each yours.asks as a (a.question.id)}
              <OverviewRow persona={a.persona} where="#{a.thread_id} {a.title}" href="/threads/{a.thread_id}" at={a.question.created_at}>
                <div class="asked">{a.question.text}</div>
                <Answers question={a.question} busy={answer.isPending} onanswer={(question, option) => answer.mutate({ question, option })}>
                  <wa-button size="s" appearance="plain" href="/threads/{a.thread_id}">Open thread</wa-button>
                </Answers>
              </OverviewRow>
            {/each}
            {#each yours.plans as p (p.id)}
              <OverviewRow persona={p.by} where="plan #{p.id}" href="/plans/{p.id}" at={p.created_at}>
                <div class="asked">{p.summary}</div>
                <div class="row tight"><wa-button size="s" href="/plans/{p.id}">Look at it</wa-button></div>
              </OverviewRow>
            {/each}
            {#each yours.lacks as l (`${l.worker} ${l.gap.kind} ${l.gap.env} ${l.gap.subject} ${l.gap.text}`)}
              <OverviewRow icon={l.gap.kind === 'machine' || l.gap.kind === 'sandbox' ? 'server' : 'key'} name={l.worker} where={l.gap.env ? `env ${l.gap.env}` : ''}>
                <div class="asked">
                  {#if l.gap.kind === 'sign_in'}{l.gap.subject} is signed out. {l.stops.map((p) => p.display_name).join(', ')} cannot start until you sign in.
                  {:else}{l.gap.kind === 'token' ? `It lacks ${l.gap.text}.` : l.gap.text}{/if}
                </div>
                <div class="row tight"><wa-button size="s" href="/workers">{lacking[l.gap.kind] ?? 'Look at it'}</wa-button></div>
              </OverviewRow>
            {/each}
            {#each yours.joining as w (w.id)}
              <OverviewRow icon="server" name={w.id} where={w.hostname} at={w.registered_at}>
                <div class="asked">It asks to work for you.</div>
                <div class="row tight"><wa-button size="s" href="/workers">Look at it</wa-button></div>
              </OverviewRow>
            {/each}
          </ul>
        </Card>
      {/if}

      <Card title="Going on" flush>
        {#snippet actions()}{#if agents.length}<State tone="active" label={String(agents.length)} />{/if}{/snippet}
        {#if agents.length}
          <ul class="plain">
            {#each agents as a (a.run_id)}
              <OverviewRow persona={a.persona} where="#{a.thread_id} {a.title}" href="/threads/{a.thread_id}"><div><AtWork work={a} /></div></OverviewRow>
            {/each}
          </ul>
        {:else if now.data}
          <Empty icon="circle-check">{yours.count ? 'Nothing is going on.' : 'Nothing is going on and nothing waits for you.'}</Empty>
        {/if}
      </Card>
    </div>

    <Card title="Just finished" flush>
      {#if ended.length}
        <ul class="plain">
          {#each ended as e (e.run_id)}
            <OverviewRow persona={e.persona} where="#{e.thread_id} {e.title}" href="/threads/{e.thread_id}" at={e.at}>
              {#if e.state === 'failed'}<Doing tone="failed" text={e.text || 'Failed'} />{:else}<div class="came small">{e.text || (e.state === 'stopped' ? 'Stopped' : 'Finished')}</div>{/if}
            </OverviewRow>
          {/each}
        </ul>
      {:else if now.data}
        <Empty icon="message">What agents finish is here.</Empty>
      {/if}
    </Card>
  </div>
</Page>

<style>
  .machine {
    display: inline-flex;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-inline-start: var(--uf-space-sm);
    color: var(--wa-color-text-normal);
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--uf-failed-dot);
  }
  .dot.online {
    background: var(--uf-done-dot);
  }
  .asked,
  .came {
    display: -webkit-box;
    -webkit-line-clamp: 6;
    line-clamp: 6;
    -webkit-box-orient: vertical;
    overflow: hidden;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .came {
    -webkit-line-clamp: 2;
    line-clamp: 2;
    white-space: normal;
  }
</style>
