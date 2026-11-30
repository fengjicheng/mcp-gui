package handle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateExportPath(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "nested")
	if err := os.MkdirAll(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := validateExportPath(root, inside, "export.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(inside, "export.txt") {
		t.Fatalf("path = %q", got)
	}

	outside := filepath.Join(filepath.Dir(root), "outside")
	for _, tc := range []struct {
		directory string
		filename  string
	}{
		{directory: outside, filename: "export.txt"},
		{directory: root, filename: "../escape.txt"},
		{directory: root, filename: "sub/export.txt"},
		{directory: root, filename: filepath.Join(root, "absolute.txt")},
		{directory: root, filename: "."},
	} {
		if _, err := validateExportPath(root, tc.directory, tc.filename); err == nil {
			t.Errorf("validateExportPath accepted directory=%q filename=%q", tc.directory, tc.filename)
		}
	}
}

func TestValidateExportPathRejectsExistingFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "existing.txt")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := validateExportPath(root, root, "existing.txt"); err == nil {
		t.Fatal("validateExportPath accepted an existing destination")
	}
}
