package protocol

// Tool names an agent can call. Every tool also takes job_token, which the
// worker checks and strips before forwarding the call.
const (
	ToolUpdateStatus  = "update_status"
	ToolAskHuman      = "ask_human"
	ToolReadMessages  = "read_messages"
	ToolRenderDiagram = "render_and_post_diagram"
	ToolFinish        = "finish"
	ToolDelegate      = "delegate"
	ToolSendMessage   = "send_message"
	// The control project's tools: uniflow's configuration, planned.
	ToolUniflowState = "uniflow_state"
	ToolCheckPlan    = "check_plan"
	ToolProposePlan  = "propose_plan"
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

type DelegateArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	To       string `json:"to" jsonschema:"the persona of your team to hand the work to, by its name"`
	Brief    string `json:"brief" jsonschema:"what they are to do, understandable on its own: the goal, what you know, where to work, what to hand back"`
}

type SendMessageArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	To       string `json:"to" jsonschema:"the persona working on the task to write to, by its name, or lead"`
	Text     string `json:"text" jsonschema:"the message"`
}

type StateArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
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
