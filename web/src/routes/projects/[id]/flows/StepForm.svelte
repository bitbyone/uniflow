<script lang="ts">
  // A step of a flow, edited: each change is made to the flow's text, the
  // one source of the flow, and handed back as the new text.
  import { value } from '#lib/dom.ts'
  import { ASK, DONE, FAIL, kindOf, read, removeStep, renameStep, setField, setKind, setOn, text, type FlowDef, type StepKind } from '#lib/flow.ts'
  import { label, type Offered } from '#lib/offers.ts'
  import type { Persona } from '#lib/types.ts'

  let {
    source,
    def,
    name,
    team,
    personas,
    offers,
    onchange,
    onrename,
  }: {
    source: string
    def: FlowDef
    name: string
    team: string[]
    personas: Persona[]
    offers: Map<string, Offered>
    onchange: (source: string) => void
    onrename: (name: string | null) => void
  } = $props()

  const step = $derived(def.steps?.[name] ?? {})
  const kind = $derived(kindOf(step))
  const steps = $derived(Object.keys(def.steps ?? {}))
  // What the step can end with: the person's answers, or the outcomes.
  const ways = $derived(kind === 'ask' ? (step.options ?? []) : (step.outcomes ?? []))
  const targets = $derived([...steps.filter((s) => s !== name), DONE, FAIL, ...(steps.includes(name) ? [name] : [])])
  const agent = $derived(personas.find((p) => p.name === step.persona)?.agent ?? '')
  const offer = $derived(offers.get(agent))
  const doHint = 'What the persona is to do. {{.Steps.NAME.Summary}} and .Outcome are what step NAME handed on, {{.Round}} how often this one ran.'
  const list = (s: string) => s.split(',').map((x) => x.trim()).filter(Boolean)

  // edit makes a change to the text's document and hands the text back.
  function edit(f: (doc: NonNullable<ReturnType<typeof read>['doc']>) => void) {
    const { doc } = read(source)
    if (!doc || doc.errors.length) return
    f(doc)
    onchange(text(doc))
  }
  const field = (f: Parameters<typeof setField>[2]) => (e: Event) => edit((d) => setField(d, name, f, value(e)))
  const number = (f: Parameters<typeof setField>[2]) => (e: Event) => edit((d) => setField(d, name, f, value(e) ? Number(value(e)) : undefined))
  const listField = (f: 'options' | 'outcomes') => (e: Event) => edit((d) => setField(d, name, f, list(value(e))))
</script>

<div class="stack">
  <div class="row">
    <wa-input size="s" label="Step" class="grow" value={name}
      onchange={(e: Event) => { const to = value(e).trim(); edit((d) => renameStep(d, name, to)); onrename(to) }}></wa-input>
    <wa-select size="s" label="Kind" value={kind} onchange={(e: Event) => edit((d) => setKind(d, name, value(e) as StepKind, team[0] ?? ''))}>
      <wa-option value="agent">A persona does it</wa-option>
      <wa-option value="free">A persona leads freely</wa-option>
      <wa-option value="ask">You answer</wa-option>
    </wa-select>
  </div>

  {#if kind === 'ask'}
    <wa-input size="s" label="Question" value={step.ask ?? ''} onchange={field('ask')}></wa-input>
    <wa-input size="s" label="Answers" hint="comma-separated; each can go elsewhere below" value={(step.options ?? []).join(', ')} onchange={listField('options')}></wa-input>
  {:else}
    <div class="row">
      <wa-select size="s" label="Persona" class="grow" value={step.persona ?? ''} onchange={field('persona')}>
        {#each team as m (m)}<wa-option value={m}>{personas.find((p) => p.name === m)?.display_name ?? m}</wa-option>{/each}
      </wa-select>
      {#if offer?.asked}
        <wa-select size="s" label="Model" value={step.model || '-'} onchange={(e: Event) => edit((d) => setField(d, name, 'model', value(e) === '-' ? '' : value(e)))}>
          <wa-option value="-">The persona's</wa-option>
          {#each offer.models as m (m.value)}<wa-option value={m.value}>{label(m)}</wa-option>{/each}
        </wa-select>
        <wa-select size="s" label="Effort" value={step.effort || '-'} onchange={(e: Event) => edit((d) => setField(d, name, 'effort', value(e) === '-' ? '' : value(e)))}>
          <wa-option value="-">The persona's</wa-option>
          {#each offer.efforts as m (m.value)}<wa-option value={m.value}>{label(m)}</wa-option>{/each}
        </wa-select>
      {/if}
    </div>
    <wa-textarea size="s" label="Do" rows="4" resize="auto" class="code" value={step.do ?? ''} onchange={field('do')}
      hint={doHint}></wa-textarea>
    <wa-input size="s" label="Outcomes" hint="comma-separated; the persona finishes with one, and each can go elsewhere below"
      value={(step.outcomes ?? []).join(', ')} onchange={listField('outcomes')}></wa-input>
  {/if}

  <fieldset>
    <legend>Then</legend>
    {#each ways as o (o)}
      <wa-select size="s" label="On {o}" value={step.on?.[o] ?? '-'} onchange={(e: Event) => edit((d) => setOn(d, name, o, value(e) === '-' ? '' : value(e)))}>
        <wa-option value="-">as otherwise</wa-option>
        {#each targets as t (t)}<wa-option value={t}>{t}</wa-option>{/each}
      </wa-select>
    {/each}
    <wa-select size="s" label="Otherwise" value={step.next || DONE} onchange={(e: Event) => edit((d) => setField(d, name, 'next', value(e) === DONE ? '' : value(e)))}>
      {#each targets as t (t)}<wa-option value={t}>{t}</wa-option>{/each}
    </wa-select>
  </fieldset>

  <fieldset>
    <legend>Loop</legend>
    <div class="row">
      <wa-input size="s" type="number" min="0" label="At most, times" hint="0: no limit" value={String(step.max_visits ?? 0)} onchange={number('max_visits')}></wa-input>
      <wa-select size="s" label="Then" class="grow" value={step.on_max || '-'} disabled={!step.max_visits}
        onchange={(e: Event) => edit((d) => setField(d, name, 'on_max', value(e) === '-' ? '' : value(e)))}>
        <wa-option value="-">the task fails</wa-option>
        <wa-option value={ASK}>ask you how to go on</wa-option>
        {#each targets.filter((t) => t !== FAIL) as t (t)}<wa-option value={t}>go to {t}</wa-option>{/each}
      </wa-select>
    </div>
  </fieldset>

  <div class="row">
    {#if def.start !== name}<wa-button size="s" onclick={() => edit((d) => d.set('start', name))}>Make it the start</wa-button>{/if}
    <span class="grow"></span>
    <wa-button size="s" variant="danger" appearance="outlined" onclick={() => { edit((d) => removeStep(d, name)); onrename(null) }}>
      <wa-icon slot="start" name="trash"></wa-icon> Remove step
    </wa-button>
  </div>
</div>

<style>
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: end;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
    min-width: 10rem;
  }
  fieldset {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
    border: 1px solid var(--wa-color-surface-border);
    border-radius: var(--wa-border-radius-m);
    padding: var(--wa-space-s);
    margin: 0;
  }
  legend {
    font-weight: var(--wa-font-weight-semibold);
    padding: 0 var(--wa-space-2xs);
  }
  .code::part(textarea) {
    font-family: var(--wa-font-family-code);
    font-size: var(--wa-font-size-s);
  }
</style>
