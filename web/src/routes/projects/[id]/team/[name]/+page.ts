import { loadEditor } from '#lib/blocks/load.ts'

export const load = async ({ params, parent }) => {
  const { id } = await parent()
  await loadEditor(id, params.name)
  return { name: params.name }
}
