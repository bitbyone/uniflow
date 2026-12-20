package bridge

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/machine"
	"github.com/bitbyone/uniflow/internal/worker/signin"
)

// Setting the machine up from the control plane: the tokens it hands out,
// kept in the machine's keychain by unibox, and the agents' sign-ins, run
// in the sandboxes for the person in the web UI.

// TokenKeeper keeps the tokens the control plane hands out; unibox by
// default. env is an env of the machine, for a token of every env's.
type TokenKeeper interface {
	KeepToken(ctx context.Context, t protocol.Token, env, value string) error
	DropToken(ctx context.Context, t protocol.Token, env string) error
}

// recheckEvery is how often a running sandbox's sign-ins are looked at
// again; one not running is looked at only when the person asks, as that
// starts it.
const recheckEvery = 30 * time.Minute

// tokensFile is where a worker remembers which version of each token it
// keeps: no value, so the control plane knows what to send again.
const tokensFile = "tokens.json"

// OfferAsker asks an agent in a sandbox what it offers a run.
type OfferAsker interface {
	Ask(ctx context.Context, sandbox, agent string) (protocol.AgentOffers, error)
}

// askEvery is how often a running sandbox's agents are asked again what
// they offer, which changes only as the agents do; the person asks at
// once with a check.
const askEvery = 6 * time.Hour

// offersFile is where a worker remembers what its agents offer, and
// signInsFile whether they were signed in when last checked, so that a
// stopped sandbox's are known after the worker starts again.
const (
	offersFile  = "offers.json"
	signInsFile = "sign-ins.json"
)

// loadKept reads what the worker remembers of its agents.
func (b *Bridge) loadKept() {
	b.offers = map[string]map[string]protocol.AgentOffers{}
	b.load(offersFile, &b.offers)
	b.signIns = map[string]map[string]protocol.SignIn{}
	b.load(signInsFile, &b.signIns)
}

func (b *Bridge) saveOffers() error { return b.save(offersFile, b.offers) }

// load reads what the worker remembers in a file of its own.
func (b *Bridge) load(name string, v any) {
	data, err := os.ReadFile(filepath.Join(b.dir, name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		b.log.Warn("read "+name, "err", err)
	}
	_ = json.Unmarshal(data, v)
}

func (b *Bridge) save(name string, v any) error {
	data, _ := json.MarshalIndent(v, "", "  ")
	if err := os.MkdirAll(b.dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(b.dir, name), data, 0o600)
}

func (b *Bridge) loadTokens() {
	data, err := os.ReadFile(filepath.Join(b.dir, tokensFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		b.log.Warn("tokens kept", "err", err)
	}
	b.tokens = map[string]string{}
	_ = json.Unmarshal(data, &b.tokens)
}

func (b *Bridge) saveTokens() error {
	data, _ := json.MarshalIndent(b.tokens, "", "  ")
	if err := os.MkdirAll(b.dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(b.dir, tokensFile), data, 0o600)
}

// withSetup is the machine as found, with the tokens kept and each env's
// agents' sign-ins as last looked at.
func (b *Bridge) withSetup(m protocol.Machine) protocol.Machine {
	b.setupMu.Lock()
	defer b.setupMu.Unlock()
	m.Tokens = maps.Clone(b.tokens)
	m.Envs = slices.Clone(m.Envs)
	for i, e := range m.Envs {
		if e.Sandbox == "" {
			continue
		}
		e.SignIns = []protocol.SignIn{}
		for _, a := range e.Agents {
			s := protocol.SignIn{Agent: a, State: protocol.SignInUnknown}
			switch how := signin.Agents[a]; {
			case how.Token != "":
				s.Token, s.State = how.Token, protocol.SignedOut
				if slices.ContainsFunc(e.Secrets, func(x protocol.Secret) bool { return x.Service == how.Token && x.Stored }) {
					s.State = protocol.SignedIn
				}
			case how.Status != "":
				if seen, ok := b.signIns[e.Name][a]; ok {
					s = seen
				}
			}
			e.SignIns = append(e.SignIns, s)
		}
		e.Offers = []protocol.AgentOffers{}
		for _, a := range e.Agents {
			if o, ok := b.offers[e.Name][a]; ok {
				e.Offers = append(e.Offers, o)
			}
		}
		m.Envs[i] = e
	}
	return m
}

// recheck looks at the sign-ins of the running sandboxes not looked at
// lately.
func (b *Bridge) recheck(ctx context.Context, m protocol.Machine) {
	for _, e := range m.Envs {
		if !e.Running {
			continue
		}
		b.setupMu.Lock()
		stale := b.checkedAt[e.Name].IsZero() || time.Since(b.checkedAt[e.Name]) > recheckEvery
		if stale {
			b.checkedAt[e.Name] = time.Now()
		}
		b.setupMu.Unlock()
		if stale {
			go b.checkSignIns(ctx, e.Name, false)
		}
	}
}

// checkSignIns looks at whether an env's agents are signed in, which
// starts its sandbox, and reports the machine at once when told.
func (b *Bridge) checkSignIns(ctx context.Context, env string, report bool) {
	e, ok := b.env(ctx, env)
	if !ok || e.Sandbox == "" {
		b.log.Warn("sign-ins of an env with no sandbox", "env", env)
		return
	}
	got, err := b.SignIns.Check(ctx, e.Sandbox, e.Agents)
	if err != nil {
		b.log.Warn("check sign-ins", "env", env, "err", err)
		return
	}
	now := time.Now()
	b.setupMu.Lock()
	if b.signIns[env] == nil {
		b.signIns[env] = map[string]protocol.SignIn{}
	}
	for a, in := range got {
		s := protocol.SignIn{Agent: a, State: protocol.SignedOut, CheckedAt: now}
		if in {
			s.State = protocol.SignedIn
		}
		b.signIns[env][a] = s
	}
	b.checkedAt[env] = now
	if err := b.save(signInsFile, b.signIns); err != nil {
		b.log.Warn("keep sign-ins", "err", err)
	}
	b.setupMu.Unlock()
	b.askOffers(ctx, e, report)
	if report {
		b.reportMachine(ctx)
	}
}

// askOffers asks an env's agents what they offer a run, when the person
// asks or when they were not asked lately.
func (b *Bridge) askOffers(ctx context.Context, e protocol.Env, now bool) {
	for _, a := range e.Agents {
		b.setupMu.Lock()
		last := b.offers[e.Name][a].AskedAt
		b.setupMu.Unlock()
		if !now && !last.IsZero() && time.Since(last) < askEvery {
			continue
		}
		o, err := b.Offers.Ask(ctx, e.Sandbox, a)
		if err != nil {
			b.log.Warn("ask what an agent offers", "env", e.Name, "agent", a, "err", err)
			o = protocol.AgentOffers{Agent: a, Error: err.Error()}
		}
		o.AskedAt = time.Now()
		b.setupMu.Lock()
		if b.offers[e.Name] == nil {
			b.offers[e.Name] = map[string]protocol.AgentOffers{}
		}
		// What an agent offered before stays known when it cannot be
		// asked now.
		if prev, ok := b.offers[e.Name][a]; ok && err != nil && prev.Models != nil {
			o.Model, o.Models, o.Effort, o.Efforts = prev.Model, prev.Models, prev.Effort, prev.Efforts
		}
		b.offers[e.Name][a] = o
		if err := b.saveOffers(); err != nil {
			b.log.Warn("keep offers", "err", err)
		}
		b.setupMu.Unlock()
	}
}

// env is one of the machine's envs as last found.
func (b *Bridge) env(ctx context.Context, name string) (protocol.Env, bool) {
	m := b.machine(ctx, false)
	i := slices.IndexFunc(m.Envs, func(e protocol.Env) bool { return e.Name == name })
	if i < 0 {
		return protocol.Env{}, false
	}
	return m.Envs[i], true
}

// reportMachine looks at the machine again and sends it, so that what
// just changed shows in the web UI without waiting for a heartbeat.
func (b *Bridge) reportMachine(ctx context.Context) {
	hb := protocol.Heartbeat{RunningRuns: b.runIDs(), Machine: b.machine(ctx, true)}
	b.sendLater(protocol.TypeHeartbeat, hb)
}

// keepToken keeps or drops a token as the control plane says, one at a
// time, and tells it how that went.
func (b *Bridge) keepToken(ctx context.Context, t protocol.Token, version, value string, drop bool) {
	b.tokenMu.Lock()
	defer b.tokenMu.Unlock()
	res := protocol.TokenKept{Token: t, Version: version}
	err := b.applyToken(ctx, t, value, drop)
	if err != nil {
		res.Error = err.Error()
		b.log.Warn("token", "service", t.Service, "env", cmp.Or(t.Env, "every env"), "drop", drop, "err", err)
	} else {
		b.setupMu.Lock()
		if drop {
			delete(b.tokens, t.Key())
		} else {
			b.tokens[t.Key()] = version
		}
		err = b.saveTokens()
		b.setupMu.Unlock()
		if err != nil {
			res.Error = err.Error()
		}
		b.log.Info("token", "service", t.Service, "env", cmp.Or(t.Env, "every env"), "drop", drop)
	}
	if drop && res.Error == "" {
		res.Version = ""
	}
	b.sendLater(protocol.TypeTokenKept, res)
	b.reportMachine(ctx)
}

func (b *Bridge) applyToken(ctx context.Context, t protocol.Token, value string, drop bool) error {
	env := t.Env
	if env == "" {
		// unibox names an env for every command; a token of every env's
		// is kept the same whichever it is.
		m := b.machine(ctx, false)
		i := slices.IndexFunc(m.Envs, func(e protocol.Env) bool { return e.Kit != "" })
		if i < 0 && len(m.Envs) > 0 {
			i = 0
		}
		if i < 0 {
			return fmt.Errorf("this machine has no unibox env to keep the token for")
		}
		env = m.Envs[i].Name
	} else if _, ok := b.env(ctx, env); !ok {
		return fmt.Errorf("this machine has no unibox env %s", env)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if drop {
		return b.Tokens.DropToken(ctx, t, env)
	}
	return b.Tokens.KeepToken(ctx, t, env, value)
}

// startSignIn runs an agent's sign-in, passing what it prints to the
// control plane until it ends, then looks at whether it signed in.
func (b *Bridge) startSignIn(ctx context.Context, v protocol.StartSignIn) {
	end := func(err error, in bool) {
		res := protocol.SignInEnded{ID: v.ID, SignedIn: in}
		if err != nil {
			res.Error = err.Error()
		}
		b.sendLater(protocol.TypeSignInEnded, res)
	}
	e, ok := b.env(ctx, v.Env)
	if !ok || e.Sandbox == "" {
		end(fmt.Errorf("env %s has no sandbox on this machine yet: create one with unibox sandbox create -e %s", v.Env, v.Env), false)
		return
	}
	s, err := b.SignIns.Start(ctx, e.Sandbox, v.Agent)
	if err != nil {
		end(err, false)
		return
	}
	b.setupMu.Lock()
	b.sessions[v.ID] = s
	b.setupMu.Unlock()
	defer func() {
		b.setupMu.Lock()
		delete(b.sessions, v.ID)
		b.setupMu.Unlock()
	}()
	b.log.Info("sign-in started", "env", v.Env, "agent", v.Agent)
	var batch strings.Builder
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	flush := func() {
		if batch.Len() > 0 {
			b.sendLater(protocol.TypeSignInOut, protocol.SignInOutput{ID: v.ID, Text: batch.String()})
			batch.Reset()
		}
	}
	for out := s.Output(); out != nil; {
		select {
		case text, ok := <-out:
			if !ok {
				out = nil
				continue
			}
			batch.WriteString(text)
		case <-t.C:
			flush()
		}
	}
	flush()
	err = s.Err()
	b.checkSignIns(ctx, v.Env, true)
	in := false
	if m, ok := b.env(ctx, v.Env); ok {
		in = slices.ContainsFunc(m.SignIns, func(x protocol.SignIn) bool { return x.Agent == v.Agent && x.State == protocol.SignedIn })
	}
	if in {
		err = nil // a sign-in that ended its own way, having signed in
	}
	b.log.Info("sign-in ended", "env", v.Env, "agent", v.Agent, "signed_in", in, "err", err)
	end(err, in)
}

// handleSetup takes the control plane's messages about setting the
// machine up; ok is false for any other.
func (b *Bridge) handleSetup(ctx context.Context, env protocol.Envelope) (ok bool, err error) {
	switch env.Type {
	case protocol.TypeKeepToken:
		var v protocol.KeepToken
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return true, err
		}
		go b.keepToken(context.WithoutCancel(ctx), v.Token, v.Version, v.Value, false)
	case protocol.TypeDropToken:
		var v protocol.DropToken
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return true, err
		}
		go b.keepToken(context.WithoutCancel(ctx), v.Token, "", "", true)
	case protocol.TypeCheckSignIns:
		var v protocol.CheckSignIns
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return true, err
		}
		go b.checkSignIns(context.WithoutCancel(ctx), v.Env, true)
	case protocol.TypeStartSignIn:
		var v protocol.StartSignIn
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return true, err
		}
		go b.startSignIn(context.WithoutCancel(ctx), v)
	case protocol.TypeSignInInput:
		var v protocol.SignInInput
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return true, err
		}
		s := b.signInSession(v.ID)
		if s == nil {
			return true, fmt.Errorf("sign-in %s is not going on here", v.ID)
		}
		return true, s.Type(v.Text)
	case protocol.TypeStopSignIn:
		var v protocol.StopSignIn
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return true, err
		}
		if s := b.signInSession(v.ID); s != nil {
			s.Stop()
		}
	default:
		return false, nil
	}
	return true, nil
}

func (b *Bridge) signInSession(id string) *signin.Session {
	b.setupMu.Lock()
	defer b.setupMu.Unlock()
	return b.sessions[id]
}

var _ TokenKeeper = machine.Finder{}
