package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

//go:embed app.zip
var bundle []byte

func install(base string) (string, error) {
	if err := os.MkdirAll(base, 0700); err != nil {
		return "", err
	}
	z, err := zip.NewReader(bytes.NewReader(bundle), int64(len(bundle)))
	if err != nil {
		return "", err
	}
	// Validate cached content against the embedded guide before use.
	root := filepath.Join(base, "Guide")
	index := filepath.Join(root, "index.html")
	var tag string
	var expected [32]byte
	for _, f := range z.File {
		if f.Name == "index.html" {
			r, e := f.Open()
			if e != nil {
				return "", e
			}
			h := sha256.New()
			_, e = io.Copy(h, r)
			r.Close()
			if e != nil {
				return "", e
			}
			copy(expected[:], h.Sum(nil))
			tag = fmt.Sprintf("2.0-%x", expected)
		}
	}
	if tag == "" {
		return "", fmt.Errorf("missing guide")
	}
	stamp := filepath.Join(root, ".ready")
	marker, _ := os.ReadFile(stamp)
	if string(marker) == tag {
		if info, e := os.Lstat(index); e == nil && info.Mode().IsRegular() {
			f, e := os.Open(index)
			if e == nil {
				h := sha256.New()
				_, e = io.Copy(h, f)
				f.Close()
				if e == nil && bytes.Equal(h.Sum(nil), expected[:]) {
					return index, nil
				}
			}
		}
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	for _, f := range z.File {
		if !filepath.IsLocal(f.Name) {
			return "", fmt.Errorf("unexpected asset path")
		}
		if err = extract(root, f); err != nil {
			return "", err
		}
	}
	if err = os.WriteFile(stamp, []byte(tag), 0600); err != nil {
		return "", err
	}
	return index, nil
}
func extract(root string, f *zip.File) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	dest := filepath.Join(root, f.Name)
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".nf-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, r)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), dest)
}
