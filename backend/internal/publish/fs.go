package publish

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FS publishes files under a root directory. Cache-Control is ignored.
type FS struct {
	Root string
}

var _ Publisher = FS{}

// Put writes body to Root/path atomically: readers see the old file or the new one,
// never a partial write.
func (f FS) Put(ctx context.Context, path string, body []byte, _ string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !filepath.IsLocal(filepath.FromSlash(path)) || strings.Contains(path, `\`) {
		return fmt.Errorf("put %q: path must be relative and inside the root", path)
	}
	dst := filepath.Join(f.Root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("put %s: %w", path, err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+".*.tmp")
	if err != nil {
		return fmt.Errorf("put %s: %w", path, err)
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // no-op once renamed

	if _, err := tmp.Write(body); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("put %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("put %s: %w", path, err)
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return fmt.Errorf("put %s: %w", path, err)
	}
	if err := os.Rename(tmp.Name(), dst); err != nil {
		return fmt.Errorf("put %s: %w", path, err)
	}
	return nil
}
