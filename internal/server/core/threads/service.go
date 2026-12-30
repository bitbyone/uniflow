package threads

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

type Service struct {
	store Store
	tx    core.TxRunner
	pub   core.Publisher
	hooks Hooks
	now   func() time.Time
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher) *Service {
	return &Service{store: store, tx: tx, pub: pub, now: time.Now}
}

// SetHooks connects the agent side; wired once at start.
func (s *Service) SetHooks(h Hooks) { s.hooks = h }

func (s *Service) commit(ctx context.Context, fn func(ctx context.Context) error) error {
	return core.Commit(ctx, s.tx, s.pub, fn)
}

func publish(ctx context.Context, kind string, threadID, id int64) {
	core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: kind, ThreadID: threadID, ID: id})
}

// Reads.

func (s *Service) Get(ctx context.Context, id int64) (Thread, error) {
	return s.store.GetThread(ctx, id)
}

func (s *Service) List(ctx context.Context, f Filter) ([]Thread, error) {
	return s.store.ListThreads(ctx, f)
}

func (s *Service) BySlack(ctx context.Context, channel, threadTS string) (Thread, error) {
	return s.store.ThreadBySlack(ctx, channel, threadTS)
}

func (s *Service) Messages(ctx context.Context, threadID, afterID int64) ([]Message, error) {
	return s.store.ListMessages(ctx, threadID, afterID)
}

func (s *Service) Message(ctx context.Context, id int64) (Message, error) {
	return s.store.GetMessage(ctx, id)
}

func (s *Service) MessageBySlack(ctx context.Context, channel, ts string) (Message, error) {
	return s.store.MessageBySlack(ctx, channel, ts)
}

func (s *Service) Questions(ctx context.Context, threadID int64) ([]Question, error) {
	return s.store.ListQuestions(ctx, threadID)
}

// OpenQuestions are what the agents of every thread ask and no one answered
// yet, the oldest first.
func (s *Service) OpenQuestions(ctx context.Context) ([]Question, error) {
	return s.store.OpenQuestions(ctx)
}

func (s *Service) Question(ctx context.Context, id int64) (Question, error) {
	var q Question
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		q, err = s.store.LockQuestion(ctx, id)
		return err
	})
	return q, err
}

func (s *Service) Attachment(ctx context.Context, id int64) (Attachment, error) {
	return s.store.GetAttachment(ctx, id)
}

// The person's side.

type NewThread struct {
	ProjectID int64
	Text      string
	By        string
	// Lead is the persona chosen to lead it; else the one the message
	// names, else the project's lead.
	Lead string
	// Flow is the project's flow chosen for it, "free" for none; else the
	// one the message names, else the project's default.
	Flow          string
	SlackChannel  string
	SlackThreadTS string
	// SlackTS is the message itself, when it is not the thread's first.
	SlackTS string
	// Files come with the message, which may be nothing but them.
	Files []Attachment
	// From is the company agent that starts it, and FromThread the thread it
	// does so from, instead of a person.
	From       *Author
	FromThread int64
}

// Open starts a thread from its first message, the person's or a company
// agent's.
func (s *Service) Open(ctx context.Context, n NewThread) (Thread, error) {
	text := cmp.Or(strings.TrimSpace(n.Text), names(n.Files))
	if text == "" || n.ProjectID == 0 {
		return Thread{}, fmt.Errorf("a thread needs a project and a message: %w", core.ErrInvalid)
	}
	author := Human(n.By)
	if n.From != nil {
		author = *n.From
	}
	t := Thread{
		ProjectID: n.ProjectID, Title: title(text), State: StateQueued, CreatedBy: author.DisplayName, FromThread: n.FromThread,
		SlackChannel: n.SlackChannel, SlackThreadTS: n.SlackThreadTS,
	}
	err := s.commit(ctx, func(ctx context.Context) error {
		t.Flow = n.Flow
		if t.Lead = n.Lead; t.Lead == "" {
			named, err := s.hooks.Addressee(ctx, t, text)
			if err != nil {
				return err
			}
			t.Lead = named
		}
		if err := s.store.CreateThread(ctx, &t); err != nil {
			return err
		}
		if err := s.Record(ctx, Event{ThreadID: t.ID, Kind: EventThreadState, Actor: author.Name, ActorKind: author.Kind,
			Summary: "opened: " + t.Title, Data: EventData(map[string]any{"to": t.State})}); err != nil {
			return err
		}
		m := Message{ThreadID: t.ID, Author: author, Text: text, SlackTS: cmp.Or(n.SlackTS, n.SlackThreadTS), Attachments: n.Files}
		if err := s.addMessage(ctx, &m); err != nil {
			return err
		}
		publish(ctx, core.LiveThreadUpdated, t.ID, t.ID)
		return s.hooks.ThreadOpened(ctx, t)
	})
	return t, err
}

// Post is the person writing into a thread, or sending files to it.
// It answers the open
// question if there is one, reaches the agent at work otherwise, and
// reopens a thread that has ended.
func (s *Service) Post(ctx context.Context, threadID int64, text, by, slackTS string, files ...Attachment) (Message, error) {
	text = cmp.Or(strings.TrimSpace(text), names(files))
	var m Message
	err := s.commit(ctx, func(ctx context.Context) error {
		t, err := s.store.LockThread(ctx, threadID)
		if err != nil {
			return err
		}
		to, err := s.hooks.Addressee(ctx, t, text)
		if err != nil {
			return err
		}
		if to == t.Lead {
			to = ""
		}
		// A message to a persona answers its question only.
		if q, asker, ok, err := s.openQuestion(ctx, threadID); err != nil {
			return err
		} else if ok && (to == "" || to == asker) {
			m, err = s.answer(ctx, t, q, text, by, slackTS, files)
			return err
		}
		m = Message{ThreadID: threadID, Author: Human(by), Text: text, To: to, SlackTS: slackTS, Attachments: files}
		if err := s.addMessage(ctx, &m); err != nil {
			return err
		}
		if t.State.Active() {
			return s.hooks.HumanMessage(ctx, t, m)
		}
		if err := s.setState(ctx, &t, StateQueued); err != nil {
			return err
		}
		return s.hooks.ThreadOpened(ctx, t)
	})
	return m, err
}

// Answer is the person answering a question, with one of its options or
// in their own words.
func (s *Service) Answer(ctx context.Context, questionID int64, answer, by string) error {
	return s.commit(ctx, func(ctx context.Context) error {
		q, err := s.store.LockQuestion(ctx, questionID)
		if err != nil {
			return err
		}
		t, err := s.store.LockThread(ctx, q.ThreadID)
		if err != nil {
			return err
		}
		_, err = s.answer(ctx, t, q, answer, by, "", nil)
		return err
	})
}

func (s *Service) answer(ctx context.Context, t Thread, q Question, answer, by, slackTS string, files []Attachment) (Message, error) {
	if !q.Open() {
		return Message{}, fmt.Errorf("question %d is answered already: %w", q.ID, core.ErrConflict)
	}
	now := s.now()
	q.Answer, q.AnsweredBy, q.AnsweredAt = strings.TrimSpace(answer), by, &now
	if err := s.store.UpdateQuestion(ctx, q); err != nil {
		return Message{}, err
	}
	publish(ctx, core.LiveQuestionUpdated, t.ID, q.ID)
	m := Message{ThreadID: t.ID, Author: Human(by), Text: q.Answer, QuestionID: &q.ID, SlackTS: slackTS, Attachments: files}
	if err := s.addMessage(ctx, &m); err != nil {
		return m, err
	}
	// Another persona may still wait for the person.
	if _, _, open, err := s.openQuestion(ctx, t.ID); err != nil {
		return m, err
	} else if t.State == StateWaitingHuman && !open {
		if err := s.setState(ctx, &t, StateRunning); err != nil {
			return m, err
		}
	}
	return m, s.hooks.QuestionAnswered(ctx, q, m)
}

// Close is the person saying the thread is done.
func (s *Service) Close(ctx context.Context, threadID int64, by string) error {
	return s.commit(ctx, func(ctx context.Context) error {
		t, err := s.store.LockThread(ctx, threadID)
		if err != nil || t.State == StateDone {
			return err
		}
		if err := s.setState(ctx, &t, StateDone); err != nil {
			return err
		}
		m := Message{ThreadID: t.ID, Author: system, Kind: KindNotice, Text: "Closed by " + by + "."}
		if err := s.addMessage(ctx, &m); err != nil {
			return err
		}
		if err := s.hooks.ThreadClosed(ctx, t); err != nil {
			return err
		}
		return s.ended(ctx, t, system, m.Text)
	})
}

// The agent's side, called by runs inside its transactions.

// Started marks the thread as worked on.
func (s *Service) Started(ctx context.Context, threadID int64) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		if t.State == StateQueued {
			return s.setState(ctx, t, StateRunning)
		}
		return nil
	})
}

// Requeued puts an active thread back in line for a new agent.
func (s *Service) Requeued(ctx context.Context, threadID int64, why string) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		if !t.State.Active() {
			return nil
		}
		if err := s.setState(ctx, t, StateQueued); err != nil {
			return err
		}
		return s.addMessage(ctx, &Message{ThreadID: t.ID, Author: system, Kind: KindNotice, Text: why})
	})
}

// SetLead names the persona that leads the thread.
func (s *Service) SetLead(ctx context.Context, threadID int64, persona string) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		t.Lead = persona
		return nil
	})
}

func (s *Service) SetStatus(ctx context.Context, threadID int64, text string) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		t.StatusText = strings.TrimSpace(text)
		return nil
	})
}

// Say posts an agent's message, with an attachment if it has one.
func (s *Service) Say(ctx context.Context, threadID int64, from Author, text string, att *Attachment) (Message, error) {
	m := Message{ThreadID: threadID, Author: from, Text: text}
	if att != nil {
		m.Attachments = []Attachment{*att}
	}
	err := s.commit(ctx, func(ctx context.Context) error { return s.addMessage(ctx, &m) })
	return m, err
}

// Note posts a message from one persona to another: a handoff, a result
// or a note between them.
func (s *Service) Note(ctx context.Context, threadID int64, from Author, to string, kind MessageKind, text string) (Message, error) {
	m := Message{ThreadID: threadID, Author: from, To: to, Kind: kind, Text: text}
	err := s.commit(ctx, func(ctx context.Context) error { return s.addMessage(ctx, &m) })
	return m, err
}

// Ask opens an agent's question; the thread waits for the person.
func (s *Service) Ask(ctx context.Context, threadID, runID int64, callID string, from Author, text string, options []Option) (Question, error) {
	q := Question{ThreadID: threadID, RunID: runID, CallID: callID, Text: text, Options: options}
	err := s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		if err := s.store.CreateQuestion(ctx, &q); err != nil {
			return err
		}
		if err := s.addMessage(ctx, &Message{ThreadID: threadID, Author: from, Text: text, QuestionID: &q.ID}); err != nil {
			return err
		}
		return s.setState(ctx, t, StateWaitingHuman)
	})
	return q, err
}

// Finish is the agent saying it is done.
func (s *Service) Finish(ctx context.Context, threadID int64, from Author, summary string) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		if err := s.addMessage(ctx, &Message{ThreadID: threadID, Author: from, Text: summary}); err != nil {
			return err
		}
		t.StatusText = ""
		if err := s.setState(ctx, t, StateDone); err != nil {
			return err
		}
		return s.ended(ctx, *t, from, summary)
	})
}

// ended tells the thread it was started from what came of it.
func (s *Service) ended(ctx context.Context, t Thread, from Author, what string) error {
	if t.FromThread == 0 {
		return nil
	}
	return s.hooks.ThreadEnded(ctx, t, from, what)
}

// Fail ends an active thread with what went wrong; a new message reopens it.
func (s *Service) Fail(ctx context.Context, threadID int64, why string) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		if !t.State.Active() {
			return nil
		}
		if err := s.setState(ctx, t, StateFailed); err != nil {
			return err
		}
		if err := s.addMessage(ctx, &Message{ThreadID: threadID, Author: system, Text: why + "\nReply in the thread to try again."}); err != nil {
			return err
		}
		return s.ended(ctx, *t, system, why)
	})
}

// Slack links, kept so that the thread can be mirrored and edited.

func (s *Service) LinkSlackThread(ctx context.Context, threadID int64, channel, threadTS string) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		t.SlackChannel, t.SlackThreadTS = channel, threadTS
		return nil
	})
}

func (s *Service) LinkSlackStatus(ctx context.Context, threadID int64, ts string) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		t.SlackStatusTS = ts
		return nil
	})
}

func (s *Service) LinkSlackMessage(ctx context.Context, messageID int64, ts string) error {
	return s.commit(ctx, func(ctx context.Context) error {
		m, err := s.store.GetMessage(ctx, messageID)
		if err != nil {
			return err
		}
		m.SlackTS = ts
		return s.store.UpdateMessage(ctx, m)
	})
}

// Helpers.

func (s *Service) withThread(ctx context.Context, id int64, f func(context.Context, *Thread) error) error {
	return s.commit(ctx, func(ctx context.Context) error {
		t, err := s.store.LockThread(ctx, id)
		if err != nil {
			return err
		}
		before := t
		if err := f(ctx, &t); err != nil {
			return err
		}
		if t == before {
			return nil
		}
		t.UpdatedAt = s.now()
		publish(ctx, core.LiveThreadUpdated, t.ID, t.ID)
		return s.store.UpdateThread(ctx, t)
	})
}

func (s *Service) setState(ctx context.Context, t *Thread, to State) error {
	from := t.State
	if err := t.moveTo(to); err != nil {
		return err
	}
	t.UpdatedAt = s.now()
	publish(ctx, core.LiveThreadUpdated, t.ID, t.ID)
	if err := s.store.UpdateThread(ctx, *t); err != nil || from == to {
		return err
	}
	return s.Record(ctx, Event{ThreadID: t.ID, Kind: EventThreadState, Actor: system.Name, ActorKind: AuthorSystem,
		Summary: fmt.Sprintf("%s → %s", from, to), Data: EventData(map[string]any{"from": from, "to": to})})
}

func (s *Service) addMessage(ctx context.Context, m *Message) error {
	if err := s.store.CreateMessage(ctx, m); err != nil {
		return err
	}
	// The caller's files stay as they were.
	m.Attachments = slices.Clone(m.Attachments)
	for i := range m.Attachments {
		a := &m.Attachments[i]
		a.ThreadID = m.ThreadID
		if err := s.store.CreateAttachment(ctx, m.ID, a); err != nil {
			return err
		}
		*a = a.WithoutData()
	}
	publish(ctx, core.LiveMessageCreated, m.ThreadID, m.ID)
	return s.messageEvent(ctx, *m)
}

// openQuestion is the thread's latest open question and the persona that
// asked it.
func (s *Service) openQuestion(ctx context.Context, threadID int64) (Question, string, bool, error) {
	qs, err := s.store.ListQuestions(ctx, threadID)
	if err != nil {
		return Question{}, "", false, err
	}
	for _, q := range slices.Backward(qs) {
		if !q.Open() {
			continue
		}
		ms, err := s.store.ListMessages(ctx, threadID, 0)
		if err != nil {
			return Question{}, "", false, err
		}
		i := slices.IndexFunc(ms, func(m Message) bool {
			return m.QuestionID != nil && *m.QuestionID == q.ID && m.Author.Kind == AuthorAgent
		})
		asker := ""
		if i >= 0 {
			asker = ms[i].Author.Name
		}
		return q, asker, true, nil
	}
	return Question{}, "", false, nil
}

// names stand for the words of a message that has files only.
func names(files []Attachment) string {
	var ns []string
	for _, f := range files {
		ns = append(ns, f.Name)
	}
	return strings.Join(ns, ", ")
}

// title is the first line of the person's message, shortened.
func title(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	if r := []rune(line); len(r) > 80 {
		line = string(r[:79]) + "…"
	}
	return line
}
