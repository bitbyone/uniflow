// Shapes of the server's JSON, as internal/server/api returns them.

export type ThreadState = 'QUEUED' | 'RUNNING' | 'WAITING_HUMAN' | 'DONE' | 'FAILED'

export interface Thread {
  id: number
  project_id: number
  title: string
  state: ThreadState
  status_text: string
  // The persona that leads it, and the flow it runs: 'free' when its
  // lead decides.
  lead: string
  flow: string
  created_by: string
  // The room's thread a company agent started it from, 0 for none.
  from_thread: number
  slack_channel: string
  slack_thread_ts: string
  created_at: string
  updated_at: string
}

export interface Author {
  kind: 'agent' | 'human' | 'system'
  name: string
  display_name: string
  icon: string
}

export interface Message {
  id: number
  thread_id: number
  author: Author
  text: string
  attachments: Attachment[] | null
  question_id: number | null
  // The persona it is for, '' for the thread; and what it is between
  // personas: a handoff, a result, or a note only the web UI shows.
  to: string
  kind: '' | 'handoff' | 'result' | 'note' | 'notice'
  created_at: string
}

// A file of a message: an agent's picture, or whatever a person sent.
export interface Attachment {
  id: number
  name: string
  mime: string
  size: number
}

export interface Question {
  id: number
  // The start of the agent that asks, 0 for a flow.
  run_id: number
  text: string
  options: QuestionOption[] | null
  answer: string
  answered_by: string
  answered_at: string | null
}

// A suggested answer, with what the person should know of it where the
// agent says.
export interface QuestionOption {
  label: string
  detail?: string
}

// What a run used, as its agent reports it; 0 where it does not.
export interface Usage {
  turns: number
  context_used: number
  context_size: number
  input_tokens: number
  output_tokens: number
  cached_read_tokens: number
  cached_write_tokens: number
  thought_tokens: number
  cost: number
  currency: string
}

export interface Run {
  id: number
  thread_id: number
  // The start of the agent that asks, 0 for a flow.
  run_id: number
  persona: string
  state: string
  worker_id: string
  agent: string
  model: string
  env: string
  summary: string
  error: string
  attach_command: string
  usage: Usage
  // What its start came to, and when.
  steps?: { name: RunStep; at: string }[] | null
  created_at: string
  started_at: string | null
  finished_at: string | null
}

// The steps of a start: its sandbox runs, its directory is prepared, its
// agent opens a session, and is at work.
export type RunStep = 'sandbox' | 'code' | 'agent' | 'work'

// What goes on in every project and room.
export interface Now {
  asks: Ask[]
  agents: AtWork[]
  // What ended last, the latest first.
  ended: Ended[]
  // How many of each worker's slots are taken.
  slots: Record<string, number>
}

interface InThread {
  thread_id: number
  title: string
  project_id: number
}

export interface Ask extends InThread {
  persona: string
  question: Question & { created_at: string }
}

// An agent at work or about to be; one that waits for an answer is an Ask.
export interface AtWork extends InThread {
  run_id: number
  persona: string
  state: 'queued' | 'assigned' | 'running'
  agent: string
  env: string
  worker_id: string
  // '' while it is not known.
  step: RunStep | ''
  // What the agent says it does.
  text: string
  since: string
  // Until when what it does now takes in all but rare starts.
  usually: string | null
  // Its worker is out of reach.
  lost: boolean
  // Why it does not start yet: every worker is full, those that could take
  // it are offline, or there is none. askers hold a slot until answered.
  waits: { for: 'slot' | 'worker' | 'setup'; workers: string[]; askers: string[] } | null
}

export interface Ended extends InThread {
  run_id: number
  persona: string
  state: 'finished' | 'failed' | 'stopped'
  text: string
  at: string
}

export interface LogLine {
  id: number
  line: string
  at: string
}

export interface Repo {
  url: string
  base_branch: string
}

export interface Project {
  id: number
  name: string
  slack_channel: string
  repos: Repo[] | null
  env: string
  // The lead, and the other personas that may take part in its threads.
  persona: string
  team: string[] | null
  // How its threads may go, step by step; a thread runs default_flow unless
  // it names another, and none leaves it to the lead.
  flows: ProjectFlow[] | null
  default_flow: string
  // A room: a channel outside the projects, where company agents work
  // (ADR 0029). It has no repositories and no flows.
  room: boolean
}

// A plan of uniflow's configuration (ADR 0020).
export interface PlanSpec {
  kind: string
  summary: string
  concerns: string[] | null
  steps: Record<string, unknown>[]
}

export interface PlanCheck {
  changes: PlanChange[]
  concerns: string[]
}

export interface PlanChange {
  step: number
  kind: string
  name: string
  action: 'add' | 'change' | 'none' | 'do'
  fields?: { name: string; from: string; to: string }[]
}

export interface Plan {
  id: number
  spec: PlanSpec
  summary: string
  state: 'proposed' | 'applied' | 'rejected' | 'failed'
  by: string
  thread_id?: number
  run_id?: number
  question_id?: number
  results: { step: number; kind: string; name: string; action: string; error?: string; id?: string }[] | null
  decided_by?: string
  created_at: string
  decided_at?: string
}

export interface ProjectFlow {
  name: string
  source: string
}

// Where a thread's flow is: the step at work, how often each ran, what each
// handed on.
export interface FlowRun {
  name: string
  source: string
  step: string
  ended?: string
  visits: Record<string, number>
  outputs: Record<string, { summary: string; outcome: string; round: number; by: string }>
}

// One step of a thread as it went: who did what, to whom, when.
export interface ThreadEvent {
  id: number
  thread_id: number
  run_id?: number
  at: string
  kind: 'thread.state' | 'message' | 'run.queued' | 'run.assigned' | 'run.started' | 'run.ended' | 'tool' | 'turn' | 'flow.step' | 'flow.ended' | 'plan'
  actor: string
  actor_kind: 'agent' | 'human' | 'system'
  // Whom it was for: a persona, or '' for the thread.
  target?: string
  summary: string
  data?: Record<string, unknown>
}

// How a project's work goes: its threads by state and what its runs used.
export interface Overview {
  project_id: number
  threads: Partial<Record<ThreadState, number>>
  runs: number
  active_runs: number
  total: Spent
  week: Spent
  by_persona: (Spent & { persona: string })[]
  last_activity: string | null
  latest: Thread | null
  // What goes on, what waits for a person first.
  now: { thread_id: number; persona: string; question: boolean; text: string; since: string }[]
  // The threads opened each of the last days, today the last.
  days: { date: string; threads: number }[]
}

export interface Spent {
  threads: number
  runs: number
  input_tokens: number
  output_tokens: number
  cached_tokens: number
  cost: number
  currency: string
}

export interface Persona {
  name: string
  display_name: string
  // The Slack emoji it has without a face.
  icon: string
  // Its picture, one of faces or the hash of an uploaded one; none shows
  // the emoji.
  face: string
  description: string
  // A company agent works in rooms, any other in projects.
  company: boolean
  agent: string
  model: string
  effort: string
  updated_at?: string
}

// SlackApp is a persona's own app in Slack; bot_user is empty until it is
// installed.
export interface SlackApp {
  persona: string
  app_id: string
  bot_user: string
  name: string
  face: string
}

// Placeholder is what a text may hold to be filled in at a run.
export type PlaceholderOf = 'me' | 'project' | 'personas' | 'projects' | 'rooms' | 'mcp'
export interface Placeholder {
  key: string
  // The key as people read it: a name in it, not a number.
  shown: string
  of: PlaceholderOf
  // Which of its kind it is of, what that is called, and what of it this
  // says.
  id: string
  name: string
  label: string
  value: string
  // Whether its value is one thing here; whom a text is for is known only
  // at a run.
  known: boolean
}

// AgentText is something uniflow itself tells agents, which the person may
// change.
export interface AgentText {
  key: string
  title: string
  // When an agent gets it.
  about: string
  fields: { name: string; about: string; required: boolean }[] | null
  default: string
  text: string
  // Null while it is as uniflow brings it.
  changed_at: string | null
  tokens: number
}
export interface AgentTool {
  name: string
  description: string
  args: { name: string; about: string; optional: boolean }[]
}

export interface Metrics {
  cpu_percent: number
  mem_used_bytes: number
  mem_total_bytes: number
  disk_used_bytes: number
  disk_total_bytes: number
}

export interface WorkerSettings {
  runner: 'unibox' | 'demo'
  slots: number
  mcp_listen: string
  mcp_public_url: string
  heartbeat_seconds: number
  demo_step_millis: number
}

// What a worker found on its machine for runs.
export interface Machine {
  unibox: string
  envs: MachineEnv[] | null
  problems: string[] | null
  tokens: Record<string, string> | null
}

export interface MachineEnv {
  name: string
  kit: string
  agents: string[] | null
  sandbox: string
  running: boolean
  secrets: MachineSecret[] | null
  sign_ins: SignInState[] | null
  offers?: AgentOffers[]
}

// What an agent of an env's sandbox lets a run choose, and which it takes
// when none is chosen.
export interface AgentOffers {
  agent: string
  model?: string
  models?: Offer[]
  effort?: string
  efforts?: Offer[]
  error?: string
  asked_at?: string
}

export interface Offer {
  value: string
  name?: string
}

// A token an env's sandboxes need, and whether the machine keeps it.
export interface MachineSecret {
  service: string
  stored: boolean
  optional: boolean
  scope: string
  hint: string
  page: string
}

export interface SignInState {
  agent: string
  state: 'signed_in' | 'signed_out' | 'unknown'
  token?: string
  checked_at?: string
}

// What a worker's machine lacks for runs.
export interface Gap {
  kind: 'machine' | 'sandbox' | 'token' | 'token_failed' | 'sign_in' | 'unchecked'
  env?: string
  subject?: string
  text: string
}

// A token handed out to the workers; its value is never sent back.
export interface Token {
  service: string
  env: string
  version: string
  updated_at: string
  workers: { worker_id: string; state: 'kept' | 'sending' | 'failed' | 'offline'; error?: string }[]
}

export interface SignIn {
  id: string
  worker_id: string
  env: string
  agent: string
  output: string
  done: boolean
  signed_in: boolean
  error?: string
  started_at: string
}

export interface WorkerStatus {
  online: boolean
  version: string
  metrics: Metrics
  machine: Machine
  running: number[] | null
  last_seen: string
}

export interface Worker {
  id: string
  hostname: string
  approved: boolean
  settings: WorkerSettings
  registered_at: string
  status: WorkerStatus
  gaps: Gap[] | null
}

export interface Settings {
  slack: { enabled: boolean; app_token_set: boolean; bot_token_set: boolean; user_token_set: boolean }
  kroki_url: string
  // Where the internet reaches the uploaded faces, for Slack.
  public_url: string
}

export interface SettingsChange {
  slack: { enabled: boolean; app_token: string; bot_token: string; user_token: string }
  kroki_url: string
  public_url: string
}

export interface ThreadDetail {
  thread: Thread
  project: Project
  messages: Message[] | null
  questions: Question[] | null
  runs: Run[] | null
  flow: FlowRun | null
}

// Skills and documents, and who works with them.
export type KnowledgeKind = 'skill' | 'doc'

// A repository they are read from. update is a later commit that changes
// its skills, waiting for the person; error is why the last check failed.
export interface Source {
  id: number
  kind: KnowledgeKind
  // The one project that sees it, 0 for every project.
  project_id: number
  url: string
  ref: string
  dir: string
  // What texts mention a folder of documents by, and when to read it; a
  // source of skills has neither.
  name: string
  description: string
  commit: string
  update: string
  skipped: string[] | null
  checked_at: string
  error: string
}

export interface Item {
  id: number
  kind: KnowledgeKind
  // 0 when written in uniflow.
  source_id: number
  project_id: number
  path: string
  name: string
  description: string
  size: number
  // What a document leads to: files of its repository, or mentions.
  links: string[] | null
  updated_at: string
}

export interface ItemDetail extends Item {
  files: { path: string; text: string; size: number; executable: boolean }[]
}

export interface Registry {
  sources: Source[] | null
  items: Item[] | null
}

// What an update does to a skill, with the lines of its files that differ.
export interface KnowledgeChange {
  path: string
  name: string
  how: 'added' | 'changed' | 'removed'
  files: { path: string; how: 'added' | 'changed' | 'removed'; diff: string[] | null }[] | null
}

// What a run got, where its agent finds it.
export interface Given {
  version_id: number
  kind: KnowledgeKind
  name: string
  description: string
  path: string
  commit: string
}

// What a repository has to choose a folder of documents of, and the links
// that lead out of each.
export interface Look {
  url: string
  ref: string
  dir: string
  folders: { dir: string; docs: number; out: { from: string; to: string }[]; out_count: number }[]
  // Too large to say where its links lead.
  unread: boolean
}

// How uniflow signs in to an MCP server: a token in a header, or in the
// person's browser.
export type MCPAuth = 'none' | 'header' | 'oauth'

export interface MCPServer {
  id: number
  // The one project that sees it, 0 for every project.
  project_id: number
  name: string
  url: string
  auth: MCPAuth
  header: string
  // A token is set, or uniflow is signed in.
  has_secret: boolean
  tools: MCPTool[]
  checked_at: string
  error: string
}

// A tool and what the person said to it. Agents get it while allowed, the
// hash of what the person saw, is still its hash.
export interface MCPTool {
  name: string
  title: string
  description: string
  input_schema: unknown
  read_only: boolean
  hash: string
  allowed: string
  // The description that was allowed.
  was: string
  // The person has seen it, and allowed it or not.
  decided: boolean
}

export interface MCPRegistry {
  servers: MCPServer[] | null
}

export type MCPServerChange = Pick<MCPServer, 'project_id' | 'name' | 'url' | 'auth' | 'header'> & { secret: string }

// A server in the public registry. prefix goes before the token in header.
export interface MCPFound {
  name: string
  title: string
  description: string
  website: string
  url: string
  header: string
  prefix: string
}

// A server a run got; server_id is 0 once it is gone.
export interface MCPGiven {
  server_id: number
  name: string
  tools: string[] | null
}

export interface LiveEvent {
  kind: string
  thread_id?: number
  worker_id?: string
  id?: number
}

// Blocks are what personas are told and given (ADR 0028).
export type BlockKind = 'text' | 'group' | 'skill' | 'doc' | 'mcp'
export interface Block {
  id: number
  kind: BlockKind
  // The one project that may use it, 0 for the company.
  project_id: number
  // A text's or a group's; that of what a skill, a document or a server
  // gives otherwise.
  name: string
  text: string
  // A group's, in order.
  blocks: number[] | null
  heading: boolean
  library: boolean
  item_id: number
  source_id: number
  server_id: number
  // The only tools of the server it gives, null for all allowed.
  tools: string[] | null
  updated_at?: string
}
// Where a list is: the company's with neither, a persona's, a project's,
// or a persona's in a project.
export interface Level {
  persona: string
  project_id: number
}
export interface BlockList extends Level {
  blocks: number[]
}
export interface Override extends Level {
  block_id: number
  off: boolean
  replacement: number
}
export interface Layout {
  blocks: Block[] | null
  lists: BlockList[] | null
  overrides: Override[] | null
}
// A change, at once; a new block has an id below 0.
export interface BlockChange {
  blocks?: Block[]
  lists?: BlockList[]
  overrides?: Override[]
  delete?: number[]
}
// A block as a persona gets it.
export interface BlockNode {
  block_id: number
  // The one it gives, another where a level replaces it.
  block: Block
  level: Level
  rank: number
  path: string[]
  off_at: Level | null
  replaced_at: Level | null
  repeated: boolean
  under: boolean
  blocks: BlockNode[] | null
}
export interface BlockTree {
  levels: (Level & { nodes: BlockNode[] })[]
}

// PersonaPreview is all a run of a persona in a project would be given now,
// or, without one of them, what a level's blocks give.
export interface PersonaPreview {
  persona: Persona
  lead: boolean
  // The project's default flow, whose steps add what they are to do.
  flow: string
  tree: BlockTree
  // The prompt, part after part.
  parts: PromptPart[]
  knowledge: KnowledgeChoice[]
  mcp: MCPChoice[]
  links: MissingLink[]
  // About what it all takes, the tools of the MCP servers with it.
  tokens: number
  mcp_tokens: number
  // What the last run of its agent and model said of its context, null
  // when none did.
  measured: { thread_id: number; persona: string; at: string; start: number; size: number; own: number } | null
}
// A mention or a link that leads to what a persona does not get: from a
// text (block), or from a document (from) a block gives.
export interface MissingLink {
  block: number
  from: string
  text: string
  // The item it leads to and its folder, or the folder alone.
  item_id: number
  source_id: number
  kind: KnowledgeKind
  name: string
  folder: string
  // It leads to nothing uniflow has.
  gone: boolean
}
// A persona in a project, with what it gets there.
export interface BlockAgent {
  project_id: number
  persona: string
  blocks: number[]
  items: number[]
  servers: number[]
  links: MissingLink[]
}
export type PartKind = 'block' | 'skills' | 'docs' | 'mcp' | 'asked' | 'thread' | 'work' | 'team' | 'company' | 'step'
export interface PromptPart {
  kind: PartKind
  // The text of uniflow's it was made with, '' for a block.
  said: string
  block?: BlockNode
  text: string
  tokens: number
}
export interface KnowledgeChoice extends Given {
  item_id: number
  source_id: number
  // The blocks that give it, the narrowest first.
  blocks: number[]
  // The folder it is given with, 0 when given alone.
  folder: number
  // The item of its name it gets and not this one, 0 when it gets this.
  instead_of: number
  prompt: string
  // At the start, and what reading it adds.
  tokens: number
  on_use: number
}
export interface MCPChoice extends MCPGiven {
  blocks: number[]
  allowed: number
  // Why it does not get it, '' when it does.
  left_out: string
  tokens: number
  by_tool: Record<string, number>
}

// Approver is someone who may apply plans from Slack.
export interface Approver {
  slack_user: string
  name: string
}
export interface Approvers {
  approvers: Approver[]
  // Those in Slack who could be named.
  people: Approver[]
  problem?: string
}

// What Slack says of a project's channel; without a name it is one
// uniflow does not see.
export interface SlackChannel {
  id: string
  name: string
  about: string
  private: boolean
  people: number
  member: boolean
  // The workspace's ID, and the channel's page.
  team: string
  url: string
}
