package slack

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/slack-go/slack"

	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// maxFile is how large a file of a person's may be, and maxFiles how many
// of a message's, or of the thread uniflow is called into, are taken.
const (
	maxFile  = 25 << 20
	maxFiles = 10
)

var errTooLarge = fmt.Errorf("it is larger than %d MB", maxFile>>20)

// take downloads the files of a person's message. One it cannot have does
// not hold the message up: its writer is told, and the text says so to the
// agent, which would look for it otherwise.
func (a *Adapter) take(ctx context.Context, m Incoming, text string) (string, []threads.Attachment) {
	var got []threads.Attachment
	var lost []string
	for i, f := range m.Files {
		err := fmt.Errorf("only %d are taken at once", maxFiles)
		if i < maxFiles {
			var att threads.Attachment
			if att, err = a.download(ctx, f); err == nil {
				got = append(got, att)
				continue
			}
		}
		a.log.Warn("take a file from Slack", "file", f.ID, "err", err)
		lost = append(lost, fmt.Sprintf("%s (%v)", cmpOr(f.Name, f.Title, "a file"), err))
	}
	if len(lost) == 0 {
		return text, got
	}
	said := "uniflow could not take " + strings.Join(lost, ", ")
	if _, err := a.api.PostEphemeralContext(ctx, m.Channel, m.User, slack.MsgOptionText(said+".", false), slack.MsgOptionTS(cmpOr(m.ThreadTS, m.TS))); err != nil {
		a.log.Warn("tell of a file not taken", "err", err)
	}
	return strings.TrimSpace(text + "\n\n[" + said + "]"), got
}

func (a *Adapter) download(ctx context.Context, f slack.File) (threads.Attachment, error) {
	if f.IsExternal {
		return threads.Attachment{}, errors.New("it is kept outside Slack")
	}
	if f.Size > maxFile {
		return threads.Attachment{}, errTooLarge
	}
	url := cmpOr(f.URLPrivateDownload, f.URLPrivate)
	if f.Mimetype == "image/heic" || f.Mimetype == "image/heif" {
		// An iPhone's photo, which agents cannot see; Slack's own copy they
		// can.
		url = cmpOr(f.Thumb1024, f.Thumb960, f.Thumb720, url)
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	var data limited
	if err := a.api.GetFileContext(ctx, url, &data); err != nil {
		if strings.Contains(err.Error(), "sign-in page") {
			err = errors.New("the uniflow app may not read files: add the files:read scope to it and reinstall it")
		}
		return threads.Attachment{}, err
	}
	name := cmpOr(f.Name, f.Title, "file")
	if att, ok := threads.PictureOf(name, data.Bytes()); ok {
		return att, nil
	}
	return threads.Attachment{Name: name, MIME: cmpOr(f.Mimetype, "application/octet-stream"), Data: data.Bytes()}, nil
}

// limited takes no more than a file may have, whatever Slack said of it.
type limited struct{ bytes.Buffer }

func (l *limited) Write(p []byte) (int, error) {
	if l.Len()+len(p) > maxFile {
		return 0, errTooLarge
	}
	return l.Buffer.Write(p)
}
