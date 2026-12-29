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
  // A link in the menu is pressed itself: Web Awesome's own is clicked by a
  // script, and a phone need not open an app for that.
  let followed = false
  function select(e: CustomEvent<{ item: HTMLElement & { value: string } }>) {
    const { item } = e.detail
    if (!followed) item.querySelector('a')?.click()
    followed = false
    more[Number(item.value)]?.onclick?.()
  }
  const variant = $derived(main?.brand ? 'brand' : undefined)
</script>

{#if main}
  <div class={['actions', { split: more.length }]}>
    <wa-button {variant} href={main.href} target={main.target} disabled={!!main.disabled} loading={!!main.loading} onclick={main.onclick}><wa-icon slot="start" name={main.icon}></wa-icon> {main.label}</wa-button>
    {#if more.length}
      <wa-dropdown placement="bottom-end" onwa-select={select}>
        <wa-button slot="trigger" class="more" {variant}><wa-icon name="chevron-down" label="More actions"></wa-icon></wa-button>
        {#each more as a, i (a.label)}<wa-dropdown-item value={String(i)} disabled={!!a.disabled}><wa-icon slot="icon" name={a.icon}></wa-icon>{#if a.href}<a href={a.href} target={a.target} tabindex="-1" onclickcapture={(e) => (followed = e.isTrusted)}>{a.label}</a>{:else}{a.label}{/if}</wa-dropdown-item>{/each}
      </wa-dropdown>
    {/if}
  </div>
{/if}

<style>
  /* The whole line is the link. */
  wa-dropdown-item {
    position: relative;
  }
  wa-dropdown-item a {
    color: inherit;
    text-decoration: none;
  }
  wa-dropdown-item a::after {
    content: '';
    position: absolute;
    inset: 0;
  }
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
