package bridge

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// File reads a file of the sandbox a run's agent works in, no larger than
// a picture may be.
func (b *Bridge) File(ctx context.Context, runID int64, name string) ([]byte, error) {
	r := b.get(runID)
	if r == nil {
		return nil, fmt.Errorf("run %d is not on this worker", runID)
	}
	if !path.IsAbs(name) {
		return nil, fmt.Errorf("%q is not an absolute path", name)
	}
	e, ok := b.env(ctx, r.spec.Env)
	if !ok || e.Sandbox == "" {
		return nil, fmt.Errorf("env %s has no sandbox to read %s from", r.spec.Env, name)
	}
	data, err := b.Read(ctx, e.Sandbox, name)
	switch {
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", name, err)
	case len(data) == 0:
		return nil, fmt.Errorf("%s is empty", name)
	case len(data) > protocol.MaxImage:
		return nil, fmt.Errorf("%s is larger than %d MB", name, protocol.MaxImage>>20)
	}
	return data, nil
}

// sandboxFile reads a file through sbx, as the agent's user, and one byte
// more than a picture may have, to tell a larger one.
func sandboxFile(ctx context.Context, sandbox, name string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sbx", "exec", sandbox, "--", "head", "-c", strconv.Itoa(protocol.MaxImage+1), "--", name)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		if said := strings.TrimSpace(errs.String()); said != "" {
			return nil, fmt.Errorf("%s", said)
		}
		return nil, err
	}
	return out.Bytes(), nil
}
