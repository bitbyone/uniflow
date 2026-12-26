import { redirect } from '@sveltejs/kit'

// Personas are a part of the company now.
export const load = () => redirect(308, '/company/personas')
