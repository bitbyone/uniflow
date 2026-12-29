package protocol

// Tool names an agent can call. Every tool also takes job_token, which the
// worker checks and strips before forwarding the call.
const (
	ToolUpdateStatus  = "update_status"
	ToolAskHuman      = "ask_human"
	ToolReadMessages  = "read_messages"
	ToolRenderDiagram = "render_and_post_diagram"
	ToolPostImage     = "post_image"
	ToolOpenFile      = "open_attachment"
	ToolFinish        = "finish"
	ToolDelegate      = "delegate"
	ToolSendMessage   = "send_message"
	// The company agents' tools: uniflow seen whole, work handed to its
	// projects, its configuration planned.
	ToolUniflowState  = "uniflow_state"
	ToolListThreads   = "list_threads"
	ToolReadThread    = "read_thread"
	ToolReadKnowledge = "read_knowledge"
	ToolStartThread   = "start_thread"
	ToolCheckPlan     = "check_plan"
	ToolProposePlan   = "propose_plan"
)

type UpdateStatusArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Text     string `json:"text" jsonschema:"one short line saying what you are doing now"`
}

type AskHumanArgs struct {
	JobToken string   `json:"job_token" jsonschema:"the job token from your instructions"`
	Question string   `json:"question" jsonschema:"the question for the person, understandable on its own"`
	Options  []string `json:"options,omitempty" jsonschema:"suggested answers shown as buttons; the person may also reply in their own words"`
	Choices  []Choice `json:"choices,omitempty" jsonschema:"suggested answers that need explaining, each shown as a card with its detail and a button; use them instead of options when the person needs to weigh the answers"`
}

// Choice is a suggested answer with what the person should know of it.
type Choice struct {
	Label  string `json:"label" jsonschema:"the answer, a few words"`
	Detail string `json:"detail" jsonschema:"what choosing it means: trade-offs, consequences, links; a few short lines"`
}

type ReadMessagesArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
}

type RenderDiagramArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Mermaid  string `json:"mermaid" jsonschema:"Mermaid source of the diagram"`
	Title    string `json:"title" jsonschema:"short caption of the diagram"`
}

type PostImageArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Path     string `json:"path" jsonschema:"absolute path of the file where you work: a PNG, JPEG, GIF or WebP of at most 10 MB"`
	Caption  string `json:"caption" jsonschema:"what the picture shows, a short line"`
}

// PostedImage is what a worker makes of PostImageArgs: the control plane
// does not reach the sandbox, so the file comes along.
type PostedImage struct {
	Path    string `json:"path"`
	Caption string `json:"caption"`
	Data    []byte `json:"data"`
}

type OpenFileArgs struct {
	JobToken   string `json:"job_token" jsonschema:"the job token from your instructions"`
	Attachment int64  `json:"attachment" jsonschema:"its number, as the thread shows it: [attachment 12: page.png, …]"`
}

// OpenedFile is what a worker makes of OpenFileArgs once it has put the
// file where the agent works.
type OpenedFile struct {
	Attachment int64  `json:"attachment"`
	Path       string `json:"path"`
}

// MaxImage is how large a picture may be, and MaxFrame a message that
// carries one between a worker and the control plane, in base64.
const (
	MaxImage = 10 << 20
	MaxFrame = 16 << 20
)

type DelegateArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	To       string `json:"to" jsonschema:"the persona of your team to hand the work to, by its name"`
	Brief    string `json:"brief" jsonschema:"what they are to do, understandable on its own: the goal, what you know, where to work, what to hand back"`
}

type SendMessageArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	To       string `json:"to" jsonschema:"the persona at work in the thread to write to, by its name, or lead"`
	Text     string `json:"text" jsonschema:"the message"`
}

type StateArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
}

type ListThreadsArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Project  string `json:"project,omitempty" jsonschema:"a project or room by its name; all of them without it"`
	Active   bool   `json:"active,omitempty" jsonschema:"only those not ended yet"`
}

type ReadThreadArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Thread   int64  `json:"thread" jsonschema:"the thread's number"`
}

type ReadKnowledgeArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Item     int64  `json:"item,omitempty" jsonschema:"the number of a skill or document, to read it; without it, a list of all"`
}

type StartThreadArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Project  string `json:"project" jsonschema:"the project that is to do it, by its name"`
	Text     string `json:"text" jsonschema:"what is to be done, understandable on its own: the goal, what you know, when it is done; its first line is the thread's title; the team can open an attachment of your thread when you give its number"`
	Lead     string `json:"lead,omitempty" jsonschema:"the persona of the project's team to lead it; else the project's lead"`
	Flow     string `json:"flow,omitempty" jsonschema:"the project's flow to run, or free for none; else the project's default"`
}

type PlanArgs struct {
	JobToken string         `json:"job_token" jsonschema:"the job token from your instructions"`
	Plan     map[string]any `json:"plan" jsonschema:"a uniflow.plan/v1 spec: kind, summary, concerns and steps, as your instructions describe"`
}

type FinishArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Summary  string `json:"summary" jsonschema:"what you did and what the person should know, a few lines with links (PR) where there are some"`
	Outcome  string `json:"outcome,omitempty" jsonschema:"how your step ended, one of the outcomes your instructions name, when they name some"`
}
