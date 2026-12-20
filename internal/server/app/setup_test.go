package app_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
)

// Setting the workers' machines up from the web UI: the tokens handed out
// to them, and the agents' sign-ins.

var github = protocol.Token{Service: "github", Env: "dev"}

// report is a heartbeat of a worker's machine as hello says it, keeping
// the tokens given.
func (f *fixture) report(id string, tokens map[string]string) {
	f.t.Helper()
	m := hello(id).Machine
	m.Tokens = tokens
	f.must(f.d.Runs.WorkerHeartbeat(f.ctx, id, protocol.Heartbeat{Machine: m}))
}

func (f *fixture) tokenAt(t protocol.Token, worker string) fleet.TokenAt {
	f.t.Helper()
	views, err := f.d.Fleet.Tokens(f.ctx)
	f.must(err)
	for _, v := range views {
		if v.Key() != t.Key() {
			continue
		}
		for _, at := range v.Workers {
			if at.WorkerID == worker {
				return at
			}
		}
	}
	f.t.Fatalf("no %s for %s", t.Key(), worker)
	return fleet.TokenAt{}
}

func TestATokenGoesOnceToEveryWorkerWithItsEnv(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: "prod", Secret: secret}))
	f.must(f.d.Fleet.Approve(f.ctx, "prod"))
	f.must(f.d.Runs.WorkerHello(f.ctx, protocol.Hello{WorkerID: "prod", Machine: protocol.Machine{Unibox: "0.30.0", Envs: []protocol.Env{{Name: "prod"}}}}))

	f.must(f.d.Fleet.SetToken(f.ctx, github, " ghp_secret \n"))
	f.report("box", nil) // a heartbeat before the worker kept it

	if !slices.Equal(f.gw.keptBy, []string{"box"}) || f.gw.keeps[0].Value != "ghp_secret" {
		t.Fatalf("kept by %v: %+v", f.gw.keptBy, f.gw.keeps)
	}
	if at := f.tokenAt(github, "box"); at.State != fleet.TokenSending {
		t.Fatalf("%+v", at)
	}

	f.must(f.d.Fleet.TokenKept(f.ctx, "box", protocol.TokenKept{Token: github, Version: f.gw.keeps[0].Version}))
	f.report("box", map[string]string{github.Key(): f.gw.keeps[0].Version})

	if at := f.tokenAt(github, "box"); at.State != fleet.TokenKept || len(f.gw.keeps) != 1 {
		t.Fatalf("%+v, sent %d times", at, len(f.gw.keeps))
	}

	f.must(f.d.Fleet.SetToken(f.ctx, github, "ghp_rotated"))

	if len(f.gw.keeps) != 2 || f.gw.keeps[1].Value != "ghp_rotated" || f.gw.keeps[1].Version == f.gw.keeps[0].Version {
		t.Fatalf("a new value was not sent: %+v", f.gw.keeps)
	}
}

func TestAWorkerThatConnectsGetsTheTokensItLacks(t *testing.T) {
	f := newFixture(t)
	f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: "box", Secret: secret}))
	f.must(f.d.Fleet.Approve(f.ctx, "box"))
	f.must(f.d.Fleet.SetToken(f.ctx, protocol.Token{Service: "copilot"}, "github_pat_1"))

	f.must(f.d.Runs.WorkerHello(f.ctx, hello("box")))

	if len(f.gw.keeps) != 1 || f.gw.keeps[0].Service != "copilot" || f.gw.keeps[0].Env != "" {
		t.Fatalf("%+v", f.gw.keeps)
	}
}

func TestATokenRemovedIsForgottenByTheWorkersThatKeepIt(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	f.must(f.d.Fleet.SetToken(f.ctx, github, "ghp_secret"))
	f.report("box", map[string]string{github.Key(): f.gw.keeps[0].Version})

	f.must(f.d.Fleet.RemoveToken(f.ctx, github))

	if len(f.gw.drops) != 1 || f.gw.drops[0].Token != github {
		t.Fatalf("%+v", f.gw.drops)
	}
	f.report("box", map[string]string{})
	if views, _ := f.d.Fleet.Tokens(f.ctx); len(views) != 0 || len(f.gw.drops) != 1 {
		t.Fatalf("%+v, dropped %d times", views, len(f.gw.drops))
	}
}

func TestATokenAWorkerCouldNotKeepWaitsForANewValue(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	f.must(f.d.Fleet.SetToken(f.ctx, github, "ghp_secret"))

	f.must(f.d.Fleet.TokenKept(f.ctx, "box", protocol.TokenKept{Token: github, Version: f.gw.keeps[0].Version, Error: "the keychain is locked"}))
	f.report("box", nil)

	if at := f.tokenAt(github, "box"); at.State != fleet.TokenFailed || len(f.gw.keeps) != 1 {
		t.Fatalf("%+v, sent %d times", at, len(f.gw.keeps))
	}
	if !hasGap(f, "box", fleet.GapTokenFailed, "github") {
		t.Fatal("the failure is not told")
	}
	f.must(f.d.Runs.WorkerHello(f.ctx, hello("box")))
	if len(f.gw.keeps) != 2 {
		t.Fatal("a worker connecting again is not sent it again")
	}
}

func TestATokensValueIsNeverShown(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	f.must(f.d.Fleet.SetToken(f.ctx, github, "ghp_secret"))

	views, err := f.d.Fleet.Tokens(f.ctx)
	f.must(err)
	b, _ := json.Marshal(views)

	if strings.Contains(string(b), "ghp_secret") {
		t.Fatalf("%s", b)
	}
}

func TestATokenThatCannotBeKeptIsRefused(t *testing.T) {
	f := newFixture(t)
	for _, c := range []struct {
		t     protocol.Token
		value string
	}{
		{protocol.Token{Service: "GitHub"}, "x"},
		{github, " "},
		{github, "two\nlines"},
	} {
		if err := f.d.Fleet.SetToken(f.ctx, c.t, c.value); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%+v %q: %v", c.t, c.value, err)
		}
	}
}

func hasGap(f *fixture, worker, kind, subject string) bool {
	f.t.Helper()
	ws, err := f.d.Fleet.Survey(f.ctx)
	f.must(err)
	for _, w := range ws {
		if w.ID == worker && slices.ContainsFunc(w.Gaps, func(g fleet.Gap) bool { return g.Kind == kind && g.Subject == subject }) {
			return true
		}
	}
	return false
}

func TestWhatAWorkersMachineLacksIsSaid(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	m := hello("box").Machine
	m.Envs = append(m.Envs, protocol.Env{Name: "plain"}, protocol.Env{Name: "fresh", Kit: "../kits/uniflow"})
	m.Envs[0].Sandbox, m.Envs[0].Agents = "dev", []string{"agy", "claude", "copilot"}
	m.Envs[0].Secrets = []protocol.Secret{{Service: "copilot"}, {Service: "github", Stored: true}, {Service: "npm", Optional: true}}
	m.Envs[0].SignIns = []protocol.SignIn{
		{Agent: "agy", State: protocol.SignedOut},
		{Agent: "claude", State: protocol.SignInUnknown},
		{Agent: "copilot", State: protocol.SignedOut, Token: "copilot"},
	}
	f.must(f.d.Runs.WorkerHeartbeat(f.ctx, "box", protocol.Heartbeat{Machine: m}))

	ws, err := f.d.Fleet.Survey(f.ctx)
	f.must(err)
	var got []string
	for _, g := range ws[0].Gaps {
		got = append(got, g.Kind+" "+g.Env+" "+g.Subject)
	}

	want := []string{"sandbox fresh ", "token dev copilot", "sign_in dev agy", "unchecked dev claude"}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestASignInPassesWhatItPrintsAndWhatThePersonTypes(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	m := hello("box").Machine
	m.Envs[0].Sandbox, m.Envs[0].Agents = "dev", []string{"agy"}
	f.must(f.d.Runs.WorkerHeartbeat(f.ctx, "box", protocol.Heartbeat{Machine: m}))

	if _, err := f.d.Fleet.StartSignIn(f.ctx, "box", "dev", "claude"); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("an agent the env lacks: %v", err)
	}
	in, err := f.d.Fleet.StartSignIn(f.ctx, "box", "dev", "agy")
	f.must(err)
	f.must(f.d.Fleet.SignInOutput(f.ctx, "box", protocol.SignInOutput{ID: in.ID, Text: "\x1b[1mOpen\x1b[0m https://accounts.google.com/x\r\nCode: "}))
	f.must(f.d.Fleet.TypeIntoSignIn(f.ctx, in.ID, "4/abc"))
	f.must(f.d.Fleet.SignInEnded(f.ctx, "box", protocol.SignInEnded{ID: in.ID, SignedIn: true}))

	got, err := f.d.Fleet.GetSignIn(f.ctx, in.ID)
	f.must(err)
	if got.Output != "Open https://accounts.google.com/x\nCode: " || !got.Done || !got.SignedIn {
		t.Fatalf("%+v", got)
	}
	if len(f.gw.signIns) != 1 || f.gw.signIns[0].Agent != "agy" || len(f.gw.inputs) != 1 || f.gw.inputs[0].Text != "4/abc" {
		t.Fatalf("%+v %+v", f.gw.signIns, f.gw.inputs)
	}
	if err := f.d.Fleet.TypeIntoSignIn(f.ctx, in.ID, "late"); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("typed into a sign-in that ended: %v", err)
	}
}

func TestASignInEndsWhenItsWorkerGoes(t *testing.T) {
	f := newFixture(t)
	f.worker("box", 1)
	m := hello("box").Machine
	m.Envs[0].Sandbox, m.Envs[0].Agents = "dev", []string{"agy"}
	f.must(f.d.Runs.WorkerHeartbeat(f.ctx, "box", protocol.Heartbeat{Machine: m}))
	in, err := f.d.Fleet.StartSignIn(f.ctx, "box", "dev", "agy")
	f.must(err)

	f.must(f.d.Runs.WorkerGone(f.ctx, "box"))

	if got, _ := f.d.Fleet.GetSignIn(f.ctx, in.ID); !got.Done || got.SignedIn || got.Error == "" {
		t.Fatalf("%+v", got)
	}
}
