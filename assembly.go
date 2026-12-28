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
	chip8   = language{name: "CHIP-8 Assembly", lexer: "CHIP-8"}
	i8051   = language{name: "8051 Assembly", lexer: "8051"}
	m68k    = language{name: "68000 Assembly", lexer: "68000"}
	mips    = language{name: "MIPS Assembly", lexer: "MIPS"}
	riscv   = language{name: "RISC-V Assembly", lexer: "RISC-V"}
	arm     = language{name: "ARM Assembly", lexer: "ARM"}
	avr     = language{name: "AVR Assembly", lexer: "AVR"}
	pic     = language{name: "PIC Assembly", lexer: "PIC"}
)

// hashComments is the name of a lexer that only highlights comments that start with a number sign.
const hashComments = "Number sign comments"

// ownLexers are the lexers that Chroma doesn't have, or that don't suit .asm files.
var ownLexers = map[string]chroma.Lexer{
	"":           newCommentLexer(";"),
	hashComments: newCommentLexer("#"),
	mos6502.lexer: newAssemblyLexer(assemblySyntax{
		// The 65C02 and 65816 have the same instructions and more.
		instructions: `(?:adc|and|asl|bcc|bcs|beq|bit|bmi|bne|bpl|bra|brk|brl|bvc|bvs|clc|cld|cli|clv|cmp|cop|cpx|cpy|` +
			`dec|dex|dey|eor|inc|inx|iny|jml|jmp|jsl|jsr|lda|ldx|ldy|lsr|mvn|mvp|nop|ora|pea|pei|per|pha|phb|phd|phk|` +
			`php|phx|phy|pla|plb|pld|plp|plx|ply|rep|rol|ror|rti|rtl|rts|sbc|sec|sed|sei|sep|sta|stp|stx|sty|stz|` +
			`tax|tay|tcd|tcs|tdc|trb|tsb|tsc|tsx|txa|txs|txy|tya|tyx|wai|wdm|xba|xce|(?:bb[rs]|[rs]mb)[0-7])(?:\.[abwlz])?`,
		registers: `[axys]`,
		comment:   `;|//`,
	}),
	chip8.lexer: newAssemblyLexer(assemblySyntax{
		// SUPER-CHIP and XO-CHIP have the same instructions and more.
		instructions: `add|and|audio|call|cls|drw|exit|high|jp|ld|low|or|plane|ret|rnd|sc[dlru]|se|shl|shr|sknp|skp|sne|` +
			`sub|subn|sys|xor`,
		registers:  `v[0-9a-f]|[bfikr]|[dhs][tf]`,
		number:     `#[0-9a-f]+`,
		directives: dottedDirectives,
		comment:    `;|//`,
	}),
	i8051.lexer: newAssemblyLexer(assemblySyntax{
		instructions: `acall|addc?|ajmp|anl|cjne|clr|cpl|da|dec|div|djnz|inc|jbc?|jc|jmp|jnb|jnc|jnz|jz|lcall|ljmp|mov|movc|` +
			`movx|mul|nop|orl|pop|push|reti?|rlc?|rrc?|setb|sjmp|subb|swap|xchd?|xrl|call`,
		registers:  `a|ab|acc|b|c|dptr|dp[hl]|psw|pc|sp|a?r[0-7]|p[0-3]`,
		directives: dottedDirectives + `|\$[a-z]\w*|bit|[bcdix]seg|code|cseg|data|dbit|end|extrn|idata|name|public|sbit|sfr|using|xdata`,
		comment:    `;|//`,
	}),
	m68k.lexer: newAssemblyLexer(assemblySyntax{
		instructions: `(?:abcd|add[aiqx]?|and[i]?|as[lr]|b(?:cc|cs|eq|ge|gt|hi|hs|le|lo|ls|lt|mi|ne|pl|ra|sr|vc|vs)|bchg|bclr|` +
			`bf\w+|bkpt|bset|btst|cas2?|chk2?|clr|cmp[aim2]?|db(?:cc|cs|eq|f|ge|gt|hi|hs|le|lo|ls|lt|mi|ne|pl|ra|t|vc|vs)|` +
			`div[su]l?|eori?|exg|extb?|f(?:abs|add|cmp|div|move|movem|mul|neg|sqrt|sub|tst)|illegal|jmp|jsr|lea|link|ls[lr]|` +
			`move[acmpqs]?|move16|movem|mul[su]|nbcd|negx?|nop|not|ori?|pea|reset|ro[lr]|rox[lr]|rt[ders]|sbcd|` +
			`s(?:cc|cs|eq|f|ge|gt|hi|hs|le|lo|ls|lt|mi|ne|pl|t|vc|vs)|stop|sub[aiqx]?|swap|tas|trapv?|tst|unlk)(?:\.[bwlsdxp])?`,
		registers: `[ad][0-7]|fp[0-7]?|sp|usp|ssp|pc|sr|ccr|vbr`,
		directives: `(?:rs|so|fo)(?:\.[bwl]|reset|set)?|cnop|cseg|dcb(?:\.[bwl])?|else|elseif|end|endc|even|fail|if\w*|incdir|` +
			`code|data|bss|mexit|opt|public|reg|section|text|xdef|xref`,
		comment: `;|//|^\*`,
	}),
	mips.lexer: newAssemblyLexer(assemblySyntax{
		instructions: `[a-z][\w.]*`,
		registers:    `\$\w+|zero|at|v[01]|a[0-3]|t\d|s[0-8]|k[01]|gp|sp|fp|ra|f\d+`,
		directives:   dottedDirectives,
		comment:      `[#;]|//`,
	}),
	riscv.lexer: newAssemblyLexer(assemblySyntax{
		instructions: `[a-z][\w.]*`,
		registers:    `x\d+|zero|ra|sp|gp|tp|fp|f?[ast]\d+|ft\d+|f\d+`,
		directives:   dottedDirectives,
		comment:      `[#;]|//`,
	}),
	arm.lexer: newAssemblyLexer(assemblySyntax{
		// Labels in the first column don't need a colon.
		instructions: `(?<=[ \t:])[a-z][\w.]*|(?:add|bl?|bx|cmp|ldr|mov|pop|push|str|sub)s?`,
		registers:    `[rxwqdsvbh]\d+(?:\.\w+)?|sp|lr|pc|fp|ip|sl|[xw]zr|[ac]psr\w*|spsr\w*`,
		directives: dottedDirectives + `|area|arm|code(?:16|32)|dc[bdqw]u?|else|end|endfunc|endif|endp|entry|equ|export|extern|` +
			`fill|function|g?bl[als]|get|global|if|import|include|keep|leaf_e(?:nd|ntry)|ltorg|macro|mend|nested_e(?:nd|ntry)|` +
			`preserve8|proc|require8?|rn|set[als]|space|textarea|thumb`,
		comment: `;|//|(?<!\w)@`,
	}),
	avr.lexer: newAssemblyLexer(assemblySyntax{
		instructions: `adc|add|adiw|andi?|asr|bclr|bld|br(?:bc|bs|cc|cs|eq|ge|hc|hs|id|ie|lo|lt|mi|ne|pl|sh|tc|ts|vc|vs|eak)|` +
			`bset|bst|call|cbi|cbr|cl[chinrstvz]|com|cpc?|cpi|cpse|dec|des|eicall|eijmp|elpm|eor|fmuls?u?|icall|ijmp|in|inc|` +
			`jmp|la[cst]|ldd?|ldi|lds|lpm|ls[lr]|mov|movw|muls?u?|neg|nop|ori?|out|pop|push|rcall|reti?|rjmp|ro[lr]|sbci?|` +
			`sbi|sbi[csw]|sbr|sbr[cs]|se[chinrstvz]|sleep|spm|std?|sts|subi?|swap|tst|wdr|xch`,
		registers:  `r\d+|[xyz][hl]?`,
		directives: dottedDirectives,
		comment:    `;|//`,
	}),
	pic.lexer: newAssemblyLexer(assemblySyntax{
		instructions: `add(?:lw|wf|wfc|fsr)|and(?:lw|wf)|asrf|b(?:n?c|n?n|n?ov|n?z|ra)|b[cst]f|bt(?:fs[cs]|g)|call|callw|clrf|clrw|` +
			`clrwdt|comf|cpfs(?:eq|gt|lt)|daw|dcfsnz|dec(?:f|fsz)|goto|inc(?:f|fsz)|infsnz|ior(?:lw|wf)|lfsr|ls[lr]f|` +
			`mov(?:f|ff|fw|iw|lb|lp|lw|wf|wi)|mul(?:lw|wf)|negf|nop|option|pop|push|rcall|reset|ret(?:fie|lw|urn)|` +
			`rl(?:c?f|ncf)|rr(?:c?f|ncf)|setf|skpn?[cz]|sleep|subfwb?|sub(?:lw|wf|wfb)|swapf|tbl(?:rd|wt)|tris|tstfsz|xor(?:lw|wf)`,
		registers: `[wf]`,
		directives: dottedDirectives + `|__config|__idlocs|bank(?:i?sel)|cblock|code|config|constant|da|dt|de|else|end|endc|endw|` +
			`error|errorlevel|exitm|expand|extern|fill|global|idata|if|ifdef|ifndef|list|local|messg|noexpand|nolist|page|` +
			`pagesel|psect|radix|res|set|space|subtitle|title|udata(?:_\w+)?|variable|while`,
		comment: `;|//`,
	}),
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

// preprocessor matches a directive like those of the C preprocessor.
const preprocessor = `#(?:asm|define|elif|else|endasm|endif|endmacro|error|if|ifdef|ifndef|include|line|macro|pragma|undef|` +
	`undefine|warning)\b`

// directives are common to many assemblers. Those that start with a period or an exclamation mark can have any
// name when they're indented.
const directives = `[.!](?:addr|align|asc|ascii|asciiz|bank|base|bin|block|bss|byte|code|data|db|dbyt|def|define|` +
	`ds|dsb|dsw|dw|else|elseif|elif|end|ende|endif|endm|endmacro|endp|endproc|ends|endscope|enum|equ|error|export|` +
	`exportzp|feature|fill|global|globalzp|if|ifdef|ifndef|import|importzp|incbin|include|inesprg|ineschr|inesmap|` +
	`inesmir|list|local|macro|nolist|org|pad|proc|ramsection|res|rept|rs|rsset|scope|section|segment|set|text|to|` +
	`undef|word|zeropage|zp)|` +
	`align|dc(?:\.[bwl])?|db|ds(?:\.[bwl])?|dsb|dsw|dw|dfb|dfs|endif|endm|equ|hex|incbin|incsrc|include|macro|org|` +
	`processor|rept|repend|seg(?:\.u)?|subroutine`

// dottedDirectives is for assemblers in which every word that starts with a period is a directive.
const dottedDirectives = `\.[a-z]\w*`

// assemblySyntax has regular expressions for the parts of a processor's assembly language.
type assemblySyntax struct {
	instructions string
	registers    string
	directives   string // in addition to the common ones
	comment      string // start of a comment
	number       string // hexadecimal numbers that the other processors don't have, optional
}

// newAssemblyLexer returns a lexer for assembly source, where a line has an optional label, an instruction or
// directive, and operands.
func newAssemblyLexer(syntax assemblySyntax) chroma.Lexer {
	number := `(?:\$|0x)[0-9a-f]+|[0-9][0-9a-f]*h(?!\w)|h'[0-9a-f]*'`
	if syntax.number != "" {
		number += `|` + syntax.number
	}
	const symbol = `(?:[.@!]\w|[A-Za-z_?])[\w?]*`
	directive := directives
	if syntax.directives != "" {
		directive += `|` + syntax.directives
	}
	return chroma.MustNewLexer(&chroma.Config{Name: "Assembly", CaseInsensitive: true}, func() chroma.Rules {
		return chroma.Rules{
			"common": {
				{Pattern: `(?:` + syntax.comment + `)[^\n]*`, Type: chroma.CommentSingle},
				{Pattern: `/\*(?:.|\n)*?\*/`, Type: chroma.CommentMultiline},
				{Pattern: `[ \t]+`, Type: chroma.Text},
			},
			"root": {
				{Pattern: `^[ \t]*` + preprocessor, Type: chroma.CommentPreproc, Mutator: chroma.Push("operands")},
				chroma.Include("common"),
				{Pattern: `\n`, Type: chroma.Text},
				{Pattern: `(?:` + symbol + `|\d+\$?):(?!=)`, Type: chroma.NameLabel},
				{Pattern: `(?:` + directive + `)(?![\w.])|(?<=[ \t])[.!][a-z]\w*`, Type: chroma.NameBuiltin, Mutator: chroma.Push("operands")},
				{Pattern: `(?:` + syntax.instructions + `)(?![\w.])`, Type: chroma.Keyword, Mutator: chroma.Push("operands")},
				{Pattern: `^` + symbol, Type: chroma.NameLabel},
				{Pattern: symbol, Type: chroma.Text, Mutator: chroma.Push("operands")}, // a macro
				chroma.Default(chroma.Push("operands")),
			},
			"operands": {
				{Pattern: `\n`, Type: chroma.Text, Mutator: chroma.Pop(1)},
				chroma.Include("common"),
				{Pattern: `(?:` + syntax.registers + `)(?![\w'])`, Type: chroma.NameBuiltin},
				{Pattern: `"(?:\\.|[^"\\\n])*"|"[^"\n]*"?`, Type: chroma.LiteralString},
				{Pattern: `'\\?[^\n]'|'[^'\n]*'|'[^\n]`, Type: chroma.LiteralString},
				{Pattern: number, Type: chroma.LiteralNumberHex},
				{Pattern: `(?:%|0b)[01]+|[01]+b(?!\w)|b'[01]*'`, Type: chroma.LiteralNumberBin},
				{Pattern: `[0-9]+|d'[0-9]*'`, Type: chroma.LiteralNumberInteger},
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
