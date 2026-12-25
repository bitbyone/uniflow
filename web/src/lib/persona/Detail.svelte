<script lang="ts">
  // What a node of the map holds, and what can be changed about it.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked } from '#lib/dom.ts'
  import { about } from '#lib/format.ts'
  import { sourceName } from '#lib/knowledge.ts'
  import ItemDialog from '#lib/knowledge/ItemDialog.svelte'
  import PartDialog from '#lib/knowledge/PartDialog.svelte'
  import { usable } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import type { Assignment, MCPAssignment, PersonaPreview, Project } from '#lib/types.ts'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Side from '#lib/ui/Side.svelte'
  import AgentForm from './AgentForm.svelte'
  import type { Giving } from './give.ts'
  import InstructionsForm from './InstructionsForm.svelte'
  import { builtin, host, itemNode, partName, scopeOf, textHref, tokensOf } from './map.ts'

  let { id, preview, project, projects, onselect, onmove, onclose }: {
    id: string
    preview: PersonaPreview
    project: Project
    projects: Project[]
    onselect: (id: string) => void
    onmove: (g: Giving, from: Assignment | MCPAssignment) => void
    onclose: () => void
  } = $props()

  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  const persona = $derived(preview.persona)
  const num = $derived(Number(id.split(':').at(-1)))
  const elsewhere = $derived(projects.filter((p) => p.id !== project.id && [p.persona, ...(p.team ?? [])].includes(persona.name)).map((p) => p.name))
  const shared = $derived(elsewhere.length ? `Shared: it changes in ${elsewhere.join(', ')} too.` : `Shared: any other project ${persona.display_name} joins gets it too.`)

  const choice = $derived(id.startsWith('item:') ? preview.knowledge.find((c) => c.item_id === num) : undefined)
  const item = createQuery(() => ({ ...q.item(num), enabled: id.startsWith('item:') }))
  // What the agent reads first stands first.
  const files = $derived((item.data?.files ?? []).toSorted((a, b) => Number(b.path === 'SKILL.md') - Number(a.path === 'SKILL.md')))
  // A repository, or what is written in uniflow, with what of it is given.
  const isGroup = $derived(id.startsWith('group:') || id === 'src:written' || /^src:\d+$/.test(id))
  const group = $derived(isGroup ? preview.knowledge.filter((c) => c.source_id === (num || 0) && (!id.startsWith('group:') || c.kind === id.split(':')[1])) : [])
  const source = $derived(registry.data?.sources?.find((s) => s.id === (choice?.source_id ?? num)))
  const isServer = $derived(id.startsWith('mcp:') || id.startsWith('src:mcp:'))
  const gets = $derived(isServer ? preview.mcp.find((c) => c.server_id === num) : undefined)
  const server = $derived(isServer ? servers.data?.servers?.find((s) => s.id === num) : undefined)

  const given = $derived((choice?.assignments ?? []).flatMap((a) => registry.data?.assignments?.find((x) => x.id === a) ?? []))
  const givenMCP = $derived((gets?.assignments ?? []).flatMap((a) => servers.data?.assignments?.find((x) => x.id === a) ?? []))
  const here = $derived<MCPAssignment>({ id: 0, server_id: num, persona: persona.name, project_id: project.id, tools: gets?.tools ?? null })

  let editing = $state(false)
  let choosing = $state<MCPAssignment | null>(null)
  const act = createMutation(() => ({ mutationFn: (f: () => Promise<unknown>) => f() }))

  const whose = (a: { persona: string; project_id: number }) =>
    ({ here: `${persona.display_name}, only here`, team: 'The whole team', everywhere: `${persona.display_name}, in every project`, builtin: '' })[scopeOf(a)]
  function take(what: string, a: Assignment | MCPAssignment, f: () => Promise<void>) {
    const scope = scopeOf(a)
    if (scope === 'here' || confirm(`Take ${what} from ${scope === 'team' ? `the whole team of ${project.name}` : `${persona.display_name} in every project`}?`)) act.mutate(f)
  }
  const itemGiving = (a: Assignment): Giving => a.item_id
    ? { what: 'item', id: a.item_id, name: choice!.name, kind: choice!.kind, own: (item.data?.project_id ?? 0) > 0 }
    : { what: 'source', id: a.source_id, name: `all of ${source ? sourceName(source) : 'the repository'}`, kind: choice!.kind, own: (source?.project_id ?? 0) > 0 }

  const title = $derived(
    id === 'uniflow' || id === 'src:uniflow' ? 'How uniflow works'
    : id === 'own' || id === 'src:persona' ? 'Instructions'
    : id === 'here' || id === 'src:project' ? `Extra instructions in ${project.name}`
    : id === 'agent' ? 'Agent'
    : isServer ? (gets?.name ?? server?.name ?? 'MCP server')
    : isGroup ? (source ? sourceName(source) : 'Written in uniflow')
    : (choice?.name ?? ''))
</script>

<Side {title} {onclose}>
  <ErrorNote error={act.error} />

  {#if id === 'uniflow' || id === 'src:uniflow'}
    <p class="quiet small anywhere">
      uniflow adds this itself, {about(tokensOf(preview, builtin))} tokens, and the same to every persona. A run fills in what is in angle brackets.
      {#if preview.flow && preview.lead}Tasks here run the flow <a href="/projects/{project.id}/flows/{encodeURIComponent(preview.flow)}">{preview.flow}</a>: each step adds what it is to do.{/if}
    </p>
    {#each preview.parts.filter((p) => builtin.includes(p.kind)) as p (p.kind)}
      <h3>{partName[p.kind]} <span class="quiet">{about(p.tokens)}</span> <a class="small" href={textHref(p)}>Change</a></h3>
      <pre class="wrap">{p.text.trim()}</pre>
    {:else}<p>The persona's instructions say it all themselves.</p>{/each}
  {:else if id === 'own' || id === 'src:persona'}
    <InstructionsForm was={persona.prompt_template} required note={shared}
      hint="Who the persona is and how it works. .Task, .Project, .Persona, .Thread and .JobToken in double braces are filled in; what is left out of them uniflow adds."
      save={(text) => api.savePersona({ ...persona, prompt_template: text })} />
  {:else if id === 'here' || id === 'src:project'}
    <InstructionsForm was={preview.instructions} note={`Only ${persona.display_name} in ${project.name} gets it.`}
      hint="Comes after the persona's own instructions, as it is written. Empty adds nothing."
      save={(text) => api.instruct(project.id, persona.name, text)} />
  {:else if id === 'agent'}
    <AgentForm {persona} note={shared} />
  {:else if isServer}
    <p class="quiet small anywhere">{server ? host(server.url) : ''}{gets && !gets.left_out ? ` · ${about(gets.tokens)} tokens for its tools, less with an agent that loads them only as it needs them` : ''}</p>
    {#if gets?.left_out}
      <wa-callout variant="warning" size="s"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>Not given now: {gets.left_out}. <a href="/projects/{project.id}/knowledge?kind=mcp">MCP servers</a></wa-callout>
    {/if}
    <h3>Given to</h3>
    {#each givenMCP as a, i (a.id)}
      <div class="given">
        <span class="grow">{whose(a)}{#if i > 0}<span class="quiet">, a narrower one counts</span>{/if}</span>
        <wa-button size="s" appearance="plain" onclick={() => (choosing = a)}>{a.tools ? `${a.tools.length} tools` : 'All tools'}</wa-button>
        <IconButton icon="users" label="Change who gets it" onclick={() => onmove({ what: 'server', id: num, name: gets!.name, own: (server?.project_id ?? 0) > 0 }, a)} />
        <IconButton icon="trash" label="Take it away" onclick={() => take(gets!.name, a, () => api.unassignMCP(a.id))} />
      </div>
    {/each}
    {#if givenMCP.length && scopeOf(givenMCP[0]) !== 'here'}
      <wa-button size="s" onclick={() => (choosing = here)}>Choose other tools only here</wa-button>
    {/if}
    <h3>Tools</h3>
    {#each server?.tools.filter(usable) ?? [] as t (t.name)}
      {@const on = gets?.tools?.includes(t.name)}
      <div class="tool" class:off={!on}>
        <wa-icon name={on ? 'check' : 'xmark'} label={on ? 'Given' : 'Not given'}></wa-icon>
        <div class="grow"><b class="anywhere">{t.name}</b><div class="quiet tiny cut">{t.description || t.title}</div></div>
        <span class="quiet">{about(gets?.by_tool[t.name] ?? 0)}</span>
      </div>
    {:else}<p class="quiet small anywhere">None is allowed.</p>{/each}
  {:else if isGroup}
    {#if source}<p class="quiet small anywhere">{source.url}, {source.ref || 'default branch'} at <code>{source.commit.slice(0, 7)}</code>. <a href="/projects/{project.id}/knowledge">Knowledge</a></p>{/if}
    {#each group as c (c.item_id)}
      {@const n = itemNode(c, registry.data)}
      <button class="line" class:off={n.out} onclick={() => onselect(n.id)}>
        <span class="grow"><b>{c.name}</b><span class="quiet tiny cut">{n.sub}</span></span>
        <span class="quiet">{n.out ? '' : about(c.tokens)}</span>
      </button>
    {/each}
  {:else if choice}
    <p class="quiet small anywhere">{choice.description}</p>
    {#if choice.instead_of}
      <wa-callout variant="warning" size="s"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>Not given:
        {persona.display_name} gets <button class="link" onclick={() => onselect(`item:${choice.instead_of}`)}>another {choice.name}</button>, given more narrowly.</wa-callout>
    {:else}
      <p class="small anywhere">{about(choice.tokens)} tokens at the start{#if choice.on_use}, {about(choice.on_use)} more when it reads it{/if}.<br /><code>{choice.path}</code></p>
    {/if}
    <h3>Given to</h3>
    {#each given as a (a.id)}
      <div class="given">
        <span class="grow">{whose(a)}{#if a.source_id}<span class="quiet">, with all of its repository</span>{/if}</span>
        {#if choice.kind === 'doc'}
          <wa-checkbox size="s" checked={a.always} title="Whole in every prompt, not only when it is read" onchange={(e: Event) => { const always = checked(e); act.mutate(() => api.assign({ ...a, always })) }}>Always in the prompt</wa-checkbox>
        {/if}
        <IconButton icon="users" label="Change who gets it" onclick={() => onmove(itemGiving(a), a)} />
        <IconButton icon="trash" label="Take it away" onclick={() => take(itemGiving(a).name, a, () => api.unassign(a.id))} />
      </div>
    {/each}
    <h3 class="row tight"><span class="grow">Content</span>
      {#if !choice.source_id}<wa-button size="s" appearance="plain" onclick={() => (editing = true)}><wa-icon slot="start" name="pen"></wa-icon> Edit</wa-button>{/if}
    </h3>
    <p class="quiet small anywhere">{source ? `From ${sourceName(source)} at ${choice.commit.slice(0, 7)}` : 'Written in uniflow'}</p>
    {#each files as f, i (f.path)}
      <wa-details summary={f.path} open={i === 0}><pre class="wrap">{f.text || (f.size ? `Not text, ${f.size} bytes.` : 'Empty.')}</pre></wa-details>
    {/each}
  {:else}
    <p class="quiet small anywhere">{persona.display_name} does not get it any more.</p>
  {/if}
</Side>

{#if editing && choice}<ItemDialog id={choice.item_id} kind={choice.kind} project={project.id} onclose={() => (editing = false)} />{/if}
{#if choosing && server}<PartDialog assignment={choosing} {server} name={whose(choosing)} onclose={() => (choosing = null)} />{/if}

<style>
  h3 {
    margin-top: var(--wa-space-2xs);
  }
  .cut {
    display: block;
  }
  .given,
  .tool {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding-top: var(--wa-space-2xs);
    border-top: 1px solid var(--uf-line);
    font-size: var(--wa-font-size-s);
  }
  .given {
    flex-wrap: wrap;
  }
  .line {
    font-size: var(--wa-font-size-s);
  }
  .off {
    opacity: 0.6;
  }
  .link {
    height: auto;
    margin: 0;
    padding: 0;
    border: none;
    background: none;
    color: var(--wa-color-text-link);
    font: inherit;
    text-decoration: underline;
    cursor: pointer;
  }
</style>
