<script lang="ts" module>
  import type { Do, Uses } from './uses.ts'
  import type { Thing } from './things.ts'

  // What the rows and the cards of the Blocks page reach of it.
  export interface PageCtx {
    uses: Uses
    all: Thing[]
    opened: Set<string>
    // Signing in to an MCP server is under way.
    signing: boolean
    toggle: (key: string) => void
    open: (t: Thing) => void
    run: (a: Do, t: Thing) => void
    review: (t: Thing) => void
    signIn: (t: Thing) => void
  }
</script>

<script lang="ts">
  // A thing on the Blocks page, or one inside a folder there.
  import { waiting } from '#lib/mcp.ts'
  import BlockRow from './BlockRow.svelte'
  import { what } from './things.ts'

  let { t, inside = false, ctx }: { t: Thing; inside?: boolean; ctx: PageCtx } = $props()

  const uses = $derived(ctx.uses)
  const lack = $derived(uses.lacking(t))
  const who = $derived(uses.getting(t))
  const off = $derived(uses.isOff(t))
  const mine = $derived(uses.mine(t))
  const holds = $derived(!inside && (!!t.source || t.kind === 'group'))
</script>

<BlockRow icon={t.icon} title={what(t)} name={t.name} about={off ? 'Turned off here' : `${what(t)}${t.about ? ` · ${t.about}` : ''}`} {off}
  open={holds ? ctx.opened.has(t.key) : undefined} onopen={() => (holds ? ctx.toggle(t.key) : ctx.open(t))}
  acts={uses.acts(t).map((a) => ({ value: a.act, label: a.label, icon: a.icon, danger: a.act === 'remove' }))} onact={(a) => ctx.run(a as Do, t)}>
  {#if t.source?.update && mine}<wa-button size="s" variant="brand" onclick={() => ctx.review(t)}>Review update</wa-button>{/if}
  {#if uses.signsIn(t) && mine}
    <wa-button size="s" variant="brand" loading={ctx.signing} onclick={() => ctx.signIn(t)}><wa-icon slot="start" name="key"></wa-icon> Sign in</wa-button>
  {:else if t.server && waiting(t.server) && mine}
    <wa-button size="s" variant="brand" onclick={() => ctx.run('tools', t)}>Choose tools</wa-button>
  {/if}
  {#if lack.length}
    <a class="tag warn" href="/projects/{lack[0]!.project_id}/team/{encodeURIComponent(lack[0]!.persona)}" title="It leads to something they do not get: {lack.map(uses.agentName).join(', ')}">
      misses something in {lack.length === 1 ? uses.agentName(lack[0]!) : `${lack.length} places`}
    </a>
  {/if}
  {#if !inside}<span class="tag" title={who.map(uses.agentName).join(', ')}>{who.length ? `${who.length} ${who.length === 1 ? 'agent' : 'agents'}` : 'no one gets it'}</span>{/if}
</BlockRow>
