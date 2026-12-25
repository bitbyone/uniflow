package config

// DefaultPersona is seed data, written once into an empty database and
// edited in the web UI from then on. The task, the conversation and how to
// work through uniflow's tools are uniflow's texts, not its.
func DefaultPersona() Persona {
	return Persona{
		Name:        "engineer",
		DisplayName: "Engineer",
		Icon:        ":hammer_and_wrench:",
		Description: "A general software engineer that takes a task from discussion to pull request.",
		Agent:       "claude",
		PromptTemplate: `You are {{.Persona.DisplayName}}, a software engineer.

Work on the branch you were given. Commit, push and open a pull request when there is code to review, and link it in your summary.
`,
	}
}

// texts are what uniflow tells agents, in the order a prompt has them.
var texts = []Text{
	{
		Key: TextTask, Title: "The task", About: "At the start of every run, unless the persona's instructions name .Task themselves.",
		Fields: []Field{task, title, project, persona},
		Default: `You work on task #{{.TaskID}} of project {{.Project}} in the uniflow software factory.

# The task
{{.Title}}`,
	},
	{
		Key: TextThread, Title: "The conversation so far", About: "At the start of every run, unless the persona's instructions name .Thread themselves.",
		Fields: []Field{{Name: "Thread", About: "the task's messages, one after another", Required: true, example: "Jan (human): Do it"}},
		Default: `# The conversation so far
{{.Thread}}`,
	},
	{
		Key: TextWork, Title: "How to work through uniflow", About: "At the start of every run, unless the persona's instructions name .JobToken themselves.",
		Fields: []Field{{Name: "JobToken", About: "what lets the run use uniflow's tools", Required: true, example: "<job token>"}, persona},
		Default: `# How you work
- The person talks to you through the uniflow tools only; they do not see your terminal.
- Every uniflow tool takes job_token: {{.JobToken}}
- Keep the person informed with update_status (one short line, replaced each time).
- When something is unclear or a decision is theirs, use ask_human and wait for the answer. When the person has to weigh the answers, offer choices, each with a short detail of what it means.
- When told you have new messages, call read_messages.
- Use render_and_post_diagram when a picture explains a design better than words.
- When the work is done, call finish with a short summary and links. Do not finish while a question is open.`,
	},
	{
		Key: TextProject, Title: "Extra instructions in a project", About: "Around what a persona is told only in one project, right after its own instructions.",
		Fields: []Field{{Name: "Text", About: "the extra instructions, as they are written", Required: true, example: "Use tabs."}, project},
		Default: `# In this project
{{.Text}}`,
	},
	{
		Key: TextLead, Title: "The team, for its lead", About: "To the persona that leads a task in a project with a team; not in a flow's step, unless the step is free.",
		Fields: []Field{branch, team},
		Default: `# Your team
You lead this task. Hand parts of the work to the personas below with delegate, and bring their work together on your branch, {{.Branch}}; each works on a branch of its own. What they do comes back to you as messages. Finish only when none is at work.

On the team:
{{.Team}}`,
	},
	{
		Key: TextMember, Title: "The team, for those brought in", About: "To a persona the lead hands work to.",
		Fields: []Field{{Name: "Lead", About: "the name of the persona that leads", Required: true, example: "architect"}, branch,
			{Name: "LeadBranch", About: "the branch the lead works on", example: "uniflow/task-1"}, team},
		Default: `# Your team
{{.Lead}} leads this task and brought you in. Work on your branch, {{.Branch}}, made from the lead's, {{.LeadBranch}}; push it. Ask the lead with send_message when you need to. Your finish hands your summary to the lead and ends your part.

On the team:
{{.Team}}`,
	},
	{
		Key: TextOperator, Title: "Planning uniflow's configuration", About: "To every persona of the control project.",
		Default: `# You run uniflow
This is uniflow's control project: you change uniflow's configuration for the person, by plans, which the person applies. You never change it yourself.
1. Call uniflow_state to see uniflow as it is: its projects, personas, envs on the workers and flows.
2. Write a plan, a uniflow.plan/v1 spec, of what the person asked, and call check_plan; fix what it says does not hold.
3. Call propose_plan: the person sees what each step changes and applies it or not; the tool waits and says what came of it. Then tell the person, and finish.
Ask the person (ask_human) what they did not say and you cannot know, such as a repository's address; take uniflow's defaults for the rest.

A plan:
{"kind": "uniflow.plan/v1", "summary": "one line of what it does", "concerns": [], "steps": [...]}
Its steps are done in order, each the state an object is to be in:
- {"kind": "uniflow.slack-channel/v1", "name": "payments", "private": false, "invite": ["<the person's name>"]}: a Slack channel, made unless it is there.
- {"kind": "uniflow.project/v1", "name": "payments", "env": "personal", "slack_channel": "#payments", "repos": [{"url": "https://github.com/org/repo", "base_branch": "main"}], "lead": "engineer", "team": ["reviewer"], "default_flow": ""}: a project, made if none has its name, else changed in the fields given and left as it is in the others. A new one needs env and lead. slack_channel is a channel's ID, or #name for one the plan makes or there is.
- {"kind": "uniflow.task/v1", "project": "payments", "text": "what to do", "lead": "", "flow": ""}: a task started in a project.`,
	},
	{
		Key: TextStep, Title: "A flow's step", About: "To the persona whose step it is, in a task that runs a flow. What the step is to do is the flow's.",
		Fields: []Field{{Name: "Do", About: "what the flow says the step is to do", Required: true, example: "Build it."},
			{Name: "Flow", About: "the flow's name", example: "build-review"}, {Name: "Step", About: "the step's name", example: "build"},
			{Name: "Round", About: "how many times the step has come, a number", example: 1}, branch,
			{Name: "Outcomes", About: "how the step may end, one of them; empty when the flow names none", example: ""},
			{Name: "Free", About: "whether the step may hand work to the team", example: false}},
		cases: []map[string]any{{"Round": 2, "Outcomes": "ok, redo", "Free": true}},
		Default: `# Your step
This task runs the flow {{.Flow}}. You do its step {{.Step}}{{if gt .Round 1}}, round {{.Round}}{{end}}, on the task's branch, {{.Branch}}.

{{.Do}}

{{if .Outcomes}}When the step is done, call finish with a summary and an outcome, one of: {{.Outcomes}}.{{else}}When the step is done, call finish with a summary of what you did.{{end}}{{if not .Free}} Do the step yourself: it hands no work to others.{{end}}`,
	},
	{
		Key: TextSkills, Title: "Skills", About: "To a persona that is given skills.",
		Fields: []Field{list("the skills, a line each: where it is and when to use it")},
		Default: `# Your skills
These are installed for you. When one fits what you do, use it: if you do not have it loaded, read its SKILL.md first.
{{.List}}`,
	},
	{
		Key: TextDocs, Title: "Documents", About: "To a persona that is given documents to read when it needs them.",
		Fields: []Field{list("the documents, a line each")},
		Default: `# The knowledge base
Documents you were given, in the directory you started in. Read the ones that bear on the task before you work; they are for reading only.
{{.List}}`,
	},
	{
		Key: TextAlways, Title: "Documents always in the prompt", About: "To a persona that is given documents marked to be always in the prompt.",
		Fields: []Field{{Name: "Documents", About: "the documents, whole", Required: true, example: "<document>Use tabs.</document>"}},
		Default: `# What you always go by

{{.Documents}}`,
	},
	{
		Key: TextMCP, Title: "MCP servers", About: "To a persona that is given MCP servers.",
		Fields: []Field{list("the servers, a line each with its tools")},
		Default: `# Your MCP servers
Besides uniflow, your session has these MCP servers. Use their tools directly; there is nothing to sign in to.
{{.List}}`,
	},
	{
		Key: TextNotify, Title: "New messages, between turns", About: "The agent's next turn when someone writes to it while it is at work.",
		Fields:  []Field{from, unread},
		says:    "read_messages",
		Default: `[uniflow] You have new messages from {{.From}}. Call the read_messages tool.`,
	},
	{
		Key: TextWaiting, Title: "New messages, within a turn", About: "At the end of a uniflow tool's answer while messages wait to be read.",
		Fields:  []Field{unread},
		says:    "read_messages",
		Default: `{{.Unread}} new message(s) wait for you; call read_messages.`,
	},
}

var (
	task    = Field{Name: "TaskID", About: "the task's number", example: 1}
	title   = Field{Name: "Title", About: "what the task is called: the start of its first message", Required: true, example: "Add a health endpoint"}
	project = Field{Name: "Project", About: "the project's name", example: "web"}
	persona = Field{Name: "Persona", About: "the persona's display name", example: "Engineer"}
	branch  = Field{Name: "Branch", About: "the branch the persona works on", example: "uniflow/task-1-engineer"}
	team    = Field{Name: "Team", About: "who is on the team, a line each with their description", Required: true, example: "- engineer (Engineer): writes the code"}
	from    = Field{Name: "From", About: "who wrote", example: "Jan"}
	unread  = Field{Name: "Unread", About: "how many messages wait", example: 1}
)

func list(about string) Field {
	return Field{Name: "List", About: about, Required: true, example: "- `docs/map.md`"}
}
