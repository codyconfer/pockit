package ui

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestInlinePanelSanitizesInput(t *testing.T) {
	var out bytes.Buffer
	if err := newInline(nil, &out, true, inlineStyle{}).Panel("Title\n\x1b[2Jinjected", "bad\x1b[31m source\x07\x1b[0m"); err != nil {
		t.Fatal(err)
	}
	panel := out.String()
	if strings.ContainsAny(panel, "\x1b\x07") || !strings.Contains(panel, "bad source") || !strings.Contains(panel, "Title injected") {
		t.Fatalf("unsafe panel: %q", panel)
	}
}

func TestPanelRedirectedAndPlainFallback(t *testing.T) {
	for _, plain := range []bool{false, true} {
		var out bytes.Buffer
		if err := WritePanel(&out, "Title", []string{"one", "two\x1b[31m"}, plain); err != nil {
			t.Fatal(err)
		}
		if out.String() != "one\ntwo\n" || PanelsEnabled(&out, plain) {
			t.Fatalf("decorated redirected output: %q", out.String())
		}
	}
	if err := WritePanel(progressFailWriter{}, "Title", []string{"one"}, false); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("lost panel write error: %v", err)
	}
}

func TestPlainTerminalSafety(t *testing.T) {
	if got := safeText("untrusted\x1b[2J\x07text\n\tend"); got != "untrustedtext\n\tend" {
		t.Fatalf("unsafe text: %q", got)
	}
	var out bytes.Buffer
	if colorEnabled(&out) {
		t.Fatal("color enabled for redirected output")
	}
}
