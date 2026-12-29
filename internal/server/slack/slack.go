// Package slack mirrors threads to Slack: a project is a channel, a
// thread is one there. Messages and button clicks come in as the same calls the web
// UI makes; the thread, the status message and questions go out.
package slack

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/slack-go/slack"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// API is the part of Slack's Web API the adapter uses.
type API interface {
	PostMessageContext(ctx context.Context, channel string, opts ...slack.MsgOption) (string, string, error)
	UpdateMessageContext(ctx context.Context, channel, ts string, opts ...slack.MsgOption) (string, string, string, error)
	UploadFileContext(ctx context.Context, p slack.UploadFileParameters) (*slack.FileSummary, error)
	GetFileContext(ctx context.Context, url string, w io.Writer) error
	GetUserInfoContext(ctx context.Context, user string, opts ...slack.GetUserInfoOption) (*slack.User, error)
	// A plan's channels.
	GetConversationsContext(ctx context.Context, p *slack.GetConversationsParameters) ([]slack.Channel, string, error)
	GetConversationInfoContext(ctx context.Context, input *slack.GetConversationInfoInput) (*slack.Channel, error)
	JoinConversationContext(ctx context.Context, channelID string) (*slack.Channel, string, []string, error)
	CreateConversationContext(ctx context.Context, p slack.CreateConversationParams) (*slack.Channel, error)
	InviteUsersToConversationContext(ctx context.Context, channelID string, users ...string) (*slack.Channel, error)
	GetUsersContext(ctx context.Context, opts ...slack.GetUsersOption) ([]slack.User, error)
	// A room: who uniflow is there, what a thread it is called into says,
	// and a word to one person alone.
	AuthTestContext(ctx context.Context) (*slack.AuthTestResponse, error)
	GetConversationRepliesContext(ctx context.Context, p *slack.GetConversationRepliesParameters) ([]slack.Message, bool, string, error)
	PostEphemeralContext(ctx context.Context, channel, user string, opts ...slack.MsgOption) (string, error)
}

// Guard says whether a Slack user may give an answer to a question, and
// if not, why. Implemented by runs.
type Guard interface {
	MayAnswer(ctx context.Context, questionID int64, answer, slackUser string) (ok bool, why string, err error)
}

// Action IDs of the buttons uniflow posts. Slack wants each button of a
// message to have its own, so an option's button adds its index to
// actionAnswer.
const (
	actionAnswer = "uniflow_answer"
	actionClose  = "uniflow_close"
)

type Adapter struct {
	api      API
	manager  Manager
	personas Personas
	dial     Dial
	threads  *threads.Service
	projects *projects.Service
	guard    Guard
	public   func() string // where Slack reaches config.OwnFaces, if it does
	log      *slog.Logger

	mu     sync.Mutex
	names  map[string]string       // Slack user id → display name
	status map[int64]string        // thread → status text last shown
	me     *slack.AuthTestResponse // uniflow itself, and its workspace
	seen   map[string]seenChannel
	apps   map[string]*dialed // the personas' own, by persona
	// running is what uniflow's connection lives by, nil before it.
	running context.Context

	making sync.Mutex // one app is made or changed at a time
}

// Deps is what the adapter works with.
type Deps struct {
	API      API
	Threads  *threads.Service
	Projects *projects.Service
	Personas Personas
	Guard    Guard
	Manager  Manager
	Dial     Dial
	// Public is where Slack reaches config.OwnFaces, "" if it does not.
	Public func() string
	Log    *slog.Logger
}

func New(d Deps) *Adapter {
	return &Adapter{api: d.API, manager: d.Manager, personas: d.Personas, dial: d.Dial, threads: d.Threads, projects: d.Projects, guard: d.Guard, public: d.Public, log: d.Log,
		names: map[string]string{}, status: map[int64]string{}, seen: map[string]seenChannel{}, apps: map[string]*dialed{}}
}

// Incoming is a person's message in a channel.
type Incoming struct {
	Channel, User, Text, TS, ThreadTS string
	Files                             []slack.File
}

// HandleMessage takes a person's message: a top-level one in a project's
// channel opens a thread, a reply in it goes to it. In a
// room, where people talk among themselves, only what is said to uniflow
// or to one of its agents opens one, also from within a thread.
func (a *Adapter) HandleMessage(ctx context.Context, m Incoming) error {
	by := a.name(ctx, m.User)
	if m.ThreadTS == "" || m.ThreadTS == m.TS {
		p, err := a.projects.BySlackChannel(ctx, m.Channel)
		if errors.Is(err, core.ErrNotFound) {
			return nil // not a project's channel
		}
		if err != nil {
			return err
		}
		text, called := a.called(ctx, p, a.addressed(m.Text, p.Member))
		if p.Room && !called {
			return nil // not said to uniflow
		}
		text, files := a.take(ctx, m, text)
		_, err = a.threads.Open(ctx, threads.NewThread{ProjectID: p.ID, Text: text, By: by, SlackChannel: m.Channel, SlackThreadTS: m.TS, Files: files})
		return err
	}
	t, err := a.threads.BySlack(ctx, m.Channel, m.ThreadTS)
	if errors.Is(err, core.ErrNotFound) {
		return a.join(ctx, m, by)
	}
	if err != nil {
		return err
	}
	p, err := a.projects.Get(ctx, t.ProjectID)
	if err != nil {
		return err
	}
	m.Text = a.addressed(m.Text, p.Member)
	if ok, err := a.mayWrite(ctx, t, m); err != nil || !ok {
		return err
	}
	text, files := a.take(ctx, m, a.withoutMe(ctx, m.Text))
	_, err = a.threads.Post(ctx, t.ID, text, by, m.TS, files...)
	return err
}

// join takes on a thread people began themselves, when they call
// uniflow into it in a room; what was said there comes with it.
func (a *Adapter) join(ctx context.Context, m Incoming, by string) error {
	p, err := a.projects.BySlackChannel(ctx, m.Channel)
	if errors.Is(err, core.ErrNotFound) || (err == nil && !p.Room) {
		return nil // a thread uniflow does not know
	}
	if err != nil {
		return err
	}
	text, called := a.called(ctx, p, a.addressed(m.Text, p.Member))
	if !called {
		return nil
	}
	said, before, err := a.said(ctx, m)
	if err != nil {
		return err
	}
	if said != "" {
		text += "\n\nThe thread so far:\n" + said
	}
	// What it is called about is most often in the message just before.
	slices.Reverse(before)
	m.Files = append(m.Files, before...)
	text, files := a.take(ctx, m, text)
	_, err = a.threads.Open(ctx, threads.NewThread{ProjectID: p.ID, Text: text, By: by, SlackChannel: m.Channel, SlackThreadTS: m.ThreadTS, SlackTS: m.TS, Files: files})
	return err
}

// said is what a thread holds before a message, a line each, and its files.
func (a *Adapter) said(ctx context.Context, m Incoming) (string, []slack.File, error) {
	p := &slack.GetConversationRepliesParameters{ChannelID: m.Channel, Timestamp: m.ThreadTS, Limit: 200}
	var lines []string
	var files []slack.File
	for {
		ms, more, next, err := a.api.GetConversationRepliesContext(ctx, p)
		if err != nil {
			return "", nil, fmt.Errorf("read the thread: %w", err)
		}
		for _, r := range ms {
			if r.Timestamp == m.TS {
				continue
			}
			text := strings.TrimSpace(r.Text)
			for _, f := range r.Files {
				files = append(files, f)
				text = strings.TrimSpace(text + " [" + f.Name + "]")
			}
			if text == "" {
				continue
			}
			who := r.Username
			if r.User != "" {
				who = a.name(ctx, r.User)
			}
			lines = append(lines, cmpOr(who, "someone")+": "+text)
		}
		if !more || next == "" {
			return strings.Join(lines, "\n"), files, nil
		}
		p.Cursor = next
	}
}

// called is a message without uniflow's own mention, and whether it is
// said to uniflow: it mentions it, or starts by naming one of its agents.
func (a *Adapter) called(ctx context.Context, p projects.Project, text string) (string, bool) {
	bare := a.withoutMe(ctx, text)
	_, named, err := a.projects.Addressee(ctx, p, bare)
	if err != nil {
		a.log.Warn("find whom a message names", "err", err)
	}
	return bare, named || bare != text
}

// withoutMe takes uniflow's own mention out of a message, unless nothing
// is left then.
func (a *Adapter) withoutMe(ctx context.Context, text string) string {
	me, err := a.whoami(ctx)
	if err != nil {
		a.log.Warn("ask Slack who uniflow is", "err", err)
		return text
	}
	mention := "<@" + me.UserID + ">"
	if !strings.Contains(text, mention) {
		return text
	}
	bare := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(strings.ReplaceAll(text, mention, "")), ",:"))
	return cmpOr(bare, "Hello")
}

// whoami is uniflow itself in Slack, with its workspace; asked once.
func (a *Adapter) whoami(ctx context.Context) (*slack.AuthTestResponse, error) {
	a.mu.Lock()
	me := a.me
	a.mu.Unlock()
	if me != nil {
		return me, nil
	}
	me, err := a.api.AuthTestContext(ctx)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.me = me
	a.mu.Unlock()
	return me, nil
}

// mayWrite reports whether a message may go to the thread: one that would
// answer a question its writer may not answer does not, and they are told.
func (a *Adapter) mayWrite(ctx context.Context, t threads.Thread, m Incoming) (bool, error) {
	qs, err := a.threads.Questions(ctx, t.ID)
	if err != nil {
		return false, err
	}
	for _, q := range qs {
		if !q.Open() {
			continue
		}
		if ok, err := a.mayAnswer(ctx, t, q.ID, a.withoutMe(ctx, m.Text), m.User); err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

func (a *Adapter) mayAnswer(ctx context.Context, t threads.Thread, questionID int64, answer, user string) (bool, error) {
	ok, why, err := a.guard.MayAnswer(ctx, questionID, answer, user)
	if err != nil || ok {
		return ok, err
	}
	_, err = a.api.PostEphemeralContext(ctx, t.SlackChannel, user, slack.MsgOptionText(why, false), slack.MsgOptionTS(t.SlackThreadTS))
	return false, err
}

// HandleAction takes a click on one of uniflow's buttons.
func (a *Adapter) HandleAction(ctx context.Context, actionID, value, user string) error {
	by := a.name(ctx, user)
	if strings.HasPrefix(actionID, actionAnswer) {
		actionID = actionAnswer
	}
	switch actionID {
	case actionAnswer:
		id, answer, _ := strings.Cut(value, "|")
		qid, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return fmt.Errorf("answer button %q: %w", value, err)
		}
		q, err := a.threads.Question(ctx, qid)
		if err != nil {
			return err
		}
		t, err := a.threads.Get(ctx, q.ThreadID)
		if err != nil {
			return err
		}
		if ok, err := a.mayAnswer(ctx, t, qid, answer, user); err != nil || !ok {
			return err
		}
		err = a.threads.Answer(ctx, qid, answer, by)
		if errors.Is(err, core.ErrConflict) {
			return nil // answered already, in Slack or the web UI
		}
		return err
	case actionClose:
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("close button %q: %w", value, err)
		}
		return a.threads.Close(ctx, id, by)
	}
	return nil
}

// Sync brings Slack in line with a change.
func (a *Adapter) Sync(ctx context.Context, e core.LiveEvent) error {
	switch e.Kind {
	case core.LiveMessageCreated:
		return a.postMessage(ctx, e.ID)
	case core.LiveThreadUpdated:
		return a.syncStatus(ctx, e.ThreadID)
	case core.LiveConfigUpdated:
		return a.followPersonas(ctx)
	case core.LiveQuestionUpdated:
		return a.syncQuestion(ctx, e.ThreadID, e.ID)
	}
	return nil
}

func (a *Adapter) postMessage(ctx context.Context, id int64) error {
	m, err := a.threads.Message(ctx, id)
	if err != nil || m.SlackTS != "" {
		return err // came from Slack, or posted already
	}
	if m.QuestionID != nil && m.Author.Kind == threads.AuthorHuman {
		return nil // the answer shows on the question itself
	}
	if m.Kind == threads.KindNote {
		return nil // between agents: the web UI shows it
	}
	t, ok, err := a.thread(ctx, m.ThreadID)
	if err != nil || !ok {
		return err
	}
	opts := []slack.MsgOption{slack.MsgOptionTS(t.SlackThreadTS), slack.MsgOptionText(threadText(m, a.nameOf(ctx, m.To)), false)}
	if m.QuestionID != nil {
		q, err := a.question(ctx, m.ThreadID, *m.QuestionID)
		if err != nil {
			return err
		}
		if q.Open() && m.Author.Kind != threads.AuthorHuman {
			opts = append(opts, slack.MsgOptionBlocks(questionBlocks(q)...))
		}
	}
	var ts string
	var post func(api API, more ...slack.MsgOption) error
	if len(m.Attachments) > 0 {
		// One posted here is an agent's, which has one.
		att, err := a.threads.Attachment(ctx, m.Attachments[0].ID)
		if err != nil {
			return err
		}
		post = func(api API, as ...slack.MsgOption) error {
			// A file cannot be posted under a persona's name, so uniflow's
			// app says whose it is.
			comment := mrkdwn(m.Text)
			if len(as) > 0 {
				comment = "*" + m.Author.DisplayName + ":* " + comment
			}
			f, err := api.UploadFileContext(ctx, slack.UploadFileParameters{
				Reader: bytes.NewReader(att.Data), FileSize: len(att.Data), Filename: att.Name, Title: att.Name, AltTxt: m.Text,
				InitialComment: comment, Channel: t.SlackChannel, ThreadTimestamp: t.SlackThreadTS,
			})
			if err != nil {
				return fmt.Errorf("upload %s: %w", att.Name, err)
			}
			ts = "file:" + f.ID
			return nil
		}
	} else {
		post = func(api API, more ...slack.MsgOption) (err error) {
			if _, ts, err = api.PostMessageContext(ctx, t.SlackChannel, slices.Concat(opts, more)...); err != nil {
				return fmt.Errorf("post message %d: %w", m.ID, err)
			}
			return nil
		}
	}
	// A persona with an app of its own is itself; any other, uniflow's app
	// under its name.
	itself := m.Author.Kind == threads.AuthorAgent && a.asItself(ctx, m.Author.Name, t.SlackChannel, func(api API) error { return post(api) })
	if !itself {
		if err := post(a.api, a.author(m.Author)...); err != nil {
			return err
		}
	}
	return a.threads.LinkSlackMessage(ctx, m.ID, ts)
}

// syncStatus keeps one status message per thread, edited in place.
func (a *Adapter) syncStatus(ctx context.Context, threadID int64) error {
	t, ok, err := a.thread(ctx, threadID)
	if err != nil || !ok {
		return err
	}
	text := statusText(t)
	a.mu.Lock()
	same := a.status[t.ID] == text
	a.status[t.ID] = text
	a.mu.Unlock()
	if same && t.SlackStatusTS != "" {
		return nil
	}
	blocks := []slack.Block{slack.NewSectionBlock(slack.NewTextBlockObject(slack.MarkdownType, text, false, false), nil, nil)}
	if t.State.Active() {
		blocks = append(blocks, slack.NewActionBlock("", slack.NewButtonBlockElement(actionClose, strconv.FormatInt(t.ID, 10),
			slack.NewTextBlockObject(slack.PlainTextType, "Close thread", false, false))))
	}
	opts := []slack.MsgOption{slack.MsgOptionText(text, false), slack.MsgOptionBlocks(blocks...)}
	if t.SlackStatusTS != "" {
		_, _, _, err = a.api.UpdateMessageContext(ctx, t.SlackChannel, t.SlackStatusTS, opts...)
		return err
	}
	_, ts, err := a.api.PostMessageContext(ctx, t.SlackChannel, append(opts, slack.MsgOptionTS(t.SlackThreadTS))...)
	if err != nil {
		return err
	}
	return a.threads.LinkSlackStatus(ctx, t.ID, ts)
}

// syncQuestion takes the buttons off a question once it is answered.
func (a *Adapter) syncQuestion(ctx context.Context, threadID, questionID int64) error {
	q, err := a.question(ctx, threadID, questionID)
	if err != nil || q.Open() {
		return err
	}
	ms, err := a.threads.Messages(ctx, threadID, 0)
	if err != nil {
		return err
	}
	for _, m := range ms {
		if m.QuestionID == nil || *m.QuestionID != q.ID || m.Author.Kind == threads.AuthorHuman || m.SlackTS == "" {
			continue
		}
		t, err := a.threads.Get(ctx, threadID)
		if err != nil {
			return err
		}
		text := fmt.Sprintf("%s\n:white_check_mark: _%s answered:_ %s", mrkdwn(q.Text), q.AnsweredBy, mrkdwn(q.Answer))
		update := func(api API) error {
			_, _, _, err := api.UpdateMessageContext(ctx, t.SlackChannel, m.SlackTS, slack.MsgOptionText(text, false),
				slack.MsgOptionBlocks(slack.NewSectionBlock(slack.NewTextBlockObject(slack.MarkdownType, text, false, false), nil, nil)))
			return err
		}
		// Only who posted a message may change it, and that is uniflow's app
		// when the persona had none of its own yet.
		if a.asItself(ctx, m.Author.Name, t.SlackChannel, update) {
			return nil
		}
		return update(a.api)
	}
	return nil
}

// thread returns the thread with its place in Slack, starting one in its
// project's channel for a thread begun elsewhere. ok is false when the
// project has no channel.
func (a *Adapter) thread(ctx context.Context, threadID int64) (threads.Thread, bool, error) {
	t, err := a.threads.Get(ctx, threadID)
	if err != nil || t.SlackThreadTS != "" {
		return t, err == nil, err
	}
	p, err := a.projects.Get(ctx, t.ProjectID)
	if err != nil || p.SlackChannel == "" {
		return t, false, err
	}
	text := fmt.Sprintf("*Thread #%d:* %s\n_started by %s in the web UI_", t.ID, t.Title, t.CreatedBy)
	if t.FromThread != 0 {
		text = fmt.Sprintf("*Thread #%d:* %s\n_started by %s_", t.ID, t.Title, t.CreatedBy)
	}
	_, ts, err := a.api.PostMessageContext(ctx, p.SlackChannel, slack.MsgOptionText(text, false))
	if err != nil {
		return t, false, fmt.Errorf("start thread %d in Slack: %w", t.ID, err)
	}
	if err := a.threads.LinkSlackThread(ctx, t.ID, p.SlackChannel, ts); err != nil {
		return t, false, err
	}
	t.SlackChannel, t.SlackThreadTS = p.SlackChannel, ts
	return t, true, nil
}

func (a *Adapter) question(ctx context.Context, threadID, id int64) (threads.Question, error) {
	qs, err := a.threads.Questions(ctx, threadID)
	if err != nil {
		return threads.Question{}, err
	}
	for _, q := range qs {
		if q.ID == id {
			return q, nil
		}
	}
	return threads.Question{}, fmt.Errorf("question %d: %w", id, core.ErrNotFound)
}

// name is a Slack user's display name, looked up once.
func (a *Adapter) name(ctx context.Context, user string) string {
	a.mu.Lock()
	n, ok := a.names[user]
	a.mu.Unlock()
	if ok {
		return n
	}
	n = user
	if u, err := a.api.GetUserInfoContext(ctx, user); err == nil {
		n = cmpOr(u.Profile.DisplayName, u.RealName, u.Name, user)
	}
	a.mu.Lock()
	a.names[user] = n
	a.mu.Unlock()
	return n
}

// threadText is a message as the thread shows it: a handoff and a result
// say whom they are for, to.
func threadText(m threads.Message, to string) string {
	switch m.Kind {
	case threads.KindHandoff:
		return fmt.Sprintf(":arrow_right: *%s*, over to you:\n%s", to, mrkdwn(m.Text))
	case threads.KindResult:
		return fmt.Sprintf(":leftwards_arrow_with_hook: *for %s*:\n%s", to, mrkdwn(m.Text))
	}
	return mrkdwn(m.Text)
}

// nameOf is what people call a persona, given by its id.
func (a *Adapter) nameOf(ctx context.Context, persona string) string {
	if persona == "" {
		return ""
	}
	name, err := a.projects.NameOf(ctx, persona)
	if err != nil {
		a.log.Warn("find a persona's name", "persona", persona, "err", err)
	}
	return cmpOr(name, persona)
}

// faces is where Slack loads the faces uniflow brings from, docs/faces: it cannot
// reach uniflow, and takes no custom emoji from an app. A commit, not a
// branch, so they are there before a merge and stay under old posts; one
// with a new face needs a later commit here.
const faces = "https://raw.githubusercontent.com/bitbyone/uniflow/e51e180d2b77706131a3ecb475819eedc56b6255/docs/faces/uf-"

func (a *Adapter) author(au threads.Author) []slack.MsgOption {
	if au.Kind == threads.AuthorHuman {
		// Written in the web UI, posted on the person's behalf.
		return []slack.MsgOption{slack.MsgOptionUsername(au.DisplayName), slack.MsgOptionIconEmoji(":bust_in_silhouette:")}
	}
	opts := []slack.MsgOption{slack.MsgOptionUsername(au.DisplayName)}
	own, public := config.OwnFace(au.Face), a.public()
	switch {
	case own && public != "":
		opts = append(opts, slack.MsgOptionIconURL(public+config.OwnFaces+au.Face+".png"))
	case au.Face != "" && !own:
		opts = append(opts, slack.MsgOptionIconURL(faces+au.Face+".png"))
	case strings.HasPrefix(au.Icon, ":"):
		opts = append(opts, slack.MsgOptionIconEmoji(au.Icon))
	}
	return opts
}

func questionBlocks(q threads.Question) []slack.Block {
	text := mrkdwn(q.Text)
	if len(q.Options) > 0 {
		text += "\n_Pick one, or reply in the thread._"
	} else {
		text += "\n_Reply in the thread._"
	}
	blocks := []slack.Block{slack.NewSectionBlock(slack.NewTextBlockObject(slack.MarkdownType, text, false, false), nil, nil)}
	// Options that say more are listed with what each means, above their
	// buttons.
	if q.Detailed() {
		var list []string
		for _, o := range q.Options {
			line := "• " + mrkdwn("**"+o.Label+"**")
			if o.Detail != "" {
				line += " — " + mrkdwn(strings.Join(strings.Fields(o.Detail), " "))
			}
			list = append(list, line)
		}
		blocks = append(blocks, slack.NewSectionBlock(
			slack.NewTextBlockObject(slack.MarkdownType, cut(strings.Join(list, "\n"), 3000), false, false), nil, nil))
	}
	var buttons []slack.BlockElement
	for i, o := range q.Options {
		buttons = append(buttons, slack.NewButtonBlockElement(fmt.Sprintf("%s_%d", actionAnswer, i), fmt.Sprintf("%d|%s", q.ID, o.Label),
			slack.NewTextBlockObject(slack.PlainTextType, label(o.Label), false, false)))
	}
	if len(buttons) > 0 {
		blocks = append(blocks, slack.NewActionBlock(fmt.Sprintf("q%d", q.ID), buttons...))
	}
	return blocks
}

// label is an option as a button shows it: Slack takes 75 characters.
func label(o string) string { return cut(o, 75) }

// cut shortens s to n characters, an ellipsis last.
func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func statusText(t threads.Thread) string {
	state := map[threads.State]string{
		threads.StateQueued: ":hourglass: waiting for a worker", threads.StateRunning: ":gear: working",
		threads.StateWaitingHuman: ":raising_hand: waiting for you", threads.StateDone: ":white_check_mark: done",
		threads.StateFailed: ":x: failed",
	}[t.State]
	if t.StatusText != "" && t.State.Active() {
		return state + " · " + t.StatusText
	}
	return state
}

func cmpOr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
