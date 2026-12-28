package main

import (
	"regexp"
	"slices"
	"strings"
)

// detectAssembly guesses the processor of assembly source from its instructions and registers.
func detectAssembly(_, src string) language {
	src = src[:min(len(src), 32<<10)]
	listing := 2*countMatches(listingRE, src) > countMatches(lineRE, src)
	if listing {
		src = listingRE.ReplaceAllString(src, "")
	}
	lang := detectProcessor(newStatements(src))
	if lang.name == "" {
		lang.name = "Assembly"
		if countMatches(hashCommentRE, src) > countMatches(semicolonRE, src) {
			lang.lexer = hashComments
		}
	}
	lang.listing = listing
	return lang
}

var (
	lineRE    = regexp.MustCompile(`(?m)^[ \t]*\S`)
	listingRE = regexp.MustCompile(`(?im)` + listingPrefix)
	// A number sign can also start an immediate value, such as "#1", or a directive, such as "#include". Those
	// don't have a space after it.
	hashCommentRE = regexp.MustCompile(`(?m)^(?:[^"'\n]*[ \t])?#+(?:[ \t]|$)`)
	semicolonRE   = regexp.MustCompile(`(?m)^(?:[^"'\n]*[ \t])?;`)
)

func countMatches(re *regexp.Regexp, src string) int {
	return len(re.FindAllStringIndex(src, -1))
}

// statement is a line of assembly source in lowercase. The first word can be a label or an instruction, so
// afterLabel is the line without it.
type statement struct {
	line, afterLabel string
}

func newStatements(src string) []statement {
	var statements []statement
	for line := range strings.Lines(strings.ToLower(src)) {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == ';' {
			continue
		}
		s := statement{line: line}
		if i := strings.IndexAny(line, " \t:"); i > 0 {
			s.afterLabel = strings.TrimLeft(line[i:], ": \t")
		}
		statements = append(statements, s)
	}
	return statements
}

// processor recognizes the instructions of a processor.
type processor struct {
	lang language
	re   *regexp.Regexp
}

// Similar processors are detected as the first one, and similarProcessors has what tells them apart.
var processors = []processor{
	// The Game Boy has a similar processor to the Z80.
	{z80, instructionRE(`ld[ \t]+(?:[(\[]|(?:[abcdehl]|hl|bc|de|sp|ix|iy)[ \t]*,|[ir][ \t]*,[ \t]*a\b)|` +
		`(?:push|pop)[ \t]+(?:af|bc|de|hl|ix|iy)\b|(?:ldir|lddr|cpir|exx)[ \t]*(?:;|$)|` + gameBoyOnly)},
	{x86, instructionRE(`[a-z]+[ \t]+[^;"']*\b(?:[er]?[abcd]x|[er](?:[sd]i|[sb]p)|r(?:8|9|1[0-5])d|[xy]mm\d+)\b`)},
	{mos6502, instructionRE(`(?:ld[axy]|st[axy]|cp[xy])(?:\.[abwlz])?[ \t]+[^\s;,]|` +
		`(?:in[xy]|de[xy]|ta[xy]|t[xy]a|tsx|txs|ph[ap]|pl[ap])[ \t]*(?:;|$)`)},
	// Only instructions that aren't valid for a Z80, which also has "ld".
	{chip8, instructionRE(`(?:ld|add|se|sne|rnd|drw)[ \t]+v[0-9a-f][ \t]*,|sknp?[ \t]+v[0-9a-f]\b`)},
	// The 8048 has some of the same instructions.
	{i8051, instructionRE(`mov[ \t]+(?:(?:a|@r[01])[ \t]*,[ \t]*[^\s\[]|[^\s,;\[]+[ \t]*,[ \t]*(?:a[ \t]*(?:;|$)|@r[01]\b))|` +
		`(?:anl|orl|xrl|xch)[ \t]+a[ \t]*,|` + i8051Only)},
	{m68k, instructionRE(`(?:(?:add|sub|move|and|or|eor|cmp|mul|div)[aeimqpsu]?|not|neg|clr|tst|ext|[al]s[lr]|ro[lr]|b(?:tst|set|clr|chg))` +
		`\.[bwl][ \t]+(?:[^;"']*[ \t,(/-])?(?:[ad][0-7]|sp)\b|` +
		`(?:lea|exg|movem|moveq|move|swap|dbra|dbf|dbeq|dbne)(?:\.[bwl])?[ \t]+(?:[^;"']*[ \t,(/-])?[ad][0-7]\b`)},
	// RISC-V has similar instructions to MIPS. Some assemblers for MIPS don't need the dollar sign of registers.
	{mips, instructionRE(`(?:addi|li|la|lw|sw|l[bh]u?|s[bh]|beqz|bnez|beq|bne|b[lg][te]u?|lui|jalr?|and|or|xor|andi|ori|s[lr]li?|add|sub|mul)` +
		`[ \t]+(?:zero|ra|gp|[ast]\d+)[ \t]*,|(?:lw|sw)[ \t]+sp[ \t]*,|` + mipsOnly + `|` + riscvOnly)},
	{arm, instructionRE(`(?:ldr|str)(?:s?[bhd]|sw)?(?:eq|ne|cs|cc|mi|pl|hi|ls|ge|lt|gt|le)?[ \t]+(?:[rxwqds]\d+|lr|ip|fp|pc|[xw]zr)[ \t]*,|` +
		`(?:push|pop|ldm\w*|stm\w*)(?:\.w)?[ \t]+[^;{]*\{[^{]|(?:bx|blx|br)[ \t]+(?:lr|[rx]\d+)\b|(?:ldp|stp)[ \t]+[xwdqs]\d+|adrp?[ \t]+[xr]\d+|` +
		`(?:add|sub|orr|eor|and|bic|ls[lr]|asr|mul|rsb)s?(?:eq|ne)?[ \t]+(?:[rxw]\d+|sp)[ \t]*,[ \t]*(?:[rxw]\d+|sp)[ \t]*,|` +
		`mov[kz]?[ \t]+[xw]\d+[ \t]*,|(?:movs|movt|mvns?|cmp|cmn|tst)[ \t]+r\d+[ \t]*,[ \t]*#|(?:mrs|msr|cpsi[de]|svc|swi)[ \t]+\S|` +
		`cbn?z[ \t]+[rxw]\d+`)},
	{avr, instructionRE(`ldi[ \t]+\w{2,}[ \t]*,|(?:rjmp|rcall|brne|breq|brsh|brlo|brcc|brcs)[ \t]+\S|` +
		`(?:sbi|cbi|sbr[sc]|sbi[sc]|subi|sbci|cpi|adiw|sbiw|movw|andi|ori)[ \t]+\w+[ \t]*,[ \t]*[^\s$]|out[ \t]+\w+[ \t]*,[ \t]*r\d|` +
		`in[ \t]+r\d+[ \t]*,|st[ \t]+-?[xyz]\+?[ \t]*,|ld[ \t]+r\d+[ \t]*,|lds[ \t]+r\d+[ \t]*,|sts[ \t]+\w+[ \t]*,[ \t]*r\d`)},
	{pic, instructionRE(`(?:mov(?:lw|wf|lb|ff|f)|banksel|pagesel|btfs[cs]|retlw|(?:add|and|ior|sub|xor)(?:lw|wf)|` +
		`(?:inc|dec)fsz|clrf|swapf|cpfs(?:eq|gt|lt))[ \t]+\S|(?:retfie|clrw|clrwdt)[ \t]*(?:;|$)`)},
	// Other processors that have "lda" and "sta": the Motorola 6800 family and the Intel 8080. They only count
	// against the 6502.
	{language{}, instructionRE(`(?:bsr|lbsr|lbra|brset|brclr|cmp[abdxy]|ld(?:aa|ab|b|hx)|st(?:aa|ab|b|hx)|lea[xysu]|` +
		`psh[abxsu]|pul[abxsu]|mvi|lxi|ldax|stax|lhld|shld|dcx|inx)[ \t]+[^\s;]|(?:ldd|std)[ \t]+[^\s;(\[][^\s;]|` +
		`(?:asl|asr|clr|com|dec|inc|lsr|neg|rol|ror|tst)[abx][ \t]*(?:;|$)|(?:psh|pul)[abx][ \t]*(?:;|$)|xchg[ \t]*(?:;|$)`)},
}

const (
	gameBoyOnly = `ldh[ \t]+(?:a[ \t]*,|[(\[])|ld[id][ \t]+(?:a[ \t]*,|[(\[]hl)|` +
		`ld[ \t]+(?:a[ \t]*,[ \t]*)?[(\[]hl[-+id][)\]]|ld[ \t]+hl[ \t]*,[ \t]*sp\b|add[ \t]+sp[ \t]*,|` +
		`ld[ \t]+(?:a[ \t]*,[ \t]*)?[(\[]r(?:lcdc|stat|sc[xy]|lyc?|dma|bgp|obp[01]|w[xy]|i[ef]|p1|div|tima|tma|tac|nr\d\d)[)\]]|` +
		`section[ \t]+"[^"]*"[ \t]*,[ \t]*(?:rom[0x]|wram[0x]|vram|sram|hram|oam|home|bss|code|data)\b`
	i8051Only = `mov[ \t]+dptr\b|movc[ \t]+a|movx[ \t]+(?:a[ \t]*,[ \t]*)?@dptr|(?:[las]jmp|[la]call)[ \t]+\S|cjne[ \t]+\S|` +
		`setb[ \t]+[^\s;]|jn?b[ \t]+[^\s,;]+[ \t]*,|jbc[ \t]+\S|(?:mul|div)[ \t]+ab\b`
	mipsOnly = `[a-z][a-z0-9.]*[ \t]+[^#;"']*\$(?:zero|at|v[01]|t\d|s[0-7]|k[01]|gp|sp|fp|ra)\b|` +
		`(?:li|la|lw|sw|move|addiu?|addu)[ \t]+\$\w+[ \t]*,|(?:addiu|addu|subu|mfc0|mtc0|multu?)[ \t]+\$?\w+[ \t]*,|` +
		`(?:mfhi|mflo)[ \t]+\$?\w|jr[ \t]+(?:\$\d|\$?(?:ra|[at]\d)\b)|syscall[ \t]*(?:[#;]|$)`
	riscvOnly = `(?:mv|auipc|csr\w+|sd|jalr|bltz|bgez)[ \t]+(?:x\d+|zero|ra|sp|gp|tp|[ast]\d+|m\w+|s\w+)[ \t]*,|` +
		`(?:addi|li|la|lw|sw|lui)[ \t]+x\d+[ \t]*,|addi[ \t]+sp[ \t]*,|(?:ecall|mret|ebreak)[ \t]*(?:[#;]|$)`
)

// similarProcessors has how to choose between a processor and another one with many of the same instructions.
// The other one is chosen if more lines match it.
var similarProcessors = map[string]struct {
	first *regexp.Regexp
	other processor
}{
	// Other processors have some of these too, such as "djnz" and "swap a".
	z80.name: {
		instructionRE(`(?:ld|push|pop|add|inc|dec)[ \t]+i[xy]\b|ld[ \t]+(?:[ir][ \t]*,[ \t]*a|a[ \t]*,[ \t]*[ir])\b|` +
			`(?:ldir|lddr|cpir|exx|neg)[ \t]*(?:;|$)|ex[ \t]+(?:de|af|[(\[]sp)|djnz[ \t]|im[ \t]+[012]\b|` +
			`in[ \t]+[abcdehl][ \t]*,[ \t]*[(\[]|out[ \t]+[(\[]`),
		processor{gameBoy, instructionRE(gameBoyOnly + `|swap[ \t]+(?:[abcdehl]\b|[(\[]hl)`)},
	},
	mips.name: {instructionRE(mipsOnly), processor{riscv, instructionRE(riscvOnly)}},
	i8051.name: {
		instructionRE(i8051Only),
		processor{language{}, instructionRE(`jmp[ \t]+[^@\s]|call[ \t]|(?:movp3?|outl|anld|orld|movd|jt[01f]|jnt[01]|sel|strt)[ \t]`)},
	},
}

func instructionRE(pattern string) *regexp.Regexp {
	return regexp.MustCompile(`^(?:` + pattern + `)`)
}

// detectProcessor returns the language for the processor that clearly has the most matching statements, or
// an empty one.
func detectProcessor(statements []statement) language {
	counts := make(map[string]int, len(processors))
	for _, p := range processors {
		counts[p.lang.name] = p.count(statements)
	}
	if counts[chip8.name] > counts[z80.name] {
		counts[z80.name] = 0
	}
	best := slices.MaxFunc(processors, func(a, b processor) int { return counts[a.lang.name] - counts[b.lang.name] })
	for _, p := range processors {
		if p.lang.name == "" && best.lang.name != mos6502.name {
			continue
		}
		if p.lang.name != best.lang.name && counts[best.lang.name] <= 4*counts[p.lang.name] {
			return language{}
		}
	}
	if similar, ok := similarProcessors[best.lang.name]; ok {
		first := processor{best.lang, similar.first}
		if similar.other.count(statements) > first.count(statements) {
			return similar.other.lang
		}
	}
	return best.lang
}

func (p processor) count(statements []statement) int {
	var n int
	for _, s := range statements {
		if p.re.MatchString(s.line) || s.afterLabel != "" && p.re.MatchString(s.afterLabel) {
			n++
		}
	}
	return n
}
