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

func TestAChannelIsAskedAboutOnceAMinute(t *testing.T) {
	f := newFixture(t)
	for range 2 {
		c, err := f.slack.Channel(f.ctx, "CIN")
		f.must(err)
		if c.Name != "inside" || c.About != "What we plan" || c.People != 3 || !c.Member || c.Private || c.Team != "T1" || c.URL != "https://acme.slack.com/archives/CIN" {
			t.Fatalf("the channel is %+v", c)
		}
	}
	if f.api.infos != 1 {
		t.Fatalf("asked %d times", f.api.infos)
	}
}

func TestAChannelTheAppDoesNotSeeHasNoName(t *testing.T) {
	f := newFixture(t)
	c, err := f.slack.Channel(f.ctx, "CHIDDEN")
	f.must(err)
	if c.ID != "CHIDDEN" || c.Name != "" || c.Member {
		t.Fatalf("the channel is %+v", c)
	}
}
