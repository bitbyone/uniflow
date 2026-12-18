<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import type { Env } from '#lib/types.ts'

  const envs = createQuery(() => q.envs())
  let editing = $state<Env | null>(null)
  // The repository whose sbxenv files are listed; set by Find envs.
  let lookup = $state('')
  const files = createQuery(() => ({ ...q.envFiles(lookup), enabled: lookup !== '' }))

  const save = createMutation(() => ({
    mutationFn: (e: Env) => api.saveEnv(e),
    onSuccess: () => (editing = null),
  }))
  const remove = createMutation(() => ({ mutationFn: (name: string) => api.removeEnv(name) }))

  function edit(e?: Env) {
    save.reset()
    editing = e ? ($state.snapshot(e) as Env) : { name: '', repo: '', file: '', description: '' }
    lookup = editing.repo
  }

  function pick(file: string) {
    if (!editing) return
    editing.file = file
    const found = files.data?.find((f) => f.file === file)
    if (found && !editing.updated_at) editing.name = found.name || editing.name
  }

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (editing) save.mutate(editing)
  }

  const label = (file: string, name: string) => (name ? `${name} · ${file}` : file)
</script>

<div class="page-title">
  <h1>Envs</h1>
  <wa-button size="s" variant="brand" onclick={() => edit()}><wa-icon slot="start" name="plus"></wa-icon> New env</wa-button>
</div>

<div class="panel">
  {#if envs.data?.length === 0}
    <p class="quiet">
      No envs. An env is a sandbox definition from an env repository: one <code>*.sbxenv.yaml</code> file, which unibox
      makes the sandboxes of a project's tasks from.
    </p>
  {:else}
    <table class="dense">
      <thead><tr><th>Name</th><th>Repository</th><th>File</th><th>Description</th><th></th></tr></thead>
      <tbody>
        {#each envs.data ?? [] as e (e.name)}
          <tr>
            <td><b>{e.name}</b></td>
            <td><code>{e.repo}</code></td>
            <td><code>{e.file}</code></td>
            <td class="quiet">{e.description}</td>
            <td class="actions">
              <wa-button size="s" appearance="plain" onclick={() => edit(e)}><wa-icon name="pen" label="Edit"></wa-icon></wa-button>
              <wa-button size="s" appearance="plain" variant="danger" loading={remove.isPending && remove.variables === e.name}
                onclick={() => confirm(`Forget env ${e.name}? unibox keeps it on the workers that have it.`) && remove.mutate(e.name)}>
                <wa-icon name="trash" label="Remove"></wa-icon>
              </wa-button>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
  {#if remove.error}<wa-callout variant="danger" size="s">{remove.error.message}</wa-callout>{/if}
</div>

<wa-dialog label={editing?.updated_at ? `Env ${editing.name}` : 'New env'} open={!!editing} onwa-after-hide={onClosed(() => (editing = null))} style="--width: 44rem">
  {#if editing}
    <form class="stack" onsubmit={submit}>
      <div class="find">
        <wa-input label="Env repository" required class="grow"
          placeholder="https://github.com/org/agent-sandboxes.git" value={editing.repo}
          oninput={(e: Event) => editing && (editing.repo = value(e))}></wa-input>
        <wa-button loading={files.isFetching} disabled={!editing.repo} onclick={() => editing && (lookup = editing.repo.trim())}>
          <wa-icon slot="start" name="magnifying-glass"></wa-icon> Find envs
        </wa-button>
      </div>
      <span class="quiet hint">Its git URL; the control plane clones it with its own git and credentials.</span>
      {#if files.error}<wa-callout variant="danger" size="s">{files.error.message}</wa-callout>{/if}
      {#if files.data?.length === 0}<wa-callout variant="warning" size="s">The repository has no <code>*.sbxenv.yaml</code> file.</wa-callout>{/if}
      <wa-select label="Env file" required placeholder={files.data ? 'Pick one' : 'Find the envs first'} value={editing.file}
        onchange={(e: Event) => pick(value(e))}>
        {#each files.data ?? [] as f (f.file)}<wa-option value={f.file}>{label(f.file, f.name)}</wa-option>{/each}
        {#if editing.file && !files.data?.some((f) => f.file === editing?.file)}<wa-option value={editing.file}>{editing.file}</wa-option>{/if}
      </wa-select>
      <div class="cols">
        <wa-input label="Name" required hint="as unibox and projects know it; it cannot change" readonly={!!editing.updated_at}
          value={editing.name} oninput={(e: Event) => editing && (editing.name = value(e))}></wa-input>
        <wa-input label="Description" value={editing.description} oninput={(e: Event) => editing && (editing.description = value(e))}></wa-input>
      </div>
      {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
      <div class="row">
        <span class="quiet">A worker whose unibox lacks the env adds it at the next run.</span>
        <span class="grow"></span>
        <wa-button onclick={() => (editing = null)}>Cancel</wa-button>
        <wa-button variant="brand" type="submit" loading={save.isPending}>Save</wa-button>
      </div>
    </form>
  {/if}
</wa-dialog>

<style>
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .find {
    display: flex;
    align-items: flex-end;
    gap: var(--wa-space-xs);
  }
  .hint {
    margin-top: calc(-1 * var(--wa-space-xs));
    font-size: var(--wa-font-size-s);
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(14rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
  }
  .actions {
    white-space: nowrap;
    text-align: right;
  }
</style>
