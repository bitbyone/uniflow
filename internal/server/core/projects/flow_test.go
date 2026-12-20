package projects

import (
	"strings"
	"testing"
)

var team = Project{Persona: "engineer", Team: []string{"reviewer"}}

func TestTheExampleFlowReads(t *testing.T) {
	f, errs := ParseFlow(ExampleFlow, team)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	review := f.Steps["review"]
	if f.Start != "build" || review.Then("approved") != FlowDone || review.Then("changes") != "build" || f.Steps["build"].Then("") != "review" {
		t.Fatalf("%+v", f)
	}
}

func TestAFlowSaysAllThatIsWrongWithIt(t *testing.T) {
	_, errs := ParseFlow(`name: x
start: nowhere
steps:
  build:
    persona: tester
    next: review
  check:
    ask: Merge it?
    on: {maybe: done}
  loop:
    persona: engineer
    do: go
    on_max: fail
`, team)
	got := strings.Join(errs, "\n")
	for _, want := range []string{
		`start "nowhere" is no step`,
		"step build: tester is not on the project's team",
		"step build needs do",
		`step build: next goes to "review", which is no step`,
		"step check asks the person, but offers no options",
		`step check: on "maybe" is none of its options`,
		"step loop: on_max needs max_visits",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}
