package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestResources(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Nightfall VR6 • Test")
	start := time.Now()
	idx, err := install(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("Unpack", time.Since(start))
	start = time.Now()
	again, err := install(root)
	if err != nil || idx != again {
		t.Fatal(err)
	}
	t.Log("Cached", time.Since(start))
	err = filepath.WalkDir("ui", func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel("ui", p)
		a, e := os.ReadFile(filepath.Join(filepath.Dir(idx), rel))
		if e != nil {
			return e
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if !bytes.Equal(a, b) {
			t.Fatal(rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTamperedCache(t *testing.T) {
	root := t.TempDir()
	idx, err := install(root)
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(idx)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(idx, []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := install(root); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(idx)
	if err != nil || !bytes.Equal(original, actual) {
		t.Fatal("cache not restored", err)
	}
}
