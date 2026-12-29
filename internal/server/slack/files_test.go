package slack_test

import (
	"strings"
	"testing"

	goslack "github.com/slack-go/slack"

	"github.com/bitbyone/uniflow/internal/server/slack"
)

func TestFilesOfAMessageComeWithIt(t *testing.T) {
	f := newFixture(t)
	photo := f.api.file("photo.HEIC", "image/heic")
	photo.Thumb1024 = f.api.srv.URL + "/files-pri/photo-small"

	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "It looks wrong", TS: "100.1",
		Files: []goslack.File{f.api.file("page.png", "image/png"), photo}}))
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", TS: "100.2", ThreadTS: "100.1",
		Files: []goslack.File{f.api.file("a.log", "text/plain")}}))

	thread, err := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
	f.must(err)
	ms, _ := f.d.Threads.Messages(f.ctx, thread.ID, 0)
	if len(ms) != 2 || ms[0].Text != "It looks wrong" || ms[1].Text != "a.log" {
		t.Fatalf("messages %+v", ms)
	}
	var got []string
	for _, m := range ms {
		for _, x := range m.Attachments {
			a, err := f.d.Threads.Attachment(f.ctx, x.ID)
			f.must(err)
			got = append(got, a.Name+" "+a.MIME+" "+string(a.Data))
		}
	}
	want := []string{"page.png image/png " + png, "photo.jpg image/jpeg \xff\xd8\xffjpeg", "a.log text/plain it broke"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q", got)
	}
	if len(f.api.whispers) != 0 {
		t.Fatalf("told %v", f.api.whispers)
	}
}

func TestAFileThatCannotBeTakenIsSaid(t *testing.T) {
	f := newFixture(t)
	f.api.noFiles = true
	big := f.api.file("film.mov", "video/quicktime")
	big.Size = 26 << 20

	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "See", TS: "100.1",
		Files: []goslack.File{f.api.file("page.png", "image/png"), big}}))

	thread, err := f.d.Threads.BySlack(f.ctx, "C1", "100.1")
	f.must(err)
	ms, _ := f.d.Threads.Messages(f.ctx, thread.ID, 0)
	for _, said := range []string{ms[0].Text, f.api.whispers[0].Get("text")} {
		if !strings.Contains(said, "page.png (the uniflow app may not read files: add the files:read scope") || !strings.Contains(said, "film.mov (it is larger than 25 MB)") {
			t.Errorf("said %q", said)
		}
	}
	if thread.Title != "See" || len(ms[0].Attachments) != 0 {
		t.Fatalf("thread %q, %+v", thread.Title, ms[0])
	}
}

func TestUniflowCalledIntoAThreadTakesItsFiles(t *testing.T) {
	f := newFixture(t)
	f.room()
	f.api.thread = []string{"page.png"}

	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U1", Text: "<@UBOT> what do you think?", TS: "50.3", ThreadTS: "50.1"}))

	thread, err := f.d.Threads.BySlack(f.ctx, "CR", "50.1")
	f.must(err)
	ms, _ := f.d.Threads.Messages(f.ctx, thread.ID, 0)
	if len(ms[0].Attachments) != 1 || ms[0].Attachments[0].Name != "page.png" || !strings.HasSuffix(ms[0].Text, "Eva: Yes, in January [page.png]") {
		t.Fatalf("first message %+v", ms[0])
	}
}
