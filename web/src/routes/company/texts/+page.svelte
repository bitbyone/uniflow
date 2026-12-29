<script lang="ts">
  // What uniflow itself tells agents: its texts, to be changed here, and
  // its tools as agents see them. ?text= opens one.
  import { createQuery } from '@tanstack/svelte-query'
  import { goto } from '$app/navigation'
  import { page } from '$app/state'
  import { companyTabs } from '#lib/blocks/company.ts'
  import { about } from '#lib/format.ts'
  import TextDialog from '#lib/persona/TextDialog.svelte'
  import { q } from '#lib/queries.ts'
  import Card from '#lib/ui/Card.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Page from '#lib/ui/Page.svelte'

  const told = createQuery(() => q.texts())
  const key = $derived(page.url.searchParams.get('text'))
  const open = $derived(told.data?.texts.find((t) => t.key === key))
  const show = (key?: string) => goto(key ? `?text=${key}` : page.url.pathname, { reset: false, replace: true })
</script>

<Page title="Company" name="What uniflow says" subtitle="Everything uniflow adds to what you tell agents yourself" tabs={companyTabs} tabbed>
  <Card title="Texts" hint="In the order a prompt has them" flush>
    <ul class="list">
      {#each told.data?.texts ?? [] as t (t.key)}
        <li>
          <div class="grow"><b>{t.title}</b><small>{t.about}</small></div>
          {#if t.changed_at}<span class="tag brand">{t.text ? 'Changed' : 'Says nothing'}</span>{/if}
          <span class="quiet small num">{about(t.tokens)}</span>
          <IconButton icon="pen" label="Edit {t.title}" onclick={() => show(t.key)} />
        </li>
      {/each}
    </ul>
  </Card>

  <Card title="Tools" hint="As every agent sees them; they come with uniflow's version">
    <div class="stack tight">
      {#each told.data?.tools ?? [] as t (t.name)}
        <wa-details summary={t.name}>
          <div class="stack tight">
            <p class="small">{t.description}</p>
            <dl class="facts small">
              {#each t.args as a (a.name)}<dt><code>{a.name}</code></dt><dd>{a.about}{#if a.optional}<span class="quiet">, may be left out</span>{/if}</dd>{/each}
            </dl>
          </div>
        </wa-details>
      {/each}
    </div>
  </Card>

  <p class="quiet small">
    Beside this an agent gets its persona's instructions, a project's, what a flow's step is to do, and what it is given in Knowledge. The agent's own system prompt and the
    repository's <code>CLAUDE.md</code> or <code>AGENTS.md</code> are not uniflow's. Each run's prompt is kept with its thread, in Collaboration.
  </p>
</Page>

{#if open}{#key open.key}<TextDialog text={open} onclose={() => show()} />{/key}{/if}
