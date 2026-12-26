import { loadEditor } from '#lib/blocks/load.ts'

export const load = async ({ params }) => {
  await loadEditor(0, params.name)
  return { name: params.name }
}
