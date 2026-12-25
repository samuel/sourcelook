package main

import (
	"fmt"
	"regexp"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// language is a language that a file can be highlighted as.
type language struct {
	name  string // shown in the title
	lexer string // name of the Chroma lexer, or empty to only highlight comments that start with a semicolon
	// detect returns the language of a file whose type doesn't determine it. It's optional.
	detect func(src string) language
}

var (
	z80 = language{name: "Z80 Assembly", lexer: "Z80 Assembly"}
	x86 = language{name: "x86 Assembly", lexer: "NASM"}
)

func (l language) newLexer() (chroma.Lexer, error) {
	if l.lexer == "" {
		return commentLexer, nil
	}
	lexer := lexers.Get(l.lexer)
	if lexer == nil {
		return nil, fmt.Errorf("no lexer for %q", l.lexer)
	}
	if l.lexer == z80.lexer || l.lexer == x86.lexer {
		return wholeWords(lexer)
	}
	return lexer, nil
}

var commentLexer = chroma.MustNewLexer(&chroma.Config{Name: "Comments"}, func() chroma.Rules {
	return chroma.Rules{
		"root": {
			{Pattern: `;[^\n]*`, Type: chroma.CommentSingle},
			{Pattern: `"[^"\n]*"|'[^\n]'`, Type: chroma.Text},
			{Pattern: `[^;"'\n]+|.|\n`, Type: chroma.Text},
		},
	}
})

var letterRE = regexp.MustCompile(`[A-Za-z]`)

// wholeWords returns a copy of a lexer in which keywords don't match the start of a longer word. Chroma's
// assembly lexers would otherwise highlight the "c" in "counter".
func wholeWords(lexer chroma.Lexer) (chroma.Lexer, error) {
	re, ok := lexer.(*chroma.RegexLexer)
	if !ok {
		return nil, fmt.Errorf("lexer %s has no rules", lexer.Config().Name)
	}
	rules, err := re.Rules()
	if err != nil {
		return nil, err
	}
	rules = rules.Clone()
	for _, state := range rules {
		for i, rule := range state {
			t, ok := rule.Type.(chroma.TokenType)
			if ok && (t.InCategory(chroma.Keyword) || t == chroma.NameBuiltin || t == chroma.OperatorWord) &&
				letterRE.MatchString(rule.Pattern) {
				state[i].Pattern = `(?:` + rule.Pattern + `)(?!\w)`
			}
		}
	}
	return chroma.NewLexer(re.Config(), func() chroma.Rules { return rules })
}

// Both patterns match one line, which can start with a label.
var (
	z80RE = regexp.MustCompile(`(?im)^[ \t]*(?:[\w.$@]+:?[ \t]+)?(?:` +
		`ld[ \t]+(?:[(\[]|(?:[abcdehlir]|hl|bc|de|sp|ix|iy)[ \t]*,)|` +
		`(?:push|pop)[ \t]+(?:af|bc|de|hl|ix|iy)\b|` +
		`(?:ldir|lddr|cpir|exx)[ \t]*(?:;|\r?$))`)
	x86RE = regexp.MustCompile(`(?im)^[ \t]*(?:[\w.$@]+:?[ \t]+)?[a-z]+[ \t]+[^;"'\n]*` +
		`\b(?:[er]?[abcd]x|[er](?:[sd]i|[sb]p)|r(?:8|9|1[0-5])d|[xy]mm\d+)\b`)
)

// detectAssembly guesses the processor of assembly source from its instructions and registers.
func detectAssembly(src string) language {
	src = src[:min(len(src), 64<<10)]
	z80Lines := len(z80RE.FindAllStringIndex(src, -1))
	x86Lines := len(x86RE.FindAllStringIndex(src, -1))
	switch {
	case z80Lines > 4*x86Lines:
		return z80
	case x86Lines > 4*z80Lines:
		return x86
	}
	return language{name: "Assembly"}
}
