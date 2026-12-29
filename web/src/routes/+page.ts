import { redirect } from '@sveltejs/kit'
import { prefs } from '#lib/prefs.svelte.ts'

export const load = () => redirect(307, prefs.project ? `/projects/${prefs.project}` : '/threads')
