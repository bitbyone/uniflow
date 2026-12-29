<script lang="ts">
  // All that personas can be told and given in every project: where blocks
  // are made. Who gets them is said in the lists.
  import BlocksPage from '#lib/blocks/BlocksPage.svelte'
  import { companyTabs } from '#lib/blocks/company.ts'
  import Page from '#lib/ui/Page.svelte'
</script>

<Page title="Company" name="Blocks" subtitle="What agents can be told and given, for every project" tabs={companyTabs} tabbed>
  <BlocksPage />
</Page>
