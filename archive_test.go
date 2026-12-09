package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

type zipEntry struct{ name, body string }

func writeZip(t *testing.T, entries []zipEntry) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "in.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtractStripsTopLevelFolder(t *testing.T) {
	src := writeZip(t, []zipEntry{{"top/a.txt", "alpha"}, {"top/sub/b.txt", "beta"}})
	out := t.TempDir()
	if err := Extract(src, out); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"a.txt": "alpha", "sub/b.txt": "beta"} {
		got, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, %v; want %q", name, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "top")); !os.IsNotExist(err) {
		t.Fatalf("top-level folder was not stripped")
	}
}
