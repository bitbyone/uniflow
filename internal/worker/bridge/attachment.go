package bridge

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/runner"
)

// Attachment puts a file of a run's thread beside the repositories its
// agent works in, and says where. It goes with the run's unibox task.
func (b *Bridge) Attachment(ctx context.Context, runID, id int64) (string, error) {
	r := b.get(runID)
	if r == nil {
		return "", fmt.Errorf("run %d is not on this worker", runID)
	}
	e, ok := b.env(ctx, r.spec.Env)
	if !ok || e.Sandbox == "" {
		return "", fmt.Errorf("env %s has no sandbox to put attachment %d in", r.spec.Env, id)
	}
	name, data, err := b.fetchAttachment(ctx, runID, id)
	if err != nil {
		return "", err
	}
	at := path.Join(runner.TaskDir(r.spec), "attachments", fmt.Sprintf("%d-%s", id, fileName(name)))
	if err := b.Write(ctx, e.Sandbox, at, data); err != nil {
		return "", fmt.Errorf("write %s: %w", at, err)
	}
	return at, nil
}

func (b *Bridge) fetchAttachment(ctx context.Context, runID, id int64) (string, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	at := strings.NewReplacer("{id}", strconv.FormatInt(runID, 10), "{attachment}", strconv.FormatInt(id, 10)).Replace(protocol.RunAttachmentPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(b.id.ServerURL, "/")+at, nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+b.id.WorkerID+":"+b.id.Secret)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("attachment %d: %w", id, err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return "", nil, fmt.Errorf("there is no attachment %d in your thread", id)
	}
	if res.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("attachment %d: the control plane says %s", id, res.Status)
	}
	_, params, _ := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return "", nil, fmt.Errorf("attachment %d: %w", id, err)
	}
	return params["filename"], data, nil
}

// fileName is a name a person gave a file as one that is safe to write and
// to use in a shell.
func fileName(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("._-", r) {
			return r
		}
		return '-'
	}, name)
	// The end has what kind of file it is.
	if r := []rune(name); len(r) > 60 {
		name = string(r[len(r)-60:])
	}
	return strings.TrimLeft(name, ".-")
}

// writeSandboxFile writes a file through sbx, as the agent's user.
func writeSandboxFile(ctx context.Context, sandbox, name string, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sbx", "exec", "-i", sandbox, "--", "sh", "-c", `mkdir -p "$(dirname "$1")" && cat > "$1"`, "sh", name)
	cmd.Stdin = bytes.NewReader(data)
	if out, err := cmd.CombinedOutput(); err != nil {
		if said := strings.TrimSpace(string(out)); said != "" {
			return fmt.Errorf("%s", said)
		}
		return err
	}
	return nil
}
