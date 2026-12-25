<script lang="ts">
  // Exactly what an agent is given at the start of a run: its prompt part
  // after part, its files, and the tools of its MCP servers.
  import { about } from '#lib/format.ts'
  import type { PersonaPreview } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import { partName, textHref } from './map.ts'

  let { preview, onclose }: { preview: PersonaPreview; onclose: () => void } = $props()

  const files = $derived(preview.knowledge.filter((c) => !c.instead_of))
  const servers = $derived(preview.mcp.filter((c) => !c.left_out))
  const prompt = $derived(preview.parts.map((p) => p.text).join(''))
</script>

<Dialog title="What {preview.persona.display_name} gets" size="xl" {onclose}>
  <p class="quiet small">
    Put together as for a run, from what is set now. What a run fills in is in angle brackets.
    {#if preview.flow && preview.lead}The project's tasks run the flow {preview.flow}: each step adds what it is to do, and one that is not free leaves the team out.{/if}
  </p>
  <div class="row tight"><h3>Prompt</h3><wa-copy-button value={prompt}></wa-copy-button></div>
  {#each preview.parts as p, i (i)}
    <wa-details open>
      <span slot="summary">{partName[p.kind]} <span class="quiet">{about(p.tokens)}</span></span>
      {#if p.said}<p class="small"><a href={textHref(p)}>Change what uniflow says here</a></p>{/if}
      <pre class="wrap">{p.text.trim()}</pre>
    </wa-details>
  {/each}
  {#if files.length}
    <h3>Files beside the repositories</h3>
    <ul class="plain small stack tight">{#each files as c (c.item_id)}<li class="anywhere"><code>{c.path}</code> {#if c.on_use}<span class="quiet">{about(c.on_use)} when read</span>{/if}</li>{/each}</ul>
  {/if}
  {#if servers.length}
    <h3>Tools of MCP servers</h3>
    <ul class="plain small stack tight">{#each servers as s (s.server_id)}<li class="anywhere"><b>{s.name}</b> <span class="quiet">{about(s.tokens)}</span>: {s.tools?.join(', ')}</li>{/each}</ul>
  {/if}
</Dialog>
