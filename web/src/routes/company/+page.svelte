<script lang="ts">
  // What every persona gets in every project, before anything of its own.
  import { companyTabs } from '#lib/blocks/company.ts'
  import Editor from '#lib/blocks/Editor.svelte'
  import Page from '#lib/ui/Page.svelte'
</script>

<Page title="Company" subtitle="What every persona gets in every project, before anything of its own" tabs={companyTabs} tabbed>
  <Editor />
</Page>
