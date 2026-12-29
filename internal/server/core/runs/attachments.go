package runs

import (
	"context"
	"fmt"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// Attachment is a file of a thread that a run on a worker may open: of its
// own thread, or of the one that was started from. A company agent, who reads
// every thread, may open any.
func (s *Service) Attachment(ctx context.Context, workerID string, runID, id int64) (threads.Attachment, error) {
	r, err := s.active(ctx, workerID, runID)
	if err != nil {
		return threads.Attachment{}, err
	}
	a, err := s.Threads.Attachment(ctx, id)
	if err != nil {
		return threads.Attachment{}, err
	}
	t, err := s.Threads.Get(ctx, r.ThreadID)
	if err != nil {
		return threads.Attachment{}, err
	}
	if a.ThreadID == t.ID || (t.FromThread != 0 && a.ThreadID == t.FromThread) {
		return a, nil
	}
	p, err := s.Projects.Get(ctx, t.ProjectID)
	if err != nil {
		return threads.Attachment{}, err
	}
	if !p.Room {
		return threads.Attachment{}, fmt.Errorf("attachment %d is not in your thread: %w", id, core.ErrNotFound)
	}
	return a, nil
}

// opened tells an agent where the worker put an attachment for it.
func (s *Service) opened(ctx context.Context, r Run, id int64, path string) (string, error) {
	a, err := s.Attachment(ctx, r.WorkerID, r.ID, id)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s (%s) is at %s. Read it there; the file goes when your session ends, so copy it if the work needs it.", a.Name, a.MIME, path), nil
}
