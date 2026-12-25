package config

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Text is something uniflow itself tells agents: a Go template that runs
// fill in. uniflow brings each one, the person may change it (ADR 0027).
type Text struct {
	Key   TextKey `json:"key"`
	Title string  `json:"title"`
	// About says when an agent gets it.
	About   string  `json:"about"`
	Fields  []Field `json:"fields"`
	Default string  `json:"default"`
	Text    string  `json:"text"`
	// ChangedAt is nil while it is as uniflow brings it.
	ChangedAt *time.Time `json:"changed_at"`
	Tokens    int64      `json:"tokens"`

	// says is what it has to name for an agent to know what to do.
	says string
	// cases are further values of the fields to try a change with, over
	// their examples.
	cases []map[string]any
}

// Field is what a text can say with {{.Name}}.
type Field struct {
	Name  string `json:"name"`
	About string `json:"about"`
	// Required is one without which agents could not work.
	Required bool `json:"required"`

	example any
}

type TextKey string

const (
	TextTask     TextKey = "task"
	TextThread   TextKey = "thread"
	TextWork     TextKey = "work"
	TextProject  TextKey = "project"
	TextLead     TextKey = "team-lead"
	TextMember   TextKey = "team-member"
	TextOperator TextKey = "operator"
	TextStep     TextKey = "step"
	TextSkills   TextKey = "skills"
	TextDocs     TextKey = "docs"
	TextAlways   TextKey = "always"
	TextMCP      TextKey = "mcp"
	TextNotify   TextKey = "notify"
	TextWaiting  TextKey = "waiting"
)

// ChangedText is a text the person changed, as it is kept.
type ChangedText struct {
	Key       TextKey
	Text      string
	UpdatedAt time.Time
}

// Texts are all of them, in the order a prompt has them.
func (s *Service) Texts(ctx context.Context) ([]Text, error) {
	changed, err := s.store.ListTexts(ctx)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(texts)
	for i := range out {
		t := &out[i]
		t.Text = t.Default
		if at := slices.IndexFunc(changed, func(c ChangedText) bool { return c.Key == t.Key }); at >= 0 {
			t.Text, t.ChangedAt = changed[at].Text, &changed[at].UpdatedAt
		}
		t.Tokens = core.Tokens(t.Text)
	}
	return out, nil
}

// SaveText changes a text, once it says what agents need with every value
// its fields may have. One saved as uniflow brings it is uniflow's again.
func (s *Service) SaveText(ctx context.Context, key TextKey, text string) error {
	i := slices.IndexFunc(texts, func(t Text) bool { return t.Key == key })
	if i < 0 {
		return fmt.Errorf("text %s: %w", key, core.ErrNotFound)
	}
	t := texts[i]
	t.Text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if err := t.check(); err != nil {
		return fmt.Errorf("%s: %w: %w", t.Title, err, core.ErrInvalid)
	}
	return s.keepText(ctx, key, t.Text, t.Text == t.Default)
}

// ResetText takes a text back to what uniflow brings.
func (s *Service) ResetText(ctx context.Context, key TextKey) error {
	return s.keepText(ctx, key, "", true)
}

func (s *Service) keepText(ctx context.Context, key TextKey, text string, asBrought bool) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		var err error
		if asBrought {
			err = s.store.DeleteText(ctx, key)
		} else {
			err = s.store.PutText(ctx, key, text)
		}
		if err != nil {
			return err
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return nil
	})
}

func (t Text) check() error {
	if t.says != "" && !strings.Contains(t.Text, t.says) {
		return fmt.Errorf("it has to name %s", t.says)
	}
	for _, c := range append([]map[string]any{nil}, t.cases...) {
		data := map[string]any{}
		for _, f := range t.Fields {
			data[f.Name] = f.example
		}
		for name, v := range c {
			data[name] = v
		}
		got, err := fill(t, data)
		if err != nil {
			return err
		}
		for _, f := range t.Fields {
			if f.Required && !strings.Contains(got, fmt.Sprint(data[f.Name])) {
				return fmt.Errorf("agents need {{.%s}} in it, %s", f.Name, f.About)
			}
		}
	}
	return nil
}

// Say is what uniflow tells an agent with a text, "" when the person left
// it empty.
func (s *Service) Say(ctx context.Context, key TextKey, data map[string]any) (string, error) {
	ts, err := s.Texts(ctx)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(ts, func(t Text) bool { return t.Key == key })
	if i < 0 {
		return "", fmt.Errorf("text %s: %w", key, core.ErrNotFound)
	}
	got, err := fill(ts[i], data)
	if err != nil {
		return "", fmt.Errorf("%s: %w: %w", ts[i].Title, err, core.ErrInvalid)
	}
	return got, nil
}

func fill(t Text, data map[string]any) (string, error) {
	tpl, err := template.New(string(t.Key)).Option("missingkey=error").Parse(t.Text)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if err := tpl.Execute(&b, data); err != nil {
		return "", err
	}
	return strings.TrimSpace(b.String()), nil
}
