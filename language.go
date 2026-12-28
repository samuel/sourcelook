package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// language is a language that a file can be highlighted as.
type language struct {
	name  string // shown in the title
	lexer string // name of the Chroma lexer, or empty to only highlight comments that start with a semicolon
	// listing is whether lines start with an address and machine code, as in a disassembly.
	listing bool
	// detect returns the language of a file whose type doesn't determine it. It's optional.
	detect func(path, src string) language
}

var (
	z80 = language{name: "Z80 Assembly", lexer: "Z80 Assembly"}
	x86 = language{name: "x86 Assembly", lexer: "NASM"}
	// Chroma has no lexer for CHIP-8.
	chip8 = language{name: "CHIP-8 Assembly"}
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
		return assemblyLexer(lexer, l.listing)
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

// listingPrefix matches the address and machine code at the start of a line in a listing. Bytes that are
// separated by one space have to end with a wider gap, so that DB isn't taken for a byte.
const listingPrefix = `^[ \t]*[0-9a-f]{4,16}(?::[0-9a-f]{4,8})?:?[ \t]+` +
	`(?:[0-9a-f]{2})+(?:(?: [0-9a-f]{2})+(?:\t|  )|[ \t]|$)[ \t]*`

// assemblyLexer returns a copy of one of Chroma's assembly lexers in which keywords don't match the start of a
// longer word. They would otherwise highlight the "c" in "counter".
func assemblyLexer(lexer chroma.Lexer, listing bool) (chroma.Lexer, error) {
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
	if listing {
		rules["root"] = slices.Insert(rules["root"], 0, chroma.Rule{Pattern: listingPrefix, Type: chroma.Comment})
	}
	return chroma.NewLexer(re.Config(), func() chroma.Rules { return rules })
}

var (
	lineRE    = regexp.MustCompile(`(?m)^[ \t]*\S`)
	listingRE = regexp.MustCompile(`(?im)` + listingPrefix)
)

// Each pattern matches one line, which can start with a label.
var (
	z80RE = regexp.MustCompile(`(?im)^[ \t]*(?:[\w.$@]+:?[ \t]+)?(?:` +
		`ld[ \t]+(?:[(\[]|(?:[abcdehl]|hl|bc|de|sp|ix|iy)[ \t]*,|[ir][ \t]*,[ \t]*a\b)|` +
		`(?:push|pop)[ \t]+(?:af|bc|de|hl|ix|iy)\b|` +
		`(?:ldir|lddr|cpir|exx)[ \t]*(?:;|\r?$))`)
	x86RE = regexp.MustCompile(`(?im)^[ \t]*(?:[\w.$@]+:?[ \t]+)?[a-z]+[ \t]+[^;"'\n]*` +
		`\b(?:[er]?[abcd]x|[er](?:[sd]i|[sb]p)|r(?:8|9|1[0-5])d|[xy]mm\d+)\b`)
	// Only instructions that aren't valid for a Z80, which also has "ld".
	chip8RE = regexp.MustCompile(`(?im)^[ \t]*(?:[\w.$@]+:?[ \t]+)?(?:` +
		`(?:ld|add|se|sne|rnd|drw)[ \t]+v[0-9a-f][ \t]*,|sknp?[ \t]+v[0-9a-f]\b)`)
)

// detectAssembly guesses the processor of assembly source from its instructions and registers.
func detectAssembly(_, src string) language {
	src = src[:min(len(src), 64<<10)]
	listing := 2*len(listingRE.FindAllStringIndex(src, -1)) > len(lineRE.FindAllStringIndex(src, -1))
	if listing {
		src = listingRE.ReplaceAllString(src, "")
	}
	lang := detectProcessor(src)
	lang.listing = listing
	return lang
}

func detectProcessor(src string) language {
	chip8Lines := len(chip8RE.FindAllStringIndex(src, -1))
	z80Lines := len(z80RE.FindAllStringIndex(src, -1))
	x86Lines := len(x86RE.FindAllStringIndex(src, -1))
	switch {
	case chip8Lines > z80Lines && chip8Lines > 4*x86Lines:
		return chip8
	case z80Lines > 4*x86Lines:
		return z80
	case x86Lines > 4*z80Lines:
		return x86
	}
	return language{name: "Assembly"}
}

// detectConfig returns the language of a file with the type that Xcode gives to .toml, .cfg, and .config files.
func detectConfig(path, src string) language {
	switch {
	case strings.EqualFold(filepath.Ext(path), ".toml"):
		return language{name: "TOML", lexer: "TOML"}
	case strings.HasPrefix(strings.TrimSpace(src), "<"):
		return language{name: "XML", lexer: "XML"}
	}
	return language{name: "INI", lexer: "INI"}
}
