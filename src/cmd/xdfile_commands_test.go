package cmd

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestF2MenuDeleteRequiresConfirmation(t *testing.T) {
	m := &xdfileModel{
		openMenu: xdfileActionCommandsMenu,
		layoutPrefs: xdfileLayoutPrefs{Commands: []xdfileCommandItem{
			{Type: xdfileCommandItemTypeCommand, Label: "First", Command: "first"},
			{Type: xdfileCommandItemTypeCommand, Label: "Second", Command: "second"},
		}},
	}

	_, handled := m.handleMenuKey(tea.KeyMsg{Type: tea.KeyDelete})
	if !handled {
		t.Fatal("Delete was not handled by the F2 menu")
	}
	if m.modal.Kind != xdfileModalConfirm {
		t.Fatalf("modal kind = %d, want confirmation", m.modal.Kind)
	}
	if m.modal.Action != xdfileActionDeleteCommandMenuItem {
		t.Fatalf("modal action = %q, want %q", m.modal.Action, xdfileActionDeleteCommandMenuItem)
	}
	if len(m.layoutPrefs.Commands) != 2 {
		t.Fatalf("commands were deleted before confirmation: got %d", len(m.layoutPrefs.Commands))
	}

	m.handleModalKey(tea.KeyMsg{Type: tea.KeyEscape})
	if m.modal.Kind != xdfileModalNone {
		t.Fatalf("modal kind after cancel = %d, want closed", m.modal.Kind)
	}
	if len(m.layoutPrefs.Commands) != 2 {
		t.Fatalf("commands after cancel = %d, want 2", len(m.layoutPrefs.Commands))
	}
}

func TestF2MenuDeleteConfirmationDeletesSelectedItem(t *testing.T) {
	m := &xdfileModel{
		openMenu:   xdfileActionCommandsMenu,
		menuCursor: 1,
		layoutPrefs: xdfileLayoutPrefs{Commands: []xdfileCommandItem{
			{Type: xdfileCommandItemTypeCommand, Label: "First", Command: "first"},
			{Type: xdfileCommandItemTypeCommand, Label: "Second", Command: "second"},
		}},
	}

	m.confirmDeleteSelectedCommandMenuItem()
	m.handleModalKey(tea.KeyMsg{Type: tea.KeyEnter})

	if m.modal.Kind != xdfileModalNone {
		t.Fatalf("modal kind = %d, want closed", m.modal.Kind)
	}
	if len(m.layoutPrefs.Commands) != 1 {
		t.Fatalf("command count = %d, want 1", len(m.layoutPrefs.Commands))
	}
	if got := m.layoutPrefs.Commands[0].Label; got != "First" {
		t.Fatalf("remaining command = %q, want First", got)
	}
}
