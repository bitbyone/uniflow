package runs

import (
	"context"
	"fmt"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// Attachment is a file of a thread that a run on a worker may open: of its
// own task, or of the one that was started from. A company agent, who reads
// every task, may open any.
func (s *Service) Attachment(ctx context.Context, workerID string, runID, id int64) (tasks.Attachment, error) {
	r, err := s.active(ctx, workerID, runID)
	if err != nil {
		return tasks.Attachment{}, err
	}
	a, err := s.Tasks.Attachment(ctx, id)
	if err != nil {
		return tasks.Attachment{}, err
	}
	t, err := s.Tasks.Get(ctx, r.TaskID)
	if err != nil {
		return tasks.Attachment{}, err
	}
	if a.TaskID == t.ID || (t.FromTask != 0 && a.TaskID == t.FromTask) {
		return a, nil
	}
	p, err := s.Projects.Get(ctx, t.ProjectID)
	if err != nil {
		return tasks.Attachment{}, err
	}
	if !p.Room {
		return tasks.Attachment{}, fmt.Errorf("attachment %d is not in your thread: %w", id, core.ErrNotFound)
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
