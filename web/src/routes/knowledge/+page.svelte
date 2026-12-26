<script lang="ts">
  // The skills, documents and MCP servers every project sees. Personas get
  // them as blocks, under Company and in each project.
  import Registry from '#lib/knowledge/Registry.svelte'
  import Page from '#lib/ui/Page.svelte'
</script>

<Page title="Knowledge" subtitle="Skills, documents and MCP servers for every project; give them as blocks under Company">
  <Registry />
</Page>
