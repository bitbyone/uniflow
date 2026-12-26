<script lang="ts">
  // What the agents of a project can be told and given: its own blocks and
  // the company's.
  import BlocksPage from '#lib/blocks/BlocksPage.svelte'

  let { data } = $props()
</script>

{#key data.id}<BlocksPage project={data.id} />{/key}
