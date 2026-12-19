package cmd

import (
	"bufio"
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
	master, slave := openPTY(t, width, 24)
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

func TestTerminalPanelOutputModes(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "1")
	inputs := fixtureArgs(t)
	for _, mode := range []string{"panels", "small", "--plain", "--json", "dumb"} {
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
			code, text := terminalRun(t, args, width, mode != "panels")
			if code != Success || strings.Contains(text, "Panel 1/") {
				t.Fatalf("exit %d: %s", code, text)
			}
			if mode == "panels" || mode == "small" {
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
	lines := make(chan string)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(master)
		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	args := append([]string{"sources", "plan"}, fixtureArgs(t)...)
	done := make(chan int, 1)
	go func() { done <- RunWithInput(ctx, args, slave, slave, slave) }()
	var transcript strings.Builder
	waitFor := func(marker string) {
		t.Helper()
		for {
			select {
			case line, ok := <-lines:
				if !ok {
					t.Fatalf("PTY closed before %q: %q", marker, transcript.String())
				}
				transcript.WriteString(line)
				if strings.Contains(line, marker) {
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
	for line := range lines {
		transcript.WriteString(line)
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
