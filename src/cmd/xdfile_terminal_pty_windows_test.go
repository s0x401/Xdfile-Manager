//go:build windows

package cmd

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestWindowsPTYStreamingCommandDoesNotReportClosedPTYHandle(t *testing.T) {
	events := make(chan tea.Msg, 16)
	stop, _, err := xdfileStartStreamingCommandPTY(t.TempDir(), "echo TestRule", events, 80, 24)
	if err != nil {
		t.Fatalf("start streaming PTY command: %v", err)
	}
	defer stop()

	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case msg, ok := <-events:
			if !ok {
				t.Fatal("PTY command finished without a completion message")
			}
			if done, ok := msg.(xdfileTerminalCommandDoneMsg); ok {
				if done.Err != nil {
					t.Fatalf("successful PTY command returned an error: %v", done.Err)
				}
				return
			}
		case <-timeout.C:
			t.Fatal("timed out waiting for PTY command completion")
		}
	}
}
