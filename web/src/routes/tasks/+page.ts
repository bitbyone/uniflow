import { redirect } from '@sveltejs/kit'

// Tasks are called threads now; links to them are in Slack and elsewhere.
export const load = () => redirect(308, '/threads')
