// Who gets the things of the Blocks page, and what becomes of them there.
import { needsSignIn } from '#lib/mcp.ts'
import type { Block, BlockAgent, Registry } from '#lib/types.ts'
import type { Blocks, Names } from './blocks.ts'
import { placed } from './placeholders.ts'
import { gives, type Thing } from './things.ts'

export type Do = 'open' | 'tools' | 'check' | 'company' | 'off' | 'on' | 'remove'

const icons: Record<Do, string> = { open: 'pen', tools: 'screwdriver-wrench', check: 'rotate', company: 'building', off: 'eye-slash', on: 'eye', remove: 'trash' }

export class Uses {
  private readonly agents: BlockAgent[]

  constructor(
    readonly bs: Blocks,
    private readonly names: Names,
    private readonly registry: Registry | undefined,
    agents: BlockAgent[],
    // The project that looks, 0 for the company.
    private readonly project: number,
  ) {
    this.agents = agents.filter((a) => !project || a.project_id === project)
  }

  // Whether it is changed here.
  mine = (t: Thing) => t.project_id === this.project

  agentName = (a: BlockAgent) =>
    `${this.names.personas.find((p) => p.name === a.persona)?.display_name ?? a.persona} in ${this.names.projects.find((p) => p.id === a.project_id)?.name ?? a.project_id}`

  getting(t: Thing): BlockAgent[] {
    return this.agents.filter((a) => {
      if (t.item) return a.items.includes(t.item.id)
      if (t.source) return (this.registry?.items ?? []).some((i) => i.source_id === t.source!.id && a.items.includes(i.id))
      return t.server ? a.servers.includes(t.server.id) : a.blocks.includes(t.block.id)
    })
  }

  // Who of them does not get something it leads to.
  lacking(t: Thing): BlockAgent[] {
    const folderOf = (b: Block) => this.registry?.items?.find((i) => i.id === b.item_id)?.source_id
    const leads = (b: Block, fromDocument: boolean) => gives(b, t) || (fromDocument && !!t.source && b.item_id > 0 && folderOf(b) === t.source.id)
    return this.agents.filter((a) => a.links.some((l) => {
      const b = this.bs.block(l.block)
      return !l.gone && !!b && leads(b, !!l.from)
    }))
  }

  // The company's blocks that bring it to the project, which may turn them
  // off for its team.
  brings(t: Thing): number[] {
    if (!this.project || t.project_id) return []
    return this.bs.all.filter((b) => !b.project_id && gives(b, t) && this.bs.usedIn(b.id, this.names).length > 0 && !(t.item && b.source_id > 0)).map((b) => b.id)
  }
  isOff(t: Thing): boolean {
    const ids = this.brings(t)
    return ids.length > 0 && ids.every((id) => this.bs.override(id)?.off)
  }

  // What taking it away does, a line each.
  losses(t: Thing): string[] {
    const used = t.block.id > 0 ? this.bs.usedIn(t.block.id, this.names) : []
    const named = this.namedIn(t)
    return [
      used.length ? `It is in ${used.join(', ')}.` : '',
      named.length ? `${named.join(', ')} ${named.length === 1 ? 'names' : 'name'} it.` : '',
      this.getting(t).length ? 'Whoever gets it loses it, from their next run on.' : '',
    ]
  }
  // The texts that name it, which would name nothing.
  private namedIn(t: Thing): string[] {
    const name = t.name.replace(/\.md$/, '')
    const at = new RegExp(`@${name.replace(/[.*+?^$()|[\]\\{}]/g, '\\$&')}(?![\\p{L}\\p{N}_-])`, 'u')
    const says = (text: string) => (t.server ? placed(text).some((p) => p.key.startsWith(`mcp.${t.server!.id}.`)) : at.test(text))
    return this.bs.all.filter((b) => b.kind === 'text' && says(b.text)).map((b) => b.name)
  }

  acts(t: Thing): { act: Do; label: string; icon: string }[] {
    const mine = this.mine(t)
    // One out of a repository is only read here.
    const read = !!t.item?.source_id
    const out: [Do, string][] = [['open', !mine || read ? 'Show' : t.source ? (t.kind === 'doc' ? 'Name and purpose' : 'Show its skills') : 'Edit']]
    if (t.server && mine) out.push(['tools', 'Choose tools'])
    if ((t.server || t.source) && mine) out.push(['check', 'Check now'])
    if (this.brings(t).length) out.push(this.isOff(t) ? ['on', 'Turn on here'] : ['off', 'Turn off here'])
    if (this.project && mine && !read) out.push(['company', 'Make it the company\'s'])
    if (mine && !read) out.push(['remove', 'Remove'])
    return out.map(([act, label]) => ({ act, label, icon: act === 'open' && (!mine || read) ? 'eye' : icons[act] }))
  }

  signsIn = (t: Thing) => !!t.server && needsSignIn(t.server)
}
