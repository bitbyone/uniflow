package protocol

import (
	"reflect"
	"strings"
)

// Tool is one of uniflow's tools as agents are told of it. The worker
// serves them so, and the web UI shows the same.
type Tool struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Args        []ToolArg `json:"args"`
}

type ToolArg struct {
	Name     string `json:"name"`
	About    string `json:"about"`
	Optional bool   `json:"optional"`
}

// Tools are all of uniflow's.
var Tools = []Tool{
	{ToolUpdateStatus, "Replace the one-line status the person sees for this thread. Use it often for progress.",
		argsOf[UpdateStatusArgs]()},
	{ToolAskHuman, "Ask the person a question and wait for the answer. Offer options when there are clear choices, or choices with a detail each when the person has to weigh them.",
		argsOf[AskHumanArgs]()},
	{ToolReadMessages, "Read the person's new messages in the thread. Call it whenever you are told there are new messages.",
		argsOf[ReadMessagesArgs]()},
	{ToolRenderDiagram, "Render a Mermaid diagram and post it to the thread.",
		argsOf[RenderDiagramArgs]()},
	{ToolPostImage, "Post a picture from a file to the thread: a screenshot, a chart, a mock-up. The person sees no file you only name.",
		argsOf[PostImageArgs]()},
	{ToolOpenFile, "Get a file sent to the thread, such as a screenshot or a document, shown there as [attachment 12: page.png, …]. Says where you find it; then read it as any file, pictures too.",
		argsOf[OpenFileArgs]()},
	{ToolFinish, "Say your work is done, with a short summary and links. Ends your session. The lead's ends the thread; another persona's summary goes to the lead.",
		argsOf[FinishArgs]()},
	{ToolDelegate, "Lead only: hand work to a persona of your team, who starts on it in this thread, or give one at work more to do. Their result comes back to you as a message.",
		argsOf[DelegateArgs]()},
	{ToolSendMessage, "Write to another persona at work in this thread, or to the lead. They read it with read_messages.",
		argsOf[SendMessageArgs]()},
	{ToolUniflowState, "In a room only: uniflow's configuration as it is, as a plan, and the personas, envs and flows there are to plan with.",
		argsOf[StateArgs]()},
	{ToolListThreads, "In a room only: what the projects work on: the latest threads of all of them or of one, a line each with its state.",
		argsOf[ListThreadsArgs]()},
	{ToolReadThread, "In a room only: a thread of any project, with its messages.",
		argsOf[ReadThreadArgs]()},
	{ToolReadKnowledge, "In a room only: the skills and documents there are, or one of them whole.",
		argsOf[ReadKnowledgeArgs]()},
	{ToolStartThread, "In a room only: start a thread in a project, whose team does what you ask in it. How it ends is told in your own thread.",
		argsOf[StartThreadArgs]()},
	{ToolCheckPlan, "In a room only: check a uniflow.plan/v1 against uniflow as it is, doing nothing; says what each step would change and what does not hold.",
		argsOf[PlanArgs]()},
	{ToolProposePlan, "In a room only: put a plan that holds to the person, who applies it or not; waits for their answer, and says what applying it did.",
		argsOf[PlanArgs]()},
}

// ToolNamed is uniflow's tool of a name, a zero one when it has none.
func ToolNamed(name string) Tool {
	for _, t := range Tools {
		if t.Name == name {
			return t
		}
	}
	return Tool{}
}

func argsOf[T any]() []ToolArg {
	var out []ToolArg
	for _, f := range reflect.VisibleFields(reflect.TypeFor[T]()) {
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		out = append(out, ToolArg{Name: name, About: f.Tag.Get("jsonschema"), Optional: strings.Contains(opts, "omitempty")})
	}
	return out
}
