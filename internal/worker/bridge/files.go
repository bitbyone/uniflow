package bridge

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// fetchFiles brings a run's files, its skills and documents, from the
// control plane into a directory of their own, "" when it has none. The
// caller removes it.
func (b *Bridge) fetchFiles(ctx context.Context, spec protocol.RunSpec) (string, error) {
	if !spec.Files {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	url := strings.TrimRight(b.id.ServerURL, "/") + strings.Replace(protocol.RunFilesPath, "{id}", strconv.FormatInt(spec.RunID, 10), 1)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+b.id.WorkerID+":"+b.id.Secret)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("the run's files: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the run's files: the control plane says %s", res.Status)
	}
	dir := filepath.Join(b.dir, fmt.Sprintf("run-%d-files", spec.RunID))
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := unpack(res.Body, dir); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("the run's files: %w", err)
	}
	return dir, nil
}

// unpack writes a tar's files under dir, and nothing outside of it.
func unpack(r io.Reader, dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	t := tar.NewReader(r)
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			return fmt.Errorf("%s is not a file", h.Name)
		}
		name := filepath.FromSlash(h.Name)
		if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		f, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, h.FileInfo().Mode().Perm())
		if err != nil {
			return err
		}
		_, err = io.Copy(f, t)
		if err := errors.Join(err, f.Close()); err != nil {
			return fmt.Errorf("%s: %w", h.Name, err)
		}
	}
}
