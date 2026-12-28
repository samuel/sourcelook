package main

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/alecthomas/chroma/v2"
)

var (
	z80     = language{name: "Z80 Assembly", lexer: "Z80 Assembly"}
	gameBoy = language{name: "Game Boy Assembly", lexer: "RGBDS Assembly"}
	x86     = language{name: "x86 Assembly", lexer: "NASM"}
	mos6502 = language{name: "6502 Assembly", lexer: "6502"}
	// There's no lexer for CHIP-8.
	chip8 = language{name: "CHIP-8 Assembly"}
)

// hashComments is the name of a lexer that only highlights comments that start with a number sign.
const hashComments = "Number sign comments"

// ownLexers are the lexers that Chroma doesn't have.
var ownLexers = map[string]chroma.Lexer{
	"":           newCommentLexer(";"),
	hashComments: newCommentLexer("#"),
	"6502": newAssemblyLexer("6502",
		// The 65C02 and 65816 have the same instructions and more.
		`adc|and|asl|bcc|bcs|beq|bit|bmi|bne|bpl|bra|brk|brl|bvc|bvs|clc|cld|cli|clv|cmp|cop|cpx|cpy|dec|dex|dey|`+
			`eor|inc|inx|iny|jml|jmp|jsl|jsr|lda|ldx|ldy|lsr|mvn|mvp|nop|ora|pea|pei|per|pha|phb|phd|phk|php|phx|`+
			`phy|pla|plb|pld|plp|plx|ply|rep|rol|ror|rti|rtl|rts|sbc|sec|sed|sei|sep|sta|stp|stx|sty|stz|tax|tay|`+
			`tcd|tcs|tdc|trb|tsb|tsc|tsx|txa|txs|txy|tya|tyx|wai|wdm|xba|xce|(?:bb[rs]|[rs]mb)[0-7]`,
		`a|x|y|s`),
}

// newCommentLexer returns a lexer that only highlights comments, for assembly source of an unknown processor.
// Comments start with the marker, two slashes, or an asterisk in the first column.
func newCommentLexer(marker string) chroma.Lexer {
	return chroma.MustNewLexer(&chroma.Config{Name: "Comments"}, func() chroma.Rules {
		return chroma.Rules{
			"root": {
				{Pattern: `^[ \t]*` + preprocessor, Type: chroma.Text},
				{Pattern: `^\*(?![ \t]*=)[^\n]*`, Type: chroma.CommentSingle}, // "* = $C000" sets the address
				{Pattern: `(?:` + marker + `|//)[^\n]*`, Type: chroma.CommentSingle},
				{Pattern: `/\*(?:.|\n)*?\*/`, Type: chroma.CommentMultiline},
				{Pattern: `"(?:\\.|[^"\\\n])*"|"[^"\n]*"|'\\?[^\n]'`, Type: chroma.Text},
				{Pattern: `[^;#/"'\n]+|.|\n`, Type: chroma.Text},
			},
		}
	})
}

// preprocessor matches a directive of the C preprocessor.
const preprocessor = `#(?:define|elif|else|endif|error|if|ifdef|ifndef|include|line|pragma|undef|warning)\b`

// directives are common to many assemblers. Those that start with a period or an exclamation mark can have any
// name when they're indented.
const directives = `[.!](?:addr|align|asc|ascii|asciiz|bank|base|bin|block|bss|byte|code|data|db|dbyt|def|define|` +
	`ds|dsb|dsw|dw|else|elseif|elif|end|ende|endif|endm|endmacro|endp|endproc|ends|endscope|enum|equ|error|export|` +
	`exportzp|feature|fill|global|globalzp|if|ifdef|ifndef|import|importzp|incbin|include|inesprg|ineschr|inesmap|` +
	`inesmir|list|local|macro|nolist|org|pad|proc|ramsection|res|rept|rs|rsset|scope|section|segment|set|text|to|` +
	`undef|word|zeropage|zp)|` +
	`align|dc(?:\.[bwl])?|db|ds(?:\.[bwl])?|dsb|dsw|dw|dfb|dfs|endif|endm|equ|hex|incbin|incsrc|include|macro|org|` +
	`processor|rept|repend|seg(?:\.u)?|subroutine`

// newAssemblyLexer returns a lexer for assembly source, where a line has an optional label, an instruction or
// directive, and operands. Instructions and registers are regular expressions.
func newAssemblyLexer(name, instructions, registers string) chroma.Lexer {
	const symbol = `(?:[.@!]\w|[A-Za-z_?])[\w?]*`
	config := &chroma.Config{Name: name, CaseInsensitive: true}
	return chroma.MustNewLexer(config, func() chroma.Rules {
		return chroma.Rules{
			"common": {
				{Pattern: `;[^\n]*|//[^\n]*`, Type: chroma.CommentSingle},
				{Pattern: `/\*(?:.|\n)*?\*/`, Type: chroma.CommentMultiline},
				{Pattern: `[ \t]+`, Type: chroma.Text},
			},
			"root": {
				{Pattern: `^[ \t]*#[a-z]\w*`, Type: chroma.CommentPreproc, Mutator: chroma.Push("operands")},
				chroma.Include("common"),
				{Pattern: `\n`, Type: chroma.Text},
				{Pattern: symbol + `:(?!=)`, Type: chroma.NameLabel},
				{Pattern: `(?:` + instructions + `)(?:\.[abwlz])?(?![\w.])`, Type: chroma.Keyword, Mutator: chroma.Push("operands")},
				{Pattern: `(?:` + directives + `)(?!\w)|(?<=[ \t])[.!][a-z]\w*`, Type: chroma.NameBuiltin, Mutator: chroma.Push("operands")},
				{Pattern: `^` + symbol, Type: chroma.NameLabel},
				{Pattern: symbol, Type: chroma.Text, Mutator: chroma.Push("operands")}, // a macro
				chroma.Default(chroma.Push("operands")),
			},
			"operands": {
				{Pattern: `\n`, Type: chroma.Text, Mutator: chroma.Pop(1)},
				chroma.Include("common"),
				{Pattern: `"[^"\n]*"?`, Type: chroma.LiteralString},
				{Pattern: `'[^'\n]*'|'[^\n]`, Type: chroma.LiteralString},
				{Pattern: `(?:\$|0x)[0-9a-f]+|[0-9][0-9a-f]*h(?!\w)`, Type: chroma.LiteralNumberHex},
				{Pattern: `%[01]+|[01]+b(?!\w)`, Type: chroma.LiteralNumberBin},
				{Pattern: `[0-9]+`, Type: chroma.LiteralNumberInteger},
				{Pattern: `(?:` + registers + `)(?!\w)`, Type: chroma.NameBuiltin},
				{Pattern: symbol, Type: chroma.Text},
				{Pattern: `[-+*/%&|^~<>=!]+`, Type: chroma.Operator},
				{Pattern: `[#,()\[\]{}:.@\\$]`, Type: chroma.Punctuation},
				{Pattern: `.`, Type: chroma.Text},
			},
		}
	})
}

var letterRE = regexp.MustCompile(`[A-Za-z]`)

// wholeWords returns a copy of one of Chroma's assembly lexers in which keywords don't match the start of a
// longer word. They would otherwise highlight the "c" in "counter".
func wholeWords(lexer chroma.Lexer) (chroma.Lexer, error) {
	return changeRules(lexer, func(rules chroma.Rules) {
		for _, state := range rules {
			for i, rule := range state {
				t, ok := rule.Type.(chroma.TokenType)
				if ok && (t.InCategory(chroma.Keyword) || t == chroma.NameBuiltin || t == chroma.NameFunction ||
					t == chroma.OperatorWord) && letterRE.MatchString(rule.Pattern) {
					state[i].Pattern = `(?:` + rule.Pattern + `)(?!\w)`
				}
			}
		}
	})
}

// withOldGameBoySyntax returns a copy of the RGBDS lexer that also supports the syntax of assemblers such as TASM.
func withOldGameBoySyntax(lexer chroma.Lexer) (chroma.Lexer, error) {
	return changeRules(lexer, func(rules chroma.Rules) {
		rules["root"] = slices.Insert(rules["root"], 0,
			chroma.Rule{Pattern: `^[ \t]*#[a-z]\w*`, Type: chroma.CommentPreproc},
			// Other words that start with a period are local labels.
			chroma.Rule{
				Pattern: `^[ \t]*\.(?:block|byte|db|ds|dw|fill|incbin|include|org|set|text|word)(?![\w:])`,
				Type:    chroma.NameBuiltin,
			},
			chroma.Rule{Pattern: `[01]+b(?!\w)`, Type: chroma.LiteralNumberBin},
			chroma.Rule{Pattern: `'[^'\n]*'`, Type: chroma.LiteralString},
		)
	})
}

// listingPrefix matches the address and machine code at the start of a line in a listing. Bytes that are
// separated by one space have to end with a wider gap, so that DB isn't taken for a byte.
const listingPrefix = `^[ \t]*[0-9a-f]{4,16}(?::[0-9a-f]{4,8})?:?[ \t]+` +
	`(?:[0-9a-f]{2})+(?:(?: [0-9a-f]{2})+(?:\t|  )|[ \t]|$)[ \t]*`

// withListing returns a copy of an assembly lexer for lines that start with an address and machine code.
func withListing(lexer chroma.Lexer) (chroma.Lexer, error) {
	return changeRules(lexer, func(rules chroma.Rules) {
		rules["root"] = slices.Insert(rules["root"], 0,
			chroma.Rule{Pattern: `(?i)` + listingPrefix, Type: chroma.Comment})
	})
}

func changeRules(lexer chroma.Lexer, change func(chroma.Rules)) (chroma.Lexer, error) {
	re, ok := lexer.(*chroma.RegexLexer)
	if !ok {
		return nil, fmt.Errorf("lexer %s has no rules", lexer.Config().Name)
	}
	rules, err := re.Rules()
	if err != nil {
		return nil, err
	}
	rules = rules.Clone()
	change(rules)
	return chroma.NewLexer(re.Config(), func() chroma.Rules { return rules })
}

var (
	lineRE    = regexp.MustCompile(`(?m)^[ \t]*\S`)
	listingRE = regexp.MustCompile(`(?im)` + listingPrefix)
)

// A number sign can also start an immediate value, such as "#1", or a directive, such as "#include". Those don't
// have a space after it.
var (
	hashCommentRE = regexp.MustCompile(`(?m)^(?:[^"'\n]*[ \t])?#+(?:[ \t]|$)`)
	semicolonRE   = regexp.MustCompile(`(?m)^(?:[^"'\n]*[ \t])?;`)
)

const (
	z80Common = `ld[ \t]+(?:[(\[]|(?:[abcdehl]|hl|bc|de|sp|ix|iy)[ \t]*,|[ir][ \t]*,[ \t]*a\b)|` +
		`(?:push|pop)[ \t]+(?:af|bc|de|hl|ix|iy)\b|(?:ldir|lddr|cpir|exx)[ \t]*(?:;|$)`
	// Instructions that the Game Boy doesn't have. Other processors have some of them, such as "djnz".
	notGameBoy = `(?:ld|push|pop|add|inc|dec)[ \t]+i[xy]\b|ld[ \t]+(?:[ir][ \t]*,[ \t]*a|a[ \t]*,[ \t]*[ir])\b|` +
		`(?:ldir|lddr|cpir|exx|neg)[ \t]*(?:;|$)|ex[ \t]+(?:de|af|[(\[]sp)|djnz[ \t]|im[ \t]+[012]\b|` +
		`in[ \t]+[abcdehl][ \t]*,[ \t]*[(\[]|out[ \t]+[(\[]`
	// Instructions and sections that the Z80 doesn't have.
	gameBoyOnly = `ldh[ \t]+(?:a[ \t]*,|[(\[])|ld[id][ \t]+(?:a[ \t]*,|[(\[]hl)|` +
		`ld[ \t]+(?:a[ \t]*,[ \t]*)?[(\[]hl[-+id][)\]]|ld[ \t]+hl[ \t]*,[ \t]*sp\b|add[ \t]+sp[ \t]*,|` +
		`ld[ \t]+(?:a[ \t]*,[ \t]*)?[(\[]r(?:lcdc|stat|sc[xy]|lyc?|dma|bgp|obp[01]|w[xy]|i[ef]|p1|div|tima|tma|tac|nr\d\d)[)\]]|` +
		`section[ \t]+"[^"\n]*"[ \t]*,[ \t]*(?:rom[0x]|wram[0x]|vram|sram|hram|oam|home|bss|code|data)\b`
)

// Each pattern matches one line.
var (
	z80RE        = instructionRE(z80Common + `|` + gameBoyOnly) // the Game Boy has a similar processor
	notGameBoyRE = instructionRE(notGameBoy)
	gameBoyRE    = instructionRE(gameBoyOnly + `|swap[ \t]+(?:[abcdehl]\b|[(\[]hl)`) // the 8051 also has "swap a"
	x86RE        = instructionRE(`[a-z]+[ \t]+[^;"'\n]*` +
		`\b(?:[er]?[abcd]x|[er](?:[sd]i|[sb]p)|r(?:8|9|1[0-5])d|[xy]mm\d+)\b`)
	mos6502RE = instructionRE(`(?:ld[axy]|st[axy]|cp[xy])(?:\.[abwlz])?[ \t]+[^\s;,]|` +
		`(?:in[xy]|de[xy]|ta[xy]|t[xy]a|tsx|txs|ph[ap]|pl[ap])[ \t]*(?:;|$)`)
	// Only instructions that aren't valid for a Z80, which also has "ld".
	chip8RE = instructionRE(`(?:ld|add|se|sne|rnd|drw)[ \t]+v[0-9a-f][ \t]*,|sknp?[ \t]+v[0-9a-f]\b`)
	// Other processors that have "lda" and "sta": the Motorola 6800 family and the Intel 8080.
	otherRE = instructionRE(`(?:bsr|lbsr|lbra|brset|brclr|cmp[abdxy]|ld(?:aa|ab|b|d|hx)|st(?:aa|ab|b|d|hx)|lea[xysu]|` +
		`psh[abxsu]|pul[abxsu]|mvi|lxi|ldax|stax|lhld|shld|dcx|inx)[ \t]+[^\s;]|` +
		`(?:asl|asr|clr|com|dec|inc|lsr|neg|rol|ror|tst)[abx][ \t]*(?:;|$)|(?:psh|pul)[abx][ \t]*(?:;|$)|xchg[ \t]*(?:;|$)`)
)

// instructionRE returns a pattern for lines with an instruction, which can follow a label.
func instructionRE(pattern string) *regexp.Regexp {
	return regexp.MustCompile(`(?im)^[ \t]*(?:[\w.$@]+:?[ \t]+)?(?:` + pattern + `)`)
}

// detectAssembly guesses the processor of assembly source from its instructions and registers.
func detectAssembly(_, src string) language {
	src = src[:min(len(src), 32<<10)]
	listing := 2*countLines(listingRE, src) > countLines(lineRE, src)
	if listing {
		src = listingRE.ReplaceAllString(src, "")
	}
	lang := detectProcessor(src)
	lang.listing = listing
	return lang
}

func detectProcessor(src string) language {
	z80Lines := countLines(z80RE, src)
	x86Lines := countLines(x86RE, src)
	mos6502Lines := countLines(mos6502RE, src)
	chip8Lines := countLines(chip8RE, src)
	otherLines := countLines(otherRE, src)
	switch {
	case chip8Lines > z80Lines && chip8Lines > 4*max(x86Lines, mos6502Lines):
		return chip8
	case z80Lines > 4*max(x86Lines, mos6502Lines):
		if countLines(gameBoyRE, src) > countLines(notGameBoyRE, src) {
			return gameBoy
		}
		return z80
	case x86Lines > 4*max(z80Lines, mos6502Lines):
		return x86
	case mos6502Lines > 4*max(z80Lines, x86Lines, otherLines):
		return mos6502
	}
	lang := language{name: "Assembly"}
	if countLines(hashCommentRE, src) > countLines(semicolonRE, src) {
		lang.lexer = hashComments
	}
	return lang
}

func countLines(re *regexp.Regexp, src string) int {
	return len(re.FindAllStringIndex(src, -1))
}
