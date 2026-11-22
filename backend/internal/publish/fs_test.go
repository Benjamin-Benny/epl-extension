package publish

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFSPut(t *testing.T) {
	root := t.TempDir()
	fs := FS{Root: root}
	ctx := context.Background()

	for _, body := range []string{"first", "second"} {
		if err := fs.Put(ctx, "v1/epl/meta.json", []byte(body), "max-age=1"); err != nil {
			t.Fatalf("Put() error: %v", err)
		}
		got, err := os.ReadFile(filepath.Join(root, "v1", "epl", "meta.json"))
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		if string(got) != body {
			t.Errorf("file = %q, want %q", got, body)
		}
	}

	entries, err := os.ReadDir(filepath.Join(root, "v1", "epl"))
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("dir has %d entries, want 1 (temp files left behind?)", len(entries))
	}
}

func TestFSPutRejectsEscapingPaths(t *testing.T) {
	fs := FS{Root: t.TempDir()}
	for _, path := range []string{"../x.json", "/etc/x.json", ""} {
		if err := fs.Put(context.Background(), path, nil, ""); err == nil {
			t.Errorf("Put(%q) succeeded, want error", path)
		}
	}
}
