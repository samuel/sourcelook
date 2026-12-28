package main

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	"samuelks.com/quicklook"
)

// maxHighlighted is the size of the largest text to highlight, in bytes.
const maxHighlighted = 512 << 10

// highlightTime is how long to wait for a lexer. It's a variable for tests.
var highlightTime = 2 * time.Second

//go:embed preview.html
var previewHTML string

var previewTemplate = template.Must(template.New("preview").Parse(previewHTML))

var formatter = html.New(html.WithClasses(true), html.WithLineNumbers(true), html.TabWidth(4))

// styleSheets returns the CSS for light and dark mode.
var styleSheets = sync.OnceValues(func() ([2]template.CSS, error) {
	var sheets [2]template.CSS
	for i, name := range []string{"github", "github-dark"} {
		var b strings.Builder
		if err := formatter.WriteCSS(&b, styles.Get(name)); err != nil {
			return sheets, err
		}
		sheets[i] = template.CSS(b.String())
	}
	return sheets, nil
})

func preview(ctx context.Context, req *quicklook.Request) (quicklook.Preview, error) {
	src, err := readSource(req.Path)
	if err != nil {
		return nil, err
	}
	lang := languages[req.ContentType]
	if lang.detect != nil {
		lang = lang.detect(req.Path, src.text)
	}
	code, err := highlight(ctx, lang, src.text)
	if err != nil {
		return nil, err
	}
	sheets, err := styleSheets()
	if err != nil {
		return nil, err
	}

	title := fmt.Sprintf("%s, %s, %s", lang.name, lineCount(src), filepath.Base(req.Path))
	var notice string
	if src.truncated {
		notice = fmt.Sprintf("Only the first %d MB of this file are shown.", maxShown>>20)
	}
	var b bytes.Buffer
	if err := previewTemplate.Execute(&b, struct {
		Title, Notice     string
		Light, Dark       template.CSS
		TextSize          string // in pixels
		Wrap, LineNumbers bool
		Code              template.HTML
	}{
		title, notice, sheets[0], sheets[1], textSize.Value(ctx), wrapLines.Value(ctx), lineNumbers.Value(ctx), code,
	}); err != nil {
		return nil, err
	}
	return &quicklook.DataPreview{
		Title:       title,
		ContentType: quicklook.TypeHTML,
		Data:        b.Bytes(),
		Width:       800,
		Height:      800,
	}, nil
}

// highlight returns text as HTML with a class for each kind of token. All of the text is escaped. Text that is
// too large, takes too long, or breaks the lexer has no highlighting.
func highlight(ctx context.Context, lang language, text string) (template.HTML, error) {
	tokens := []chroma.Token{{Type: chroma.Text, Value: text}}
	if len(text) <= maxHighlighted {
		lexer, err := lang.newLexer()
		if err != nil {
			return "", err
		}
		lexCtx, cancel := context.WithTimeout(ctx, highlightTime)
		defer cancel()
		if t, err := tokenize(lexCtx, lexer, text); err == nil {
			tokens = t
		} else if ctx.Err() == nil {
			slog.Warn("Showing plain text", "language", lang.name, "error", err)
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var b strings.Builder
	// The colors come from the style sheets, so the style passed here doesn't matter.
	if err := formatter.Format(&b, styles.Fallback, chroma.Literator(tokens...)); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}

// tokenize returns the tokens in text, or an error as soon as the context is done.
//
// The lexer runs in its own goroutine because it can't be interrupted while it looks for the next token. The
// goroutine ends after that token. Chroma limits the time for each regular expression.
func tokenize(ctx context.Context, lexer chroma.Lexer, text string) ([]chroma.Token, error) {
	type result struct {
		tokens []chroma.Token
		err    error
	}
	done := make(chan result, 1)
	go func() {
		var r result
		defer func() {
			if p := recover(); p != nil {
				r = result{err: fmt.Errorf("lexer panicked: %v", p)}
			}
			done <- r
		}()
		next, err := chroma.Coalesce(lexer).Tokenise(nil, text)
		if err != nil {
			r.err = err
			return
		}
		for t := next(); t != chroma.EOF; t = next() {
			if r.err = ctx.Err(); r.err != nil {
				return
			}
			r.tokens = append(r.tokens, t)
		}
	}()
	select {
	case r := <-done:
		return r.tokens, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func lineCount(src source) string {
	n := strings.Count(src.text, "\n")
	if src.text != "" && !strings.HasSuffix(src.text, "\n") {
		n++
	}
	switch {
	case src.truncated:
		return fmt.Sprintf("more than %d lines", n-1)
	case n == 1:
		return "1 line"
	}
	return fmt.Sprintf("%d lines", n)
}
