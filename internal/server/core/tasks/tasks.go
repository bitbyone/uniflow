// Package tasks holds tasks and their thread: messages, the agent's open
// questions, attachments. A task is one Slack thread.
package tasks

import (
	"context"
	"encoding/json"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

var errConflict = core.ErrConflict

type Task struct {
	ID         int64  `json:"id"`
	ProjectID  int64  `json:"project_id"`
	Title      string `json:"title"`
	State      State  `json:"state"`
	StatusText string `json:"status_text"`
	// Lead is the persona that leads the task; the others of the
	// project's team take part as it brings them in.
	Lead string `json:"lead"`
	// Flow is the project's flow the task runs, "free" when its lead
	// decides, "" until it starts.
	Flow      string `json:"flow"`
	CreatedBy string `json:"created_by"`
	// FromTask is the room's task a company agent started it from, 0 for
	// one the person began. How it ends is told there.
	FromTask      int64     `json:"from_task"`
	SlackChannel  string    `json:"slack_channel"`
	SlackThreadTS string    `json:"slack_thread_ts"`
	SlackStatusTS string    `json:"slack_status_ts"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type AuthorKind string

const (
	AuthorAgent  AuthorKind = "agent"
	AuthorHuman  AuthorKind = "human"
	AuthorSystem AuthorKind = "system"
)

// Author is who a message is from, as Slack and the web UI show it.
type Author struct {
	Kind        AuthorKind `json:"kind"`
	Name        string     `json:"name"`
	DisplayName string     `json:"display_name"`
	Icon        string     `json:"icon"`
	Face        string     `json:"face,omitempty"`
}

var system = Author{Kind: AuthorSystem, Name: "uniflow", DisplayName: "uniflow", Icon: ":factory:"}

// System is uniflow itself, saying what happened.
func System() Author { return system }

// Human is a person, by the name Slack or the web UI knows them by.
func Human(name string) Author {
	return Author{Kind: AuthorHuman, Name: name, DisplayName: name}
}

type Message struct {
	ID     int64  `json:"id"`
	TaskID int64  `json:"task_id"`
	Author Author `json:"author"`
	Text   string `json:"text"`
	// Attachments are its files, without their data.
	Attachments []Attachment `json:"attachments"`
	QuestionID  *int64       `json:"question_id"`
	// To is the persona the message is for, "" for the thread: the person
	// and the lead.
	To        string      `json:"to"`
	Kind      MessageKind `json:"kind"`
	SlackTS   string      `json:"slack_ts"`
	CreatedAt time.Time   `json:"created_at"`
}

// MessageKind is what a message between personas is: a persona brought
// in, what one did, or a note from one to another. Slack shows the first
// two; notes only the web UI does.
type MessageKind string

const (
	KindPlain   MessageKind = ""
	KindHandoff MessageKind = "handoff"
	KindResult  MessageKind = "result"
	KindNote    MessageKind = "note"
)

// Question is an agent's ask_human, open until the person answers.
type Question struct {
	ID         int64      `json:"id"`
	TaskID     int64      `json:"task_id"`
	RunID      int64      `json:"run_id"`
	CallID     string     `json:"call_id"`
	Text       string     `json:"text"`
	Options    []Option   `json:"options"`
	Answer     string     `json:"answer"`
	AnsweredBy string     `json:"answered_by"`
	AnsweredAt *time.Time `json:"answered_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (q Question) Open() bool { return q.AnsweredAt == nil }

// Detailed reports whether an option says more than its label.
func (q Question) Detailed() bool {
	return slices.ContainsFunc(q.Options, func(o Option) bool { return o.Detail != "" })
}

// Option is a suggested answer to a question, with what the person should
// know of it where the agent says.
type Option struct {
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
}

// UnmarshalJSON takes an option kept as its label alone, as they were.
func (o *Option) UnmarshalJSON(b []byte) error {
	var label string
	if json.Unmarshal(b, &label) == nil {
		*o = Option{Label: label}
		return nil
	}
	type plain Option
	return json.Unmarshal(b, (*plain)(o))
}

// Attachment is a file of a message: a picture an agent made, or whatever
// a person sent.
type Attachment struct {
	ID     int64  `json:"id"`
	TaskID int64  `json:"task_id"`
	Name   string `json:"name"`
	MIME   string `json:"mime"`
	Size   int    `json:"size"`
	Data   []byte `json:"-"`
}

// pictures are the kinds of picture every browser, Slack and agent shows,
// with the ending of their files.
var pictures = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}

// Picture reports whether everyone can show it as a picture.
func (a Attachment) Picture() bool { return pictures[a.MIME] != "" }

// PictureOf makes an attachment of a picture by its content, as a file's
// name may lie; ok is false for anything else.
func PictureOf(name string, data []byte) (a Attachment, ok bool) {
	mime := http.DetectContentType(data)
	ext, ok := pictures[mime]
	return Attachment{Name: strings.TrimSuffix(name, path.Ext(name)) + ext, MIME: mime, Data: data}, ok
}

// WithoutData is what a message says of an attachment.
func (a Attachment) WithoutData() Attachment {
	a.Size, a.Data = len(a.Data), nil
	return a
}

type Store interface {
	CreateTask(ctx context.Context, t *Task) error
	GetTask(ctx context.Context, id int64) (Task, error)
	// LockTask reads a task and holds it until the transaction ends.
	LockTask(ctx context.Context, id int64) (Task, error)
	UpdateTask(ctx context.Context, t Task) error
	ListTasks(ctx context.Context, f Filter) ([]Task, error)
	TaskBySlackThread(ctx context.Context, channel, threadTS string) (Task, error)

	CreateMessage(ctx context.Context, m *Message) error
	GetMessage(ctx context.Context, id int64) (Message, error)
	UpdateMessage(ctx context.Context, m Message) error
	// ListMessages lists a task's messages with an ID above afterID.
	ListMessages(ctx context.Context, taskID, afterID int64) ([]Message, error)

	CreateQuestion(ctx context.Context, q *Question) error
	LockQuestion(ctx context.Context, id int64) (Question, error)
	UpdateQuestion(ctx context.Context, q Question) error
	ListQuestions(ctx context.Context, taskID int64) ([]Question, error)

	CreateAttachment(ctx context.Context, messageID int64, a *Attachment) error
	GetAttachment(ctx context.Context, id int64) (Attachment, error)

	GetFlowRun(ctx context.Context, taskID int64) (FlowRun, bool, error)
	PutFlowRun(ctx context.Context, f FlowRun) error

	CreateEvent(ctx context.Context, e *Event) error
	// ListEvents lists a task's events with an ID above afterID.
	ListEvents(ctx context.Context, taskID, afterID int64) ([]Event, error)
}

type Filter struct {
	ProjectID int64
	Limit     int
}

// Hooks is how tasks sets the agent side in motion. Implemented by the
// runs slice. Each is called inside the transaction of the change.
type Hooks interface {
	// TaskOpened: a task is new or reopened and needs an agent.
	TaskOpened(ctx context.Context, t Task) error
	// HumanMessage: the person wrote to a task whose agents may be at
	// work.
	HumanMessage(ctx context.Context, t Task, m Message) error
	// Addressee is the persona of the task's project a message starts by
	// naming, "" if none.
	Addressee(ctx context.Context, t Task, text string) (string, error)
	// QuestionAnswered: the agent waiting on q can go on; m is the answer
	// as the person gave it.
	QuestionAnswered(ctx context.Context, q Question, m Message) error
	// TaskClosed: the person ended the task; its agent stops.
	TaskClosed(ctx context.Context, t Task) error
	// TaskEnded: a task started from another is done or failed, with what
	// came of it.
	TaskEnded(ctx context.Context, t Task, from Author, what string) error
}
