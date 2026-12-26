import { loadEditor } from '#lib/blocks/load.ts'

export const load = async ({ parent }) => {
  const { id } = await parent()
  await loadEditor(id, '')
}
