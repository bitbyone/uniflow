package protocol

// Tool names an agent can call. Every tool also takes job_token, which the
// worker checks and strips before forwarding the call.
const (
	ToolUpdateStatus  = "update_status"
	ToolAskHuman      = "ask_human"
	ToolReadMessages  = "read_messages"
	ToolRenderDiagram = "render_and_post_diagram"
	ToolFinish        = "finish"
)

type UpdateStatusArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Text     string `json:"text" jsonschema:"one short line saying what you are doing now"`
}

type AskHumanArgs struct {
	JobToken string   `json:"job_token" jsonschema:"the job token from your instructions"`
	Question string   `json:"question" jsonschema:"the question for the person, understandable on its own"`
	Options  []string `json:"options,omitempty" jsonschema:"suggested answers shown as buttons; the person may also reply in their own words"`
}

type ReadMessagesArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
}

type RenderDiagramArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Mermaid  string `json:"mermaid" jsonschema:"Mermaid source of the diagram"`
	Title    string `json:"title" jsonschema:"short caption of the diagram"`
}

type FinishArgs struct {
	JobToken string `json:"job_token" jsonschema:"the job token from your instructions"`
	Summary  string `json:"summary" jsonschema:"what you did and what the person should know, a few lines with links (PR) where there are some"`
}
