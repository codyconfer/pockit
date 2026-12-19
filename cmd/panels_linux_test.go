package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
)

func openPTY(t *testing.T, width, height uint16) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("PTY unavailable: %v", err)
	}
	t.Cleanup(func() { _ = master.Close() })
	if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	n, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	slave, err := os.OpenFile("/dev/pts/"+strconv.Itoa(n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = slave.Close() })
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: width, Row: height}); err != nil {
		t.Fatal(err)
	}
	return master, slave
}

func terminalRun(t *testing.T, args []string, width uint16, terminalInput bool) (int, string) {
	t.Helper()
	return terminalRunSized(t, args, width, 24, terminalInput)
}

func terminalRunSized(t *testing.T, args []string, width, height uint16, terminalInput bool) (int, string) {
	t.Helper()
	master, slave := openPTY(t, width, height)
	var output bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&output, master)
		close(done)
	}()
	var in io.Reader = strings.NewReader("")
	if terminalInput {
		in = slave
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	code := RunWithInput(ctx, args, in, slave, slave)
	if ctx.Err() != nil {
		t.Fatal("non-interactive command unexpectedly waited for input")
	}
	if err := slave.Close(); err != nil {
		t.Fatal(err)
	}
	<-done
	return code, output.String()
}

func TestTerminalPanelColors(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	args := append([]string{"sources", "validate"}, fixtureArgs(t)...)
	code, text := terminalRun(t, args, 60, false)
	if code != Success || !strings.Contains(text, "48;5;22m") || !strings.Contains(text, "48;2;36;46;59m") {
		t.Fatalf("missing complete and summary surfaces: exit %d %q", code, text)
	}
	if plain := ansi.Strip(text); !strings.Contains(plain, "Complete · 100%") || !strings.Contains(plain, "POCKIT · Results") {
		t.Fatalf("color replaced status or title text: %q", plain)
	}
	code, text = terminalRun(t, []string{"not-a-command", "run"}, 60, false)
	if code != Invalid || !strings.Contains(text, "48;5;58m") {
		t.Fatalf("missing warning surface: exit %d %q", code, text)
	}
}

func TestTerminalPanelOutputModes(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "1")
	inputs := fixtureArgs(t)
	for _, mode := range []string{"panels", "small", "short", "--plain", "--json", "dumb"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "dumb" {
				t.Setenv("TERM", "dumb")
			}
			args := append([]string{"sources", "validate"}, inputs...)
			if strings.HasPrefix(mode, "--") {
				args = append(args, mode)
			}
			width := uint16(40)
			if mode == "small" {
				width = 26
			}
			height := uint16(24)
			if mode == "short" {
				height = 13
			}
			code, text := terminalRunSized(t, args, width, height, mode != "panels")
			if code != Success || strings.Contains(text, "Panel 1/") {
				t.Fatalf("exit %d: %s", code, text)
			}
			if mode == "panels" || mode == "small" || mode == "short" {
				if mode == "panels" && strings.ContainsAny(text, "\x1b") {
					t.Fatalf("non-interactive progress redrew: %q", text)
				}
				if !strings.Contains(text, "POCKIT · Results") || !strings.Contains(text, "Complete · 100%") || !strings.Contains(text, "Catalog valid") {
					t.Fatalf("missing terminal panels: %q", text)
				}
				for _, line := range strings.Split(ansi.Strip(text), "\n") {
					if ansi.StringWidth(strings.TrimSuffix(line, "\r")) > int(width) {
						t.Fatalf("panel exceeded terminal width: %q", line)
					}
				}
				return
			}
			if strings.Contains(text, "\x1b") || strings.Contains(text, "╭") {
				t.Fatalf("controls in %s output: %q", mode, text)
			}
			if mode == "--json" && !json.Valid([]byte(text)) {
				t.Fatalf("decorated JSON on a terminal: %q", text)
			}
		})
	}
}

func TestTerminalInteractiveReport(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "1")
	master, slave := openPTY(t, 60, 18)
	fd := int(slave.Fd())
	before, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	chunks := make(chan string)
	go func() {
		defer close(chunks)
		var buf [4096]byte
		for {
			n, err := master.Read(buf[:])
			if n > 0 {
				select {
				case chunks <- string(buf[:n]):
				case <-ctx.Done():
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	args := append([]string{"sources", "plan", "--show-inactive-panels"}, fixtureArgs(t)...)
	done := make(chan int, 1)
	go func() { done <- RunWithInput(ctx, args, slave, slave, slave) }()
	var transcript strings.Builder
	waitFor := func(marker string) {
		t.Helper()
		start := transcript.Len()
		for {
			select {
			case chunk, ok := <-chunks:
				if !ok {
					t.Fatalf("PTY closed before %q: %q", marker, transcript.String())
				}
				transcript.WriteString(chunk)
				if strings.Contains(transcript.String()[start:], marker) {
					return
				}
			case <-ctx.Done():
				t.Fatalf("timed out waiting for %q: %q", marker, transcript.String())
			}
		}
	}
	waitFor("Panel 1/2")
	if text := transcript.String(); !strings.Contains(text, "Working · 0%") || !strings.Contains(text, "\x1b[5A\x1b[J") || !strings.Contains(text, "Complete · 100%") {
		t.Fatalf("ViewKit progress did not redraw in place: %q", text)
	}
	if _, err := master.WriteString("\t"); err != nil {
		t.Fatal(err)
	}
	waitFor("Panel 2/2")
	resize := func(width, height uint16) {
		t.Helper()
		if err := unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Col: width, Row: height}); err != nil {
			t.Fatal(err)
		}
		// The test PTY is not the process's controlling terminal, so the
		// kernel doesn't send SIGWINCH to this process for the ioctl above.
		if err := unix.Kill(os.Getpid(), unix.SIGWINCH); err != nil {
			t.Fatal(err)
		}
	}
	resize(40, 13)
	waitFor("Resize terminal")
	resize(75, 14)
	waitFor("Panel 2/2")
	if _, err := master.WriteString("q"); err != nil {
		t.Fatal(err)
	}
	select {
	case code := <-done:
		if code != Success {
			t.Fatalf("exit %d: %q", code, transcript.String())
		}
	case <-ctx.Done():
		t.Fatal("q did not exit the report")
	}
	after, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil || *after != *before {
		t.Fatalf("terminal mode not restored: before=%+v after=%+v err=%v", before, after, err)
	}
	if err := slave.Close(); err != nil {
		t.Fatal(err)
	}
	for chunk := range chunks {
		transcript.WriteString(chunk)
	}
	text := transcript.String()
	if !strings.Contains(text, "POCKIT · Results") || !strings.Contains(text, "Unique sources") || !strings.Contains(text, "cache:") || strings.Contains(text, "\x1b[?1049") {
		t.Fatalf("expected an inline viewer with a durable summary: %q", text)
	}
}

func TestTerminalWarningsAndConfigPanels(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "1")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	code, text := terminalRun(t, []string{"config", "init"}, 60, false)
	if code != Success || !strings.Contains(text, "POCKIT · Configuration") || !strings.Contains(text, "config.json") {
		t.Fatalf("configuration panel: exit %d %q", code, text)
	}
	code, text = terminalRun(t, []string{"not-a-command", "run"}, 40, false)
	if code != Invalid || !strings.Contains(text, "POCKIT · Warning") || !strings.Contains(text, "unknown command") {
		t.Fatalf("warning panel: exit %d %q", code, text)
	}
	code, text = terminalRun(t, []string{"config", "schema"}, 40, false)
	if code != Success || !json.Valid([]byte(text)) {
		t.Fatalf("schema must stay undecorated JSON: exit %d %q", code, text)
	}
}
