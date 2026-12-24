<script lang="ts">
  // What went wrong, where it did; nothing when nothing did.
  let { error }: { error?: Error | string | null } = $props()
</script>

{#if error}
  <wa-callout variant="danger" size="s"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{typeof error === 'string' ? error : error.message}</wa-callout>
{/if}
