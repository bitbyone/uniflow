// What the pages of MCP servers say of them.
import type { MCPServer, MCPTool } from './types'

export const usable = (t: MCPTool) => t.allowed !== '' && t.allowed === t.hash
export const isNew = (t: MCPTool) => !t.decided
export const isChanged = (t: MCPTool) => t.allowed !== '' && t.allowed !== t.hash

export const needsSignIn = (s: MCPServer) => s.auth === 'oauth' && (!s.has_secret || s.error.includes('sign in'))

// waiting says the person has something to do for a server.
export const waiting = (s: MCPServer) => s.error !== '' || needsSignIn(s) || s.tools.some((t) => isNew(t) || isChanged(t))

// headerValue is what a token is sent as: "Bearer " goes before one for
// the Authorization header, unless the server wants something else there.
export function headerValue(header: string, prefix: string, token: string): string {
  token = token.trim()
  const before = prefix || (/^(authorization)?$/i.test(header.trim()) && !token.includes(' ') ? 'Bearer ' : '')
  return !token || token.startsWith(before) ? token : before + token
}

// nameFor is a name agents can know a server by.
export function nameFor(text: string): string {
  return text.toLowerCase().replace(/[^a-z0-9]+/g, '-').slice(0, 40).replace(/^-+|-+$/g, '')
}
