package slack_test

import (
	"slices"
	"strings"
	"testing"
)

func TestAFoundChannelTheAppIsNotInIsJoined(t *testing.T) {
	f := newFixture(t)
	for name, id := range map[string]string{"inside": "CIN", "outside": "COUT"} {
		got, ok, err := f.slack.FindChannel(f.ctx, name)
		f.must(err)
		if !ok || got != id {
			t.Fatalf("#%s is %q, %v", name, got, ok)
		}
	}
	if !slices.Equal(f.api.joined, []string{"COUT"}) {
		t.Fatalf("joined %v", f.api.joined)
	}
	f.api.noJoin = true
	if _, _, err := f.slack.FindChannel(f.ctx, "outside"); err == nil || !strings.Contains(err.Error(), "/invite @uniflow") {
		t.Fatalf("it says %v", err)
	}
}
