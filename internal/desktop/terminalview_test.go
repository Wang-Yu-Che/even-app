package desktop

import (
	"even-glasses/internal/desktop/textwidth"
	"strings"
	"testing"
)

func TestCompactTerminalPrompt(t *testing.T) {
	cases := map[string]string{
		" wangyuche@Macbook-Pro  ~ ❯":                            "~ >",
		" wangyuche@Macbook-Pro  ~/Project/wych ❯ go test ./...": "~/Project/wych > go test ./...",
		"wangyuche@Macbook-Pro even-app % git status":              "even-app % git status",
		"root@server:~# ls -a":                                     "~ # ls -a",
		"deploy@server:/var/www$ echo 'hello'":                     "/var/www $ echo 'hello'",
		"git clone user@host:repo":                                 "git clone user@host:repo",
		"Last login: user@host":                                    "Last login: user@host",
	}
	for input, want := range cases {
		if got := compactTerminalPrompt(input); got != want {
			t.Errorf("compactTerminalPrompt(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestTerminalPageUsesCompactPrompts(t *testing.T) {
	frame := "[本地终端]\n wangyuche@Macbook-Pro  ~ ❯ echo test\ntest\n wangyuche@Macbook-Pro  ~ ❯"
	got, _ := terminalPageText(frame, "")
	if strings.Contains(got, "wangyuche@Macbook-Pro") || !strings.Contains(got, "~ > echo test\ntest\n~ >") {
		t.Fatalf("unexpected terminal page: %q", got)
	}
}

func TestTerminalSuggestionLayer(t *testing.T) {
	frame := "[本地终端]\n wangyuche@Macbook-Pro  ~ ❯ ls"
	text, layers := terminalPageText(frame, "s")
	if !strings.HasSuffix(text, "~ > l") || len(layers) != 1 || layers[0].Content != "s" || *layers[0].TextColor != 1 {
		t.Fatalf("unexpected suggestion layout: %q, %+v", text, layers)
	}
	if layers[0].Geometry.X != terminalPageInset+textwidth.JoinWidth("~ > l", "s") {
		t.Fatal("suggestion does not begin after typed input")
	}
	accepted, layers := terminalPageText(frame, "")
	if !strings.HasSuffix(accepted, "~ > ls") || len(layers) != 0 {
		t.Fatal("accepted suggestion must use normal text")
	}
}

func TestTerminalSuggestionWrapsWithinScreen(t *testing.T) {
	typed := strings.Repeat("a", 47)
	hint := strings.Repeat("b", 100)
	frame := "[本地终端]\n wangyuche@Macbook-Pro  ~ ❯ " + typed + hint
	text, layers := terminalPageText(frame, hint)
	if !strings.Contains(text, typed[:40]) || len(layers) == 0 || len(layers) > 2 {
		t.Fatalf("unexpected wrapped input or layers: %q, %+v", text, layers)
	}
	for _, layer := range layers {
		if layer.Geometry.X+layer.Geometry.Width > terminalPageWidth || layer.Geometry.Y+layer.Geometry.Height > 288 {
			t.Fatalf("layer outside lens: %+v", layer)
		}
	}
}

func TestTerminalLayerUpdateUsesSmallestNativeWrite(t *testing.T) {
	_, before := terminalPageText("[本地终端]\n~ > ls", "s")
	_, after := terminalPageText("[本地终端]\n~ > la", "a")
	name, text, id, unchanged := terminalLayerUpdate("~ > l", "~ > l", before, after)
	if !unchanged || id != 2 || name != after[0].Name || text != "a" {
		t.Fatalf("expected suggestion-only update: %q %q %d %t", name, text, id, unchanged)
	}
	_, _, _, unchanged = terminalLayerUpdate("~ > l", "~ > la", before, nil)
	if unchanged {
		t.Fatal("accepting a suggestion must remove the old text layer")
	}
}

func TestTerminalSuggestionUsesPretextKerning(t *testing.T) {
	// Values measured with @evenrealities/pretext 0.1.4.
	for _, sample := range []struct {
		normal, hint string
		width        int
	}{
		{"~ > l", "s", 40},
		{"~/Project/wych > c", "d", 165},
		{"~/Project/wych > git", " status", 176},
		{"~ > AV", "A", 58},
	} {
		if got := textwidth.JoinWidth(sample.normal, sample.hint); got != sample.width {
			t.Errorf("join width for %q + %q = %d, want %d", sample.normal, sample.hint, got, sample.width)
		}
		_, layers := terminalPageText("[local]\n"+sample.normal+sample.hint, sample.hint)
		if len(layers) != 1 || layers[0].Geometry.X != terminalPageInset+sample.width || layers[0].Content != sample.hint {
			t.Fatalf("suggestion layer is not adjacent for %q + %q: %+v", sample.normal, sample.hint, layers)
		}
	}
	if width := textwidth.TextWidth("中"); width != 20 {
		t.Fatalf("CJK width = %d", width)
	}
}
