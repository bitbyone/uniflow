<script lang="ts">
  // What every persona of the project's team gets here, after the company's
  // and its own.
  import Editor from '#lib/blocks/Editor.svelte'

  let { data } = $props()
</script>

{#key data.id}<Editor project={data.id} />{/key}
