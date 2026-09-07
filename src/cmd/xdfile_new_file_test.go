package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCreateFilePathCreatesEmptyFileWithoutOverwriting(t *testing.T) {
	target := filepath.Join(t.TempDir(), "new-file.txt")
	if err := xdfileCreateFilePath(target); err != nil {
		t.Fatalf("create file: %v", err)
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat created file: %v", err)
	}
	if info.IsDir() {
		t.Fatal("created path is a directory")
	}
	if info.Size() != 0 {
		t.Fatalf("created file size = %d, want 0", info.Size())
	}

	if err := xdfileCreateFilePath(target); !errors.Is(err, os.ErrExist) {
		t.Fatalf("create existing file error = %v, want os.ErrExist", err)
	}
}

func TestF6OpensNewFileDialog(t *testing.T) {
	m := &xdfileModel{}
	_, handled := m.handleGlobalKey(tea.KeyMsg{Type: tea.KeyF6})
	if !handled {
		t.Fatal("F6 was not handled")
	}
	if m.modal.Action != xdfileActionModalNewFile {
		t.Fatalf("F6 modal action = %q, want %q", m.modal.Action, xdfileActionModalNewFile)
	}
	if m.modal.Title != "Create File" {
		t.Fatalf("F6 modal title = %q, want Create File", m.modal.Title)
	}
}
