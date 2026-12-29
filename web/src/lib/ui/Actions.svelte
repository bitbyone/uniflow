<script lang="ts" module>
  export interface Action {
    label: string
    icon: string
    // One of the two.
    onclick?: () => void
    href?: string
    target?: string
    brand?: boolean
    disabled?: boolean
    loading?: boolean
  }
</script>

<script lang="ts">
  // What one can do here: the first is the button, the others are in a menu
  // beside it.
  let { actions }: { actions: Action[] } = $props()

  const main = $derived(actions[0])
  const more = $derived(actions.slice(1))
  const variant = $derived(main?.brand ? 'brand' : undefined)
</script>

{#if main}
  <div class={['actions', { split: more.length }]}>
    <wa-button {variant} href={main.href} target={main.target} disabled={!!main.disabled} loading={!!main.loading} onclick={main.onclick}><wa-icon slot="start" name={main.icon}></wa-icon> {main.label}</wa-button>
    {#if more.length}
      <wa-dropdown placement="bottom-end" onwa-select={(e: CustomEvent<{ item: { value: string } }>) => more[Number(e.detail.item.value)]?.onclick?.()}>
        <wa-button slot="trigger" class="more" {variant}><wa-icon name="chevron-down" label="More actions"></wa-icon></wa-button>
        {#each more as a, i (a.label)}<wa-dropdown-item value={String(i)} href={a.href} target={a.target} disabled={!!a.disabled}><wa-icon slot="icon" name={a.icon}></wa-icon>{a.label}</wa-dropdown-item>{/each}
      </wa-dropdown>
    {/if}
  </div>
{/if}

<style>
  .actions {
    display: flex;
  }
  .split > wa-button::part(base) {
    border-inline-end-width: 0;
    border-start-end-radius: 0;
    border-end-end-radius: 0;
  }
  .split .more::part(base) {
    padding-inline: var(--uf-space-sm);
    /* The accent goes on where the main button's ends. */
    background-size: 1000% 100%;
    background-position: right;
    background-origin: border-box;
    border-inline-start-color: color-mix(in srgb, currentColor 25%, transparent);
    border-start-start-radius: 0;
    border-end-start-radius: 0;
  }
</style>
