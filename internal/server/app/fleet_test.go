package app_test

import (
	"errors"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// Workers as the person manages them in the web UI.

func TestAWorkerRunsNothingUntilApproved(t *testing.T) {
	f := newFixture(t)
	f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: "box", Secret: secret}))
	f.must(f.d.Runs.WorkerHello(f.ctx, hello("box")))

	f.open("Anything")

	if len(f.gw.starts) != 0 || len(f.gw.configured) != 0 {
		t.Fatalf("a pending worker got runs %v or settings %v", f.gw.starts, f.gw.configured)
	}
}

func TestApprovingAConnectedWorkerSendsItSettingsAndWork(t *testing.T) {
	f := newFixture(t)
	f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: "box", Secret: secret}))
	f.must(f.d.Runs.WorkerHello(f.ctx, hello("box")))
	thread := f.open("Anything")

	f.must(f.d.Fleet.Approve(f.ctx, "box"))
	f.dispatch()

	if got := f.gw.configured["box"]; got.Runner != protocol.RunnerUnibox || got.Slots != 2 {
		t.Fatalf("settings sent %+v, want the defaults", got)
	}
	if f.gw.lastStart(t).ThreadID != thread.ID {
		t.Fatal("the waiting thread did not go to the approved worker")
	}
}

func TestChangedSettingsReachTheWorkerAtOnce(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	set := fleet.DefaultSettings()
	set.Runner, set.Slots = protocol.RunnerDemo, 4

	f.must(f.d.Fleet.Configure(f.ctx, "box", set))

	if got := f.gw.configured["box"]; got.Runner != protocol.RunnerDemo || got.Slots != 4 {
		t.Fatalf("settings sent %+v", got)
	}
}

func TestSettingsThatCannotWorkAreRefused(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	set := fleet.DefaultSettings()
	set.Runner = "docker"

	err := f.d.Fleet.Configure(f.ctx, "box", set)

	if !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("err = %v, want invalid", err)
	}
}

func TestAWorkerProvesItselfWithItsSecret(t *testing.T) {
	f := newFixture(t)
	f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: "box", Secret: secret}))

	_, wrong := f.d.Runs.AuthenticateWorker(f.ctx, "box", "an-other-secret-an-other-secret-xx")
	approved, right := f.d.Runs.AuthenticateWorker(f.ctx, "box", secret)

	if wrong == nil || right != nil || approved {
		t.Fatalf("wrong=%v right=%v approved=%v", wrong, right, approved)
	}
}

func TestAnApprovedWorkerCannotBeTakenOverByRegisteringAgain(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)

	err := f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: "box", Secret: "an-other-secret-an-other-secret-xx"})

	if !errors.Is(err, core.ErrConflict) {
		t.Fatalf("err = %v, want conflict", err)
	}
}

func TestARemovedWorkerTakesNoMoreWork(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)

	f.must(f.d.Fleet.Remove(f.ctx, "box"))
	thread := f.open("Anything")

	f.expectState(thread.ID, threads.StateQueued)
	if len(f.gw.starts) != 0 {
		t.Fatalf("started %v", f.gw.starts)
	}
}

func TestThePublicAddressIsHTTPS(t *testing.T) {
	f := newFixture(t)
	_, err := f.d.Config.ChangeSettings(f.ctx, config.SettingsChange{PublicURL: "http://box:8080"})
	if !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("got %v", err)
	}
	got, err := f.d.Config.ChangeSettings(f.ctx, config.SettingsChange{PublicURL: " https://box.ts.net:8443/ "})
	f.must(err)
	if got.PublicURL != "https://box.ts.net:8443" {
		t.Fatalf("got %q", got.PublicURL)
	}
}

func TestSlackTokensStayWhenTheFormLeavesThemEmpty(t *testing.T) {
	f := newFixture(t)
	var c config.SettingsChange
	c.Slack.Enabled, c.Slack.AppToken, c.Slack.BotToken = true, "xapp-1", "xoxb-1"
	_, err := f.d.Config.ChangeSettings(f.ctx, c)
	f.must(err)

	c.Slack.AppToken, c.Slack.BotToken, c.KrokiURL = "", "", "http://kroki:8000/"
	got, err := f.d.Config.ChangeSettings(f.ctx, c)
	f.must(err)

	if got.Slack.AppToken != "xapp-1" || got.Slack.BotToken != "xoxb-1" || got.KrokiURL != "http://kroki:8000" {
		t.Fatalf("settings %+v", got)
	}
	if v := got.View(); !v.Slack.AppTokenSet || !v.Slack.BotTokenSet {
		t.Fatalf("view %+v", v)
	}
}

func TestARunGoesToAMachineWhoseEnvHasUniflowsKit(t *testing.T) {
	f := newFixture(t)
	connect := func(id string, m protocol.Machine) {
		f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: id, Secret: secret}))
		f.must(f.d.Fleet.Approve(f.ctx, id))
		f.must(f.d.Runs.WorkerHello(f.ctx, protocol.Hello{WorkerID: id, Machine: m}))
	}
	connect("no-kit", protocol.Machine{Unibox: "0.30.0", Envs: []protocol.Env{{Name: "dev"}}})
	connect("no-unibox", protocol.Machine{Envs: []protocol.Env{{Name: "dev", Kit: "docker.io/bitbyone/uniflow-kit:0.1.0"}}})
	connect("other-env", protocol.Machine{Unibox: "0.30.0", Envs: []protocol.Env{{Name: "prod", Kit: "docker.io/bitbyone/uniflow-kit:0.1.0"}}})

	f.open("Anything")

	if len(f.gw.starts) != 0 {
		t.Fatalf("a run went to %v", f.gw.starts)
	}

	connect("box", hello("box").Machine)
	f.dispatch()

	if f.gw.lastStart(t).Env != "dev" || len(f.gw.starts) != 1 {
		t.Fatalf("starts %v, want one on box", f.gw.starts)
	}
}

func TestTheDemoRunnerNeedsNoEnv(t *testing.T) {
	f := newFixture(t)
	f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: "laptop", Secret: secret}))
	f.must(f.d.Fleet.Approve(f.ctx, "laptop"))
	set := fleet.DefaultSettings()
	set.Runner = protocol.RunnerDemo
	f.must(f.d.Fleet.Configure(f.ctx, "laptop", set))
	f.must(f.d.Runs.WorkerHello(f.ctx, protocol.Hello{WorkerID: "laptop"}))

	f.open("Anything")

	if len(f.gw.starts) != 1 {
		t.Fatalf("starts %v, want the demo worker's", f.gw.starts)
	}
}
