<script lang="ts" module>
  import { kindIcon } from './blocks.ts'

  const kinds = [
    ['text', kindIcon.text, 'Instructions'],
    ['doc', kindIcon.doc, 'Document'],
    ['folder', 'folder', 'Folder of documents from git'],
    ['skill', kindIcon.skill, 'Skill'],
    ['skills', 'code-branch', 'Skills from git'],
    ['mcp', kindIcon.mcp, 'MCP server'],
    ['group', kindIcon.group, 'Group'],
  ] as const
  export type NewKind = (typeof kinds)[number][0]
</script>

<script lang="ts">
  // The menu of what can be made on the Blocks page.
  let { onpick }: { onpick: (kind: NewKind) => void } = $props()
</script>

<wa-dropdown placement="bottom-end" onwa-select={(e: CustomEvent<{ item: { value: string } }>) => onpick(e.detail.item.value as NewKind)}>
  <wa-button slot="trigger" variant="brand"><wa-icon slot="start" name="plus"></wa-icon> New block</wa-button>
  {#each kinds as [kind, icon, label] (kind)}<wa-dropdown-item value={kind}><wa-icon slot="icon" name={icon}></wa-icon>{label}</wa-dropdown-item>{/each}
</wa-dropdown>
