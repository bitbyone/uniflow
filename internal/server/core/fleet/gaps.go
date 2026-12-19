package fleet

import (
	"fmt"
	"slices"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// Gap is something a worker's machine lacks for runs, for the person to
// set up: from the web UI where it can be, on the machine otherwise.
type Gap struct {
	Kind string `json:"kind"`
	Env  string `json:"env,omitempty"`
	// Subject is the token's service or the agent the gap is about.
	Subject string `json:"subject,omitempty"`
	Text    string `json:"text"`
}

// Kinds of gaps.
const (
	GapMachine     = "machine"      // on the machine: unibox, an env, the kit
	GapSandbox     = "sandbox"      // an env's sandbox is not made yet
	GapToken       = "token"        // a token the env needs is kept nowhere
	GapTokenFailed = "token_failed" // the worker could not keep a token handed to it
	GapSignIn      = "sign_in"      // an agent is not signed in
	GapUnchecked   = "unchecked"    // whether an agent is signed in is not known
)

// gaps says what a worker's machine lacks for runs in the envs that have
// uniflow's kit. A worker that runs the demo, or is offline, lacks
// nothing it could say.
func (s *Service) gaps(w Worker, tokens []Token) []Gap {
	out := []Gap{}
	m := w.Status.Machine
	if !w.Approved || !w.Status.Online || w.Settings.Runner == protocol.RunnerDemo {
		return out
	}
	for _, p := range m.Problems {
		out = append(out, Gap{Kind: GapMachine, Text: p})
	}
	for _, e := range m.Envs {
		if e.Kit == "" {
			continue
		}
		if e.Sandbox == "" {
			out = append(out, Gap{Kind: GapSandbox, Env: e.Name, Text: fmt.Sprintf("env %s has no sandbox yet: run unibox sandbox create -e %s on the machine", e.Name, e.Name)})
		}
		for _, sec := range e.Secrets {
			if sec.Stored || sec.Optional {
				continue
			}
			out = append(out, Gap{Kind: GapToken, Env: e.Name, Subject: sec.Service, Text: fmt.Sprintf("the %s token for env %s", sec.Service, e.Name)})
		}
		for _, in := range e.SignIns {
			switch {
			case in.Token != "":
				// Its token is a secret the env needs, told above.
			case in.State == protocol.SignedOut:
				out = append(out, Gap{Kind: GapSignIn, Env: e.Name, Subject: in.Agent, Text: fmt.Sprintf("%s is not signed in, in env %s", in.Agent, e.Name)})
			case in.State == protocol.SignInUnknown:
				out = append(out, Gap{Kind: GapUnchecked, Env: e.Name, Subject: in.Agent, Text: fmt.Sprintf("whether %s is signed in, in env %s, is not checked yet", in.Agent, e.Name)})
			}
		}
	}
	for _, t := range tokens {
		if at := s.tokenAt(w, t); w.wants(t.Token) && at.State == TokenFailed {
			out = append(out, Gap{Kind: GapTokenFailed, Env: t.Env, Subject: t.Service, Text: fmt.Sprintf("the %s token was not kept: %s", t.Service, at.Error)})
		}
	}
	slices.SortStableFunc(out, func(a, b Gap) int { return kindOrder(a.Kind) - kindOrder(b.Kind) })
	return out
}

func kindOrder(k string) int {
	return slices.Index([]string{GapMachine, GapSandbox, GapTokenFailed, GapToken, GapSignIn, GapUnchecked}, k)
}
