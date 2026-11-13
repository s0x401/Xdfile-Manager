//go:build windows

package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	tea "github.com/charmbracelet/bubbletea"
	charmansi "github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/windows"
)

type xdfileConsoleFrameCapture struct {
	Rows         []string
	Mode         uint32
	OriginalMode uint32
	RestoredMode uint32
}

func TestWindowsUnicodeFrameDoesNotScroll(t *testing.T) {
	for _, sample := range []struct {
		name, text string
		fullScreen bool
	}{
		{"ascii", strings.Repeat("long-path/", 20), true},
		{"chinese", strings.Repeat("中文目录/", 30), true},
		{"khmer", strings.Repeat("ខ្មែរ/", 40), true},
		{"colored-khmer", "\x1b[31m" + strings.Repeat("ខ្មែរ/", 40) + "\x1b[0m", true},
		{"inline-ascii", strings.Repeat("long-path/", 20), false},
	} {
		t.Run(sample.name, func(t *testing.T) {
			capture := filepath.Join(t.TempDir(), "screen.json")
			t.Setenv("XDFILE_TEST_FRAME_CAPTURE", capture)
			t.Setenv("XDFILE_TEST_FRAME_TEXT", sample.text)
			t.Setenv("XDFILE_TEST_FRAME_FULLSCREEN", fmt.Sprint(sample.fullScreen))
			backend, process, err := xdfileStartCommandPTYBackend(t.TempDir(), os.Args[0], []string{"-test.run=^TestWindowsUnicodeFrameHelper$"}, 80, 12)
			if err != nil {
				t.Fatal(err)
			}
			defer backend.Close()
			defer process.Kill()
			readDone := make(chan struct{})
			go func() { _, _ = io.Copy(io.Discard, backend); close(readDone) }()
			waitDone := make(chan error, 1)
			go func() {
				state, err := process.Wait()
				if err == nil && !state.Success() {
					err = fmt.Errorf("console helper failed: %s", state)
				}
				waitDone <- err
			}()
			select {
			case err := <-waitDone:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(10 * time.Second):
				_ = process.Kill()
				t.Fatal("timed out capturing an isolated console frame")
			}
			_ = backend.Close()
			<-readDone
			data, err := os.ReadFile(capture)
			if err != nil {
				t.Fatal(err)
			}
			var screen xdfileConsoleFrameCapture
			if err := json.Unmarshal(data, &screen); err != nil {
				t.Fatal(err)
			}
			if len(screen.Rows) != 12 || !strings.HasPrefix(screen.Rows[0], "HEADER") || !strings.HasPrefix(screen.Rows[11], "FOOTER") {
				t.Fatalf("rendering a bounded %s line scrolled/corrupted the frame (mode=%#x):\n%s", sample.name, screen.Mode, strings.Join(screen.Rows, "\n"))
			}
			if sample.fullScreen && screen.Mode&windows.ENABLE_WRAP_AT_EOL_OUTPUT != 0 {
				t.Fatal("full-screen console still has automatic wrapping enabled")
			}
			if !sample.fullScreen && screen.Mode&windows.ENABLE_WRAP_AT_EOL_OUTPUT != screen.OriginalMode&windows.ENABLE_WRAP_AT_EOL_OUTPUT {
				t.Fatal("inline program unexpectedly changed automatic wrapping")
			}
			if screen.RestoredMode != screen.OriginalMode {
				t.Fatalf("output mode was not restored: original=%#x restored=%#x", screen.OriginalMode, screen.RestoredMode)
			}
		})
	}
}

type xdfileUnicodeFrameProbe struct {
	capture, text string
	err           error
}
type xdfileCaptureFrameMsg struct{}

func (m *xdfileUnicodeFrameProbe) Init() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg { return xdfileCaptureFrameMsg{} })
}
func (m *xdfileUnicodeFrameProbe) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(xdfileCaptureFrameMsg); ok {
		m.err = xdfileCaptureCurrentConsole(m.capture)
		return m, tea.Quit
	}
	return m, nil
}
func (m *xdfileUnicodeFrameProbe) View() string {
	rows := make([]string, 12)
	rows[0], rows[11] = "HEADER", "FOOTER"
	rows[8] = charmansi.Truncate(m.text, 79, "")
	return xdfileConstrainFrame(strings.Join(rows, "\n"), 79, 12)
}
func TestWindowsUnicodeFrameHelper(t *testing.T) {
	file := os.Getenv("XDFILE_TEST_FRAME_CAPTURE")
	if file == "" {
		return
	}
	m := &xdfileUnicodeFrameProbe{capture: file, text: os.Getenv("XDFILE_TEST_FRAME_TEXT")}
	var original uint32
	if err := windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &original); err != nil {
		t.Fatal(err)
	}
	options := []tea.ProgramOption{tea.WithoutSignalHandler()}
	if os.Getenv("XDFILE_TEST_FRAME_FULLSCREEN") == "true" {
		options = append(options, tea.WithAltScreen())
	}
	if _, err := tea.NewProgram(m, options...).Run(); err != nil {
		t.Fatal(err)
	}
	if m.err != nil {
		t.Fatal(m.err)
	}
	var restored uint32
	if err := windows.GetConsoleMode(windows.Handle(os.Stdout.Fd()), &restored); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var result xdfileConsoleFrameCapture
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	result.OriginalMode, result.RestoredMode = original, restored
	data, err = json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
}
func xdfileCaptureCurrentConsole(file string) error {
	handle := windows.Handle(os.Stdout.Fd())
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(handle, &info); err != nil {
		return err
	}
	var result xdfileConsoleFrameCapture
	_ = windows.GetConsoleMode(handle, &result.Mode)
	read := windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleOutputCharacterW")
	for y := info.Window.Top; y <= info.Window.Bottom; y++ {
		chars := make([]uint16, int(info.Size.X))
		var count uint32
		position := uint32(uint16(info.Window.Left)) | uint32(uint16(y))<<16
		ok, _, err := read.Call(uintptr(handle), uintptr(unsafe.Pointer(&chars[0])), uintptr(len(chars)), uintptr(position), uintptr(unsafe.Pointer(&count)))
		if ok == 0 {
			return fmt.Errorf("capture console row: %w", err)
		}
		result.Rows = append(result.Rows, strings.TrimRight(windows.UTF16ToString(chars[:count]), " "))
	}
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o600)
}
