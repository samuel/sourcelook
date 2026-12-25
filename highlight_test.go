package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	"samuelks.com/quicklook"
)

func setHighlightTime(t *testing.T, d time.Duration) {
	t.Helper()
	old := highlightTime
	highlightTime = d
	t.Cleanup(func() { highlightTime = old })
}

func TestLimits(t *testing.T) {
	setHighlightTime(t, time.Minute) // the race detector makes lexers slow
	line := "var x = 1 // " + strings.Repeat("-", 86) + "\n"
	const keyword = `<span class="kd">var</span>`
	lines := func(size int) string { return strings.Repeat(line, size/len(line)) }
	for _, test := range []struct {
		name, content, title string
		highlighted, notice  bool
	}{
		{"highlighted", lines(maxHighlighted), "Go, 5242 lines, a.go", true, false},
		{"plain", lines(maxHighlighted + 2*len(line)), "Go, 5244 lines, a.go", false, false},
		{"truncated", lines(maxShown + 2*len(line)), "Go, more than 20971 lines, a.go", false, true},
		{"long line", "var x = \"" + strings.Repeat("a", maxHighlighted/2) + "\"", "Go, 1 line, a.go", true, false},
		{"long plain line", strings.Repeat("a", maxShown), "Go, 1 line, a.go", false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := render(t, writeFile(t, "a.go", test.content), goType)
			if p.Title != test.title {
				t.Errorf("title is %q, want %q", p.Title, test.title)
			}
			html := string(p.Data)
			if got := strings.Contains(html, keyword); got != test.highlighted {
				t.Errorf("highlighted is %t, want %t", got, test.highlighted)
			}
			if got := strings.Contains(html, "Only the first 2 MB of this file are shown."); got != test.notice {
				t.Errorf("notice is %t, want %t", got, test.notice)
			}
		})
	}
}

func TestCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := highlight(ctx, languages[goType], "package main"); !errors.Is(err, context.Canceled) {
		t.Errorf("highlight returned %v, want %v", err, context.Canceled)
	}
	if _, err := quicklook.Render(ctx, "testdata/sample.go", goType); !errors.Is(err, context.Canceled) {
		t.Errorf("Render returned %v, want %v", err, context.Canceled)
	}
}

// fakeLexer returns tokens from a function.
type fakeLexer struct {
	chroma.Lexer
	next chroma.Iterator
}

func (l fakeLexer) Tokenise(*chroma.TokeniseOptions, string) (chroma.Iterator, error) {
	return l.next, nil
}

func TestTokenizeStops(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	i := 0
	for name, next := range map[string]chroma.Iterator{
		"stuck": func() chroma.Token {
			<-release
			return chroma.EOF
		},
		"endless": func() chroma.Token {
			i++
			return chroma.Token{Type: chroma.TokenType(i%2 + 1), Value: "a"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
			defer cancel()
			if _, err := tokenize(ctx, fakeLexer{next: next}, ""); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("got error %v, want %v", err, context.DeadlineExceeded)
			}
		})
	}
}

func TestTokenizePanic(t *testing.T) {
	lexer := fakeLexer{next: func() chroma.Token { panic("broken") }}
	if _, err := tokenize(t.Context(), lexer, ""); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("got error %v, want the panic", err)
	}
}

// Backslashes aren't valid in Go, and its lexer takes several seconds for this many.
func TestSlowInput(t *testing.T) {
	setHighlightTime(t, 50*time.Millisecond)
	text := strings.Repeat(`\`, maxHighlighted)
	start := time.Now()
	html, err := highlight(t.Context(), languages[goType], text)
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("took %v with a limit of %v", d, highlightTime)
	}
	if strings.Contains(string(html), `class="err"`) || !strings.Contains(string(html), text) {
		t.Error("the text isn't shown without highlighting")
	}
}
