package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
)

func TestAPictureIsReadFromTheRunsSandbox(t *testing.T) {
	b := New(Identity{}, t.TempDir(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	b.Machine = func(context.Context) protocol.Machine {
		return protocol.Machine{Envs: []protocol.Env{{Name: "dev", Sandbox: "box"}, {Name: "bare"}}}
	}
	b.runs[7] = &run{spec: protocol.RunSpec{RunID: 7, Env: "dev"}}
	b.runs[8] = &run{spec: protocol.RunSpec{RunID: 8, Env: "bare"}}
	files := map[string][]byte{"/work/a.png": []byte("png"), "/work/empty": {}, "/work/big": make([]byte, protocol.MaxImage+1)}
	b.Read = func(_ context.Context, sandbox, path string) ([]byte, error) {
		data, ok := files[path]
		if sandbox != "box" || !ok {
			return nil, errors.New("no such file")
		}
		return data, nil
	}

	if got, err := b.File(context.Background(), 7, "/work/a.png"); err != nil || string(got) != "png" {
		t.Fatalf("%q, %v", got, err)
	}
	for _, x := range []struct {
		run        int64
		path, want string
	}{
		{7, "a.png", "not an absolute path"}, {7, "/work/none", "no such file"}, {7, "/work/empty", "empty"},
		{7, "/work/big", "larger than 10 MB"}, {8, "/work/a.png", "no sandbox"}, {9, "/work/a.png", "not on this worker"},
	} {
		if _, err := b.File(context.Background(), x.run, x.path); err == nil || !strings.Contains(err.Error(), x.want) {
			t.Errorf("run %d %s: %v, want %q", x.run, x.path, err, x.want)
		}
	}
}

func TestTheLargestPictureFitsAMessage(t *testing.T) {
	args, _ := json.Marshal(protocol.PostedImage{Path: "/work/a.png", Data: make([]byte, protocol.MaxImage)})
	b, err := protocol.Encode(protocol.TypeToolCall, protocol.ToolCall{CallID: "7-1", RunID: 7, Tool: protocol.ToolPostImage, Args: args})
	if err != nil || len(b) >= protocol.MaxFrame {
		t.Fatalf("%d bytes, %v", len(b), err)
	}
}
