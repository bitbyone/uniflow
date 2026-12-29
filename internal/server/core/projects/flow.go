package projects

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// A flow is how a project's thread goes, step by step, when the person sets
// it rather than leaving it to the lead (ADR 0019). It is kept as the
// YAML the person writes, and read into a FlowDef to run.

// Flow is a project's flow as the person wrote it.
type Flow struct {
	Name   string `json:"name" yaml:"name"`
	Source string `json:"source" yaml:"source"`
}

// FlowDef is a flow read.
type FlowDef struct {
	Name        string           `yaml:"name" json:"name"`
	Description string           `yaml:"description" json:"description"`
	Start       string           `yaml:"start" json:"start"`
	Steps       map[string]*Step `yaml:"steps" json:"steps"`
}

// Step is one step of a flow: a persona's work, the person's answer, or a
// persona leading freely, as the lead does without a flow.
type Step struct {
	// Persona does the step; with Free, it leads it and may hand work to
	// the team.
	Persona string `yaml:"persona,omitempty" json:"persona,omitempty"`
	Free    bool   `yaml:"free,omitempty" json:"free,omitempty"`
	// Do is what the persona is to do: a Go template of .Thread, .Steps (each
	// step's .Summary and .Outcome) and .Round.
	Do string `yaml:"do,omitempty" json:"do,omitempty"`
	// Ask makes it the person's step: the question, and Options its answers.
	Ask     string   `yaml:"ask,omitempty" json:"ask,omitempty"`
	Options []string `yaml:"options,omitempty" json:"options,omitempty"`
	// Outcomes are what a persona's step may end with; On where each goes.
	Outcomes []string          `yaml:"outcomes,omitempty" json:"outcomes,omitempty"`
	On       map[string]string `yaml:"on,omitempty" json:"on,omitempty"`
	// Next is where it goes otherwise; done when not said.
	Next string `yaml:"next,omitempty" json:"next,omitempty"`
	// MaxVisits is how many times it may run in a thread, which bounds a
	// loop; OnMax where the thread goes then: a step, ask or fail.
	MaxVisits int    `yaml:"max_visits,omitempty" json:"max_visits,omitempty"`
	OnMax     string `yaml:"on_max,omitempty" json:"on_max,omitempty"`
	// Model and Effort override the persona's for the step.
	Model  string `yaml:"model,omitempty" json:"model,omitempty"`
	Effort string `yaml:"effort,omitempty" json:"effort,omitempty"`
}

// Where a flow can go besides its steps.
const (
	FlowDone = "done"
	FlowFail = "fail"
	FlowAsk  = "ask" // only on_max: the person decides how to go on
)

// Kind says what a step is.
func (s *Step) Kind() string {
	switch {
	case s.Ask != "":
		return "ask"
	case s.Free:
		return "free"
	}
	return "agent"
}

// Then is where a step goes on an outcome.
func (s *Step) Then(outcome string) string {
	if to, ok := s.On[outcome]; ok {
		return to
	}
	if s.Next != "" {
		return s.Next
	}
	return FlowDone
}

// Targets are the places a step can go.
func (s *Step) Targets() []string {
	var out []string
	for _, o := range s.sortedOn() {
		out = append(out, s.On[o])
	}
	if s.Next != "" || len(s.On) == 0 {
		out = append(out, s.Then(""))
	}
	if s.OnMax != "" && s.OnMax != FlowAsk {
		out = append(out, s.OnMax)
	}
	return out
}

func (s *Step) sortedOn() []string {
	keys := make([]string, 0, len(s.On))
	for k := range s.On {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ReadFlow reads a flow as it is, checking nothing: a thread runs the flow
// it started with, whatever its project's team is now.
func ReadFlow(source string) (*FlowDef, error) {
	var f FlowDef
	if err := yaml.Unmarshal([]byte(source), &f); err != nil {
		return nil, fmt.Errorf("%s", strings.TrimPrefix(err.Error(), "yaml: "))
	}
	return &f, nil
}

// ParseFlow reads a flow and checks it against the project's team: every
// error found, not the first.
func ParseFlow(source string, p Project) (*FlowDef, []string) {
	f, err := ReadFlow(source)
	if err != nil {
		return nil, []string{err.Error()}
	}
	c := flowCheck{f: f, p: p}
	if strings.TrimSpace(f.Name) == "" {
		c.bad("the flow needs a name")
	}
	if len(f.Steps) == 0 {
		c.bad("the flow has no steps")
		return f, c.errs
	}
	if _, ok := f.Steps[f.Start]; !ok {
		c.bad("start %q is no step of the flow", f.Start)
	}
	for _, name := range sortedSteps(f.Steps) {
		c.step(name, f.Steps[name])
	}
	return f, c.errs
}

// flowCheck gathers what is wrong with a flow.
type flowCheck struct {
	f    *FlowDef
	p    Project
	errs []string
}

func (c *flowCheck) bad(format string, a ...any) { c.errs = append(c.errs, fmt.Sprintf(format, a...)) }

// place checks that a step's way goes somewhere.
func (c *flowCheck) place(step, what, to string) {
	if _, ok := c.f.Steps[to]; !ok && to != FlowDone && to != FlowFail {
		c.bad("step %s: %s goes to %q, which is no step, done or fail", step, what, to)
	}
}

func (c *flowCheck) step(name string, s *Step) {
	if s == nil {
		c.bad("step %s is empty", name)
		return
	}
	if name == FlowDone || name == FlowFail || name == FlowAsk {
		c.bad("a step cannot be named %s", name)
	}
	if s.Kind() == "ask" {
		c.ask(name, s)
	} else {
		c.persona(name, s)
	}
	c.ways(name, s)
}

func (c *flowCheck) ask(name string, s *Step) {
	if s.Persona != "" || s.Do != "" {
		c.bad("step %s asks the person: it has no persona or do", name)
	}
	if len(s.Options) == 0 {
		c.bad("step %s asks the person, but offers no options", name)
	}
	for _, o := range s.sortedOn() {
		if !slices.Contains(s.Options, o) {
			c.bad("step %s: on %q is none of its options", name, o)
		}
	}
}

func (c *flowCheck) persona(name string, s *Step) {
	switch {
	case s.Persona == "":
		c.bad("step %s needs a persona", name)
	case !c.p.Member(s.Persona):
		c.bad("step %s: %s is not on the project's team (%s)", name, s.Persona, strings.Join(c.p.Members(), ", "))
	}
	if strings.TrimSpace(s.Do) == "" {
		c.bad("step %s needs do: what the persona is to do", name)
	}
	for _, o := range s.sortedOn() {
		if len(s.Outcomes) > 0 && !slices.Contains(s.Outcomes, o) {
			c.bad("step %s: on %q is none of its outcomes", name, o)
		}
	}
}

// ways checks where a step goes, and its loop.
func (c *flowCheck) ways(name string, s *Step) {
	for _, o := range s.sortedOn() {
		c.place(name, "on "+o, s.On[o])
	}
	if s.Next != "" {
		c.place(name, "next", s.Next)
	}
	if s.MaxVisits < 0 {
		c.bad("step %s: max_visits cannot be negative", name)
	}
	if s.OnMax == "" {
		return
	}
	if s.MaxVisits == 0 {
		c.bad("step %s: on_max needs max_visits", name)
	}
	if s.OnMax != FlowAsk {
		c.place(name, "on_max", s.OnMax)
	}
}

func sortedSteps(m map[string]*Step) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Flow is the project's flow of the name.
func (p Project) Flow(name string) (Flow, bool) {
	i := slices.IndexFunc(p.Flows, func(f Flow) bool { return f.Name == name })
	if i < 0 {
		return Flow{}, false
	}
	return p.Flows[i], true
}

// ExampleFlow is the flow a project starts with in the editor: a persona
// builds, another reviews until it approves, the person decides when the
// rounds run out.
const ExampleFlow = `name: build-review
description: The engineer builds, the reviewer reviews until it approves.
start: build
steps:
  build:
    persona: engineer
    do: |
      Do the thread on your branch, push it, and open a pull request.
      {{if .Steps.review}}The reviewer asked for changes: {{.Steps.review.Summary}}{{end}}
    next: review
  review:
    persona: reviewer
    do: Review the pull request of the thread's branch. Approve it, or say what to change.
    outcomes: [approved, changes]
    on:
      approved: done
      changes: build
    max_visits: 3
    on_max: ask
`
