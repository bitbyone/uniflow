<script lang="ts">
  // A small button that is only an icon; what it does is its label.
  let { icon, label, onclick, loading = false, disabled = false, ...rest }: {
    icon: string
    label: string
    onclick?: (e: MouseEvent) => void
    loading?: boolean
    disabled?: boolean
    href?: string
    // Where in a Web Awesome element around it.
    slot?: string
  } = $props()
</script>

<wa-button size="s" appearance="plain" title={label} {...rest} {loading} {disabled} {onclick}><wa-icon name={icon} {label}></wa-icon></wa-button>

<style>
  wa-button {
    color: var(--wa-color-text-quiet);
  }
  wa-button::part(base) {
    width: var(--uf-control-s);
    padding-inline: 0;
    color: inherit;
  }
  wa-button:hover {
    color: var(--wa-color-text-normal);
  }
</style>
