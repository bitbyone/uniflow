// Package slack mirrors tasks to Slack: a project is a channel, a task is
// a thread. Messages and button clicks come in as the same calls the web
// UI makes; the thread, the status message and questions go out.
package slack

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/slack-go/slack"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// API is the part of Slack's Web API the adapter uses.
type API interface {
	PostMessageContext(ctx context.Context, channel string, opts ...slack.MsgOption) (string, string, error)
	UpdateMessageContext(ctx context.Context, channel, ts string, opts ...slack.MsgOption) (string, string, string, error)
	UploadFileContext(ctx context.Context, p slack.UploadFileParameters) (*slack.FileSummary, error)
	GetUserInfoContext(ctx context.Context, user string, opts ...slack.GetUserInfoOption) (*slack.User, error)
	// A plan's channels.
	GetConversationsContext(ctx context.Context, p *slack.GetConversationsParameters) ([]slack.Channel, string, error)
	CreateConversationContext(ctx context.Context, p slack.CreateConversationParams) (*slack.Channel, error)
	InviteUsersToConversationContext(ctx context.Context, channelID string, users ...string) (*slack.Channel, error)
	GetUsersContext(ctx context.Context, opts ...slack.GetUsersOption) ([]slack.User, error)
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
	tasks    *tasks.Service
	projects *projects.Service
	log      *slog.Logger

	mu     sync.Mutex
	names  map[string]string // Slack user id → display name
	status map[int64]string  // task → status text last shown
}

func New(api API, t *tasks.Service, p *projects.Service, log *slog.Logger) *Adapter {
	return &Adapter{api: api, tasks: t, projects: p, log: log, names: map[string]string{}, status: map[int64]string{}}
}

// Incoming is a person's message in a channel.
type Incoming struct {
	Channel, User, Text, TS, ThreadTS string
}

// HandleMessage takes a person's message: a top-level one in a project's
// channel opens a task, a reply in a task's thread goes to the task.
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
		_, err = a.tasks.Open(ctx, tasks.NewTask{ProjectID: p.ID, Text: m.Text, By: by, SlackChannel: m.Channel, SlackThreadTS: m.TS})
		return err
	}
	t, err := a.tasks.BySlackThread(ctx, m.Channel, m.ThreadTS)
	if errors.Is(err, core.ErrNotFound) {
		return nil // a thread uniflow does not know
	}
	if err != nil {
		return err
	}
	_, err = a.tasks.Post(ctx, t.ID, m.Text, by, m.TS)
	return err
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
		err = a.tasks.Answer(ctx, qid, answer, by)
		if errors.Is(err, core.ErrConflict) {
			return nil // answered already, in Slack or the web UI
		}
		return err
	case actionClose:
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("close button %q: %w", value, err)
		}
		return a.tasks.Close(ctx, id, by)
	}
	return nil
}

// Sync brings Slack in line with a change.
func (a *Adapter) Sync(ctx context.Context, e core.LiveEvent) error {
	switch e.Kind {
	case core.LiveMessageCreated:
		return a.postMessage(ctx, e.ID)
	case core.LiveTaskUpdated:
		return a.syncStatus(ctx, e.TaskID)
	case core.LiveQuestionUpdated:
		return a.syncQuestion(ctx, e.TaskID, e.ID)
	}
	return nil
}

func (a *Adapter) postMessage(ctx context.Context, id int64) error {
	m, err := a.tasks.Message(ctx, id)
	if err != nil || m.SlackTS != "" {
		return err // came from Slack, or posted already
	}
	if m.QuestionID != nil && m.Author.Kind == tasks.AuthorHuman {
		return nil // the answer shows on the question itself
	}
	if m.Kind == tasks.KindNote {
		return nil // between agents: the web UI shows it
	}
	t, ok, err := a.thread(ctx, m.TaskID)
	if err != nil || !ok {
		return err
	}
	opts := append(author(m.Author), slack.MsgOptionTS(t.SlackThreadTS), slack.MsgOptionText(threadText(m), false))
	if m.QuestionID != nil {
		q, err := a.question(ctx, m.TaskID, *m.QuestionID)
		if err != nil {
			return err
		}
		if q.Open() && m.Author.Kind != tasks.AuthorHuman {
			opts = append(opts, slack.MsgOptionBlocks(questionBlocks(q)...))
		}
	}
	var ts string
	if m.AttachmentID != nil {
		att, err := a.tasks.Attachment(ctx, *m.AttachmentID)
		if err != nil {
			return err
		}
		f, err := a.api.UploadFileContext(ctx, slack.UploadFileParameters{
			Reader: bytes.NewReader(att.Data), FileSize: len(att.Data), Filename: att.Name, Title: m.Text,
			Channel: t.SlackChannel, ThreadTimestamp: t.SlackThreadTS,
		})
		if err != nil {
			return fmt.Errorf("upload %s: %w", att.Name, err)
		}
		ts = "file:" + f.ID
	} else {
		if _, ts, err = a.api.PostMessageContext(ctx, t.SlackChannel, opts...); err != nil {
			return fmt.Errorf("post message %d: %w", m.ID, err)
		}
	}
	return a.tasks.LinkSlackMessage(ctx, m.ID, ts)
}

// syncStatus keeps one status message per task, edited in place.
func (a *Adapter) syncStatus(ctx context.Context, taskID int64) error {
	t, ok, err := a.thread(ctx, taskID)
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
			slack.NewTextBlockObject(slack.PlainTextType, "Close task", false, false))))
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
	return a.tasks.LinkSlackStatus(ctx, t.ID, ts)
}

// syncQuestion takes the buttons off a question once it is answered.
func (a *Adapter) syncQuestion(ctx context.Context, taskID, questionID int64) error {
	q, err := a.question(ctx, taskID, questionID)
	if err != nil || q.Open() {
		return err
	}
	ms, err := a.tasks.Messages(ctx, taskID, 0)
	if err != nil {
		return err
	}
	for _, m := range ms {
		if m.QuestionID == nil || *m.QuestionID != q.ID || m.Author.Kind == tasks.AuthorHuman || m.SlackTS == "" {
			continue
		}
		t, err := a.tasks.Get(ctx, taskID)
		if err != nil {
			return err
		}
		text := fmt.Sprintf("%s\n:white_check_mark: _%s answered:_ %s", q.Text, q.AnsweredBy, q.Answer)
		_, _, _, err = a.api.UpdateMessageContext(ctx, t.SlackChannel, m.SlackTS, slack.MsgOptionText(text, false),
			slack.MsgOptionBlocks(slack.NewSectionBlock(slack.NewTextBlockObject(slack.MarkdownType, text, false, false), nil, nil)))
		return err
	}
	return nil
}

// thread returns the task with its Slack thread, starting one in its
// project's channel for a task begun elsewhere. ok is false when the
// project has no channel.
func (a *Adapter) thread(ctx context.Context, taskID int64) (tasks.Task, bool, error) {
	t, err := a.tasks.Get(ctx, taskID)
	if err != nil || t.SlackThreadTS != "" {
		return t, err == nil, err
	}
	p, err := a.projects.Get(ctx, t.ProjectID)
	if err != nil || p.SlackChannel == "" {
		return t, false, err
	}
	text := fmt.Sprintf("*Task #%d:* %s\n_started by %s in the web UI_", t.ID, t.Title, t.CreatedBy)
	_, ts, err := a.api.PostMessageContext(ctx, p.SlackChannel, slack.MsgOptionText(text, false))
	if err != nil {
		return t, false, fmt.Errorf("start thread of task %d: %w", t.ID, err)
	}
	if err := a.tasks.LinkSlackThread(ctx, t.ID, p.SlackChannel, ts); err != nil {
		return t, false, err
	}
	t.SlackChannel, t.SlackThreadTS = p.SlackChannel, ts
	return t, true, nil
}

func (a *Adapter) question(ctx context.Context, taskID, id int64) (tasks.Question, error) {
	qs, err := a.tasks.Questions(ctx, taskID)
	if err != nil {
		return tasks.Question{}, err
	}
	for _, q := range qs {
		if q.ID == id {
			return q, nil
		}
	}
	return tasks.Question{}, fmt.Errorf("question %d: %w", id, core.ErrNotFound)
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
// say whom they are for.
func threadText(m tasks.Message) string {
	switch m.Kind {
	case tasks.KindHandoff:
		return fmt.Sprintf(":arrow_right: *%s*, over to you:\n%s", named(m.To), m.Text)
	case tasks.KindResult:
		return fmt.Sprintf(":leftwards_arrow_with_hook: *for %s*:\n%s", named(m.To), m.Text)
	}
	return m.Text
}

// named is a persona's name as a person would write it.
func named(persona string) string {
	if persona == "" {
		return persona
	}
	return strings.ToUpper(persona[:1]) + persona[1:]
}

func author(au tasks.Author) []slack.MsgOption {
	if au.Kind == tasks.AuthorHuman {
		// Written in the web UI, posted on the person's behalf.
		return []slack.MsgOption{slack.MsgOptionUsername(au.DisplayName), slack.MsgOptionIconEmoji(":bust_in_silhouette:")}
	}
	opts := []slack.MsgOption{slack.MsgOptionUsername(au.DisplayName)}
	if strings.HasPrefix(au.Icon, ":") {
		opts = append(opts, slack.MsgOptionIconEmoji(au.Icon))
	}
	return opts
}

func questionBlocks(q tasks.Question) []slack.Block {
	text := q.Text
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
			line := "• *" + o.Label + "*"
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

var (
	mdBold = regexp.MustCompile(`\*\*(.+?)\*\*`)
	mdLink = regexp.MustCompile(`\[([^\]]+)\]\((https?://[^)\s]+)\)`)
)

// mrkdwn is an agent's Markdown as Slack writes it: bold in single
// asterisks, links in angle brackets.
func mrkdwn(s string) string {
	s = mdBold.ReplaceAllString(s, "*$1*")
	return mdLink.ReplaceAllString(s, "<$2|$1>")
}

func statusText(t tasks.Task) string {
	state := map[tasks.State]string{
		tasks.StateQueued: ":hourglass: waiting for a worker", tasks.StateRunning: ":gear: working",
		tasks.StateWaitingHuman: ":raising_hand: waiting for you", tasks.StateDone: ":white_check_mark: done",
		tasks.StateFailed: ":x: failed",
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
