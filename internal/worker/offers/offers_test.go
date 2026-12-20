package offers

import (
	"reflect"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/acp"
)

func TestAnAgentOffersTheModelsAndEffortsItsSessionLetsBeChosen(t *testing.T) {
	options := []acp.ConfigOption{
		{ID: "mode", CurrentValue: "default", Options: []acp.ConfigValue{{Value: "default"}, {Value: "plan"}}},
		{ID: "model", CurrentValue: "opus", Options: []acp.ConfigValue{
			{Value: "default", Name: "Default (recommended)"},
			{Name: "Claude", Options: []acp.ConfigValue{{Value: "opus", Name: "Opus 5.5"}, {Value: "sonnet", Name: "Sonnet 5.5"}}},
		}},
		// Antigravity's name for the effort.
		{ID: "thought_level", CurrentValue: "high", Options: []acp.ConfigValue{{Value: "low", Name: "Low"}, {Value: "high", Name: "High"}}},
	}

	got := Of("agy", options)

	want := protocol.AgentOffers{Agent: "agy",
		Model: "opus", Models: []protocol.Offer{{Value: "opus", Name: "Opus 5.5"}, {Value: "sonnet", Name: "Sonnet 5.5"}},
		Effort: "high", Efforts: []protocol.Offer{{Value: "low", Name: "Low"}, {Value: "high", Name: "High"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestAValueNamedAsItselfHasNoName(t *testing.T) {
	got := Of("copilot", []acp.ConfigOption{{ID: "reasoning_effort", CurrentValue: "medium",
		Options: []acp.ConfigValue{{Value: "low", Name: "low"}, {Value: "medium"}}}})

	if want := []protocol.Offer{{Value: "low"}, {Value: "medium"}}; !reflect.DeepEqual(got.Efforts, want) {
		t.Fatalf("efforts %+v", got.Efforts)
	}
}
