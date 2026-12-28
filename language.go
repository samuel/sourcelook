package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// language is a language that a file can be highlighted as.
type language struct {
	name  string // shown in the title
	lexer string // name of a lexer in ownLexers or Chroma, or empty to only highlight comments that start with a semicolon
	// listing is whether lines start with an address and machine code, as in a disassembly.
	listing bool
	// detect returns the language of a file whose type doesn't determine it. It's optional.
	detect func(path, src string) language
}

func (l language) newLexer() (chroma.Lexer, error) {
	lexer, ok := ownLexers[l.lexer]
	if !ok {
		lexer = lexers.Get(l.lexer)
		if lexer == nil {
			return nil, fmt.Errorf("no lexer for %q", l.lexer)
		}
	}
	var err error
	switch l.lexer {
	case z80.lexer, x86.lexer:
		lexer, err = wholeWords(lexer)
	case gameBoy.lexer:
		lexer, err = wholeWords(lexer)
		if err == nil {
			lexer, err = withOldGameBoySyntax(lexer)
		}
	}
	if err == nil && l.listing {
		lexer, err = withListing(lexer)
	}
	return lexer, err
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
