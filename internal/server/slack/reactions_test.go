package slack_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
	"github.com/bitbyone/uniflow/internal/server/slack"
)

func (f *fixture) says(text, ts, thread string) {
	f.t.Helper()
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: text, TS: ts, ThreadTS: thread}))
}

// changed is the thread's change reaching Slack.
func (f *fixture) changed(id int64) {
	f.t.Helper()
	f.must(f.slack.Sync(f.ctx, core.LiveEvent{Kind: core.LiveThreadUpdated, ThreadID: id}))
}

func (f *fixture) shows(ts, want string) {
	f.t.Helper()
	if got := strings.Join(f.api.reactions[ts], " "); got != want {
		f.t.Fatalf("%s shows %q, want %q", ts, got, want)
	}
}

func (f *fixture) finish(run int64) {
	f.t.Helper()
	// It does not finish with messages unread.
	_, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "r", RunID: run, Tool: protocol.ToolReadMessages, Args: json.RawMessage(`{}`)})
	f.must(err)
	_, err = f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "f", RunID: run, Tool: protocol.ToolFinish, Args: json.RawMessage(`{"summary":"There."}`)})
	f.must(err)
}

func TestHowAThreadStandsIsAReactionAndNoMessage(t *testing.T) {
	f := newFixture(t)
	f.says("Go", "100.1", "")
	thread, _ := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
	f.changed(thread.ID)
	f.shows("100.1", "eyes")

	run := f.startRun(thread.ID)
	f.changed(thread.ID)
	f.shows("100.1", "gear")

	f.finish(run)
	f.changed(thread.ID)
	f.shows("100.1", "white_check_mark")
	if len(f.api.posts) != 0 {
		t.Fatalf("posted %v", f.api.posts)
	}
}

func TestTheWorkspacesOwnEmojiMovesWhileAnAgentWorks(t *testing.T) {
	f := newFixture(t)
	f.api.moving = true
	f.says("Go", "100.1", "")
	thread, _ := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
	run := f.startRun(thread.ID)
	f.changed(thread.ID)
	f.shows("100.1", "uniflow-working")

	f.finish(run)
	f.changed(thread.ID)
	f.shows("100.1", "white_check_mark")
}

func TestAReplyShowsHowItIsTakenAndTheOneBeforeIsLeft(t *testing.T) {
	f := newFixture(t)
	f.says("Go", "100.1", "")
	thread, _ := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
	run := f.startRun(thread.ID)
	f.says("And tests", "100.2", "100.1")
	f.changed(thread.ID)
	f.shows("100.2", "gear")
	f.says("And docs", "100.3", "100.1")
	f.changed(thread.ID)
	f.shows("100.1", "gear")
	f.shows("100.2", "")
	f.shows("100.3", "gear")

	f.finish(run)
	f.changed(thread.ID)
	f.shows("100.3", "white_check_mark")

	// What is done stays so when the thread goes on.
	f.says("One more", "100.4", "100.1")
	f.changed(thread.ID)
	f.shows("100.1", "eyes")
	f.shows("100.3", "white_check_mark")
	f.shows("100.4", "eyes")
}

func TestReactionsFromBeforeARestartAreReplaced(t *testing.T) {
	f := newFixture(t)
	f.says("Go", "100.1", "")
	thread, _ := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
	f.api.reactions["100.1"] = []string{"gear"}
	f.must(f.d.Threads.LinkSlackStatus(f.ctx, thread.ID, "90.1"))

	f.changed(thread.ID)

	f.shows("100.1", "eyes")
	// So is the status message there was once.
	if strings.Join(f.api.deleted, " ") != "90.1" {
		t.Fatalf("deleted %v", f.api.deleted)
	}
}

func TestACrossEndsTheThreadWithoutAWord(t *testing.T) {
	for _, on := range []string{"100.1", "100.2"} {
		f := newFixture(t)
		f.says("Go", "100.1", "")
		thread, _ := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
		f.startRun(thread.ID)
		f.says("And tests", "100.2", "100.1")
		f.changed(thread.ID)

		f.must(f.slack.HandleReaction(f.ctx, "C1", on, "x", "U1"))
		f.syncAll(thread.ID)
		f.changed(thread.ID)

		if got, _ := f.d.Threads.Get(f.ctx, thread.ID); got.State != threads.StateDone {
			t.Fatalf("a cross on %s: %s", on, got.State)
		}
		f.shows("100.1", "")
		f.shows("100.2", "")
		if len(f.api.posts) != 0 {
			t.Fatalf("posted %v", f.api.posts)
		}
		// A message opens it again.
		f.says("Go on", "100.3", "100.1")
		f.changed(thread.ID)
		f.shows("100.3", "eyes")
	}
}

func TestOtherReactionsEndNothing(t *testing.T) {
	f := newFixture(t)
	f.says("Go", "100.1", "")
	thread, _ := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
	said, err := f.d.Threads.Say(f.ctx, thread.ID, threads.Author{Kind: threads.AuthorAgent, Name: "engineer", DisplayName: "Engineer"}, "Red or blue?", nil)
	f.must(err)
	f.must(f.d.Threads.LinkSlackMessage(f.ctx, said.ID, "100.2"))

	for _, r := range [][2]string{{"100.1", "thumbsup"}, {"100.2", "x"}, {"7.7", "x"}} {
		f.must(f.slack.HandleReaction(f.ctx, "C1", r[0], r[1], "U1"))
	}

	if got, _ := f.d.Threads.Get(f.ctx, thread.ID); got.State != threads.StateQueued {
		t.Fatalf("state %s", got.State)
	}
}

func TestWhatPeopleBeganInARoomIsLeftAlone(t *testing.T) {
	f := newFixture(t)
	f.room()
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U1", Text: "<@UBOT> what do you think?", TS: "50.3", ThreadTS: "50.1"}))
	thread, err := f.d.Threads.BySlack(f.ctx, "CR", "50.1")
	f.must(err)

	f.changed(thread.ID)

	f.shows("50.1", "")
	f.shows("50.3", "eyes")
}

func TestWhyAThreadFailedIsSaid(t *testing.T) {
	f := newFixture(t)
	f.says("Go", "100.1", "")
	thread, _ := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
	f.must(f.d.Threads.Fail(f.ctx, thread.ID, "No sandbox."))
	f.syncAll(thread.ID)
	f.changed(thread.ID)

	f.shows("100.1", "warning")
	f.api.find(t, "No sandbox.")
}
