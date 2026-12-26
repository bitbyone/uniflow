<script lang="ts">
  // The skills, documents and MCP servers a project sees, its own and
  // everyone's. Its team gets them as blocks.
  import Registry from '#lib/knowledge/Registry.svelte'

  let { data } = $props()
</script>

{#key data.id}<Registry project={data.id} />{/key}
