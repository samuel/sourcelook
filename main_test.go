package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"samuelks.com/quicklook"
)

var update = flag.Bool("update", false, "update the expected HTML")

const goType = "com.descolada.sourcelook.go"

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func render(t *testing.T, path, contentType string) *quicklook.DataPreview {
	t.Helper()
	p, err := quicklook.Render(t.Context(), path, contentType)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := p.(*quicklook.DataPreview)
	if !ok {
		t.Fatalf("got %T, want *quicklook.DataPreview", p)
	}
	return d
}

func TestPreview(t *testing.T) {
	for _, test := range []struct{ file, contentType, title, code string }{
		{"sample.go", "com.descolada.sourcelook.go", "Go, 14 lines, sample.go", `<span class="kn">package</span>`},
		{"sample.rs", "com.descolada.sourcelook.rust", "Rust, 10 lines, sample.rs", `<span class="k">fn</span>`},
		{"sample.asm", "com.descolada.sourcelook.assembly", "Z80 Assembly, 12 lines, sample.asm", `<span class="k">ldir</span>`},
		{"sample.toml", "public.toml", "TOML, 9 lines, sample.toml", `<span class="kc">true</span>`},
		{"sample.vue", "com.descolada.sourcelook.vue", "Vue, 16 lines, sample.vue", `That&#39;s enough.<span class="p">&lt;/</span>`},
		{"sample.json5", "com.descolada.sourcelook.json5", "JSON, 10 lines, sample.json5", `<span class="mh">0xFF</span>`},
		{"sample.yaml", "public.yaml", "YAML, 14 lines, sample.yaml", `<span class="kc">false</span>`},
		{"sample.z80", "com.descolada.sourcelook.z80", "Z80 Assembly, 4 lines, sample.z80", `<span class="k">ld</span>`},
	} {
		t.Run(test.file, func(t *testing.T) {
			p := render(t, filepath.Join("testdata", test.file), test.contentType)
			if p.Title != test.title {
				t.Errorf("title is %q, want %q", p.Title, test.title)
			}
			if !strings.Contains(string(p.Data), test.code) {
				t.Errorf("preview doesn't contain %s", test.code)
			}
		})
	}
}

func TestEscape(t *testing.T) {
	const text = "// </pre><script>alert(1)</script> &amp;"
	for name, content := range map[string]string{
		"highlighted": text,
		"plain":       text + strings.Repeat("a", maxHighlighted),
	} {
		t.Run(name, func(t *testing.T) {
			p := render(t, writeFile(t, "<script>&amp;.go", content), goType)
			html := string(p.Data)
			if strings.Contains(html, "<script") {
				t.Error("preview contains an unescaped tag")
			}
			for _, want := range []string{
				"&lt;/pre&gt;&lt;script&gt;alert(1)&lt;/script&gt; &amp;amp;",
				"&lt;script&gt;&amp;amp;.go</title>",
			} {
				if !strings.Contains(html, want) {
					t.Errorf("preview doesn't contain %s", want)
				}
			}
			if !strings.HasSuffix(p.Title, "<script>&amp;.go") {
				t.Errorf("title is %q", p.Title)
			}
		})
	}
}

func TestSettings(t *testing.T) {
	page := func(ctx context.Context) string {
		t.Helper()
		p, err := quicklook.Render(ctx, "testdata/sample.go", goType)
		if err != nil {
			t.Fatal(err)
		}
		return string(p.(*quicklook.DataPreview).Data)
	}
	const wrapped, hidden = "white-space: pre-wrap", ".chroma .ln { display: none; }"
	html := page(t.Context())
	if !strings.Contains(html, "font: 12px/1.5") || !strings.Contains(html, wrapped) || strings.Contains(html, hidden) {
		t.Error("the defaults are wrong")
	}
	if html := page(textSize.With(t.Context(), "20")); !strings.Contains(html, "font: 20px/1.5") {
		t.Error("the text size didn't change")
	}
	if html := page(wrapLines.With(t.Context(), false)); strings.Contains(html, wrapped) {
		t.Error("lines are wrapped")
	}
	if html := page(lineNumbers.With(t.Context(), false)); !strings.Contains(html, hidden) {
		t.Error("line numbers are shown")
	}
}

// The themes have rules for different tokens, so a rule that applies in both modes can make text unreadable.
func TestThemesAreSeparate(t *testing.T) {
	html := string(render(t, "testdata/sample.go", "com.descolada.sourcelook.go").Data)
	light := strings.Index(html, "@media (prefers-color-scheme: light)")
	dark := strings.Index(html, "@media (prefers-color-scheme: dark)")
	first := strings.Index(html, ".chroma .k {")
	if light < 0 || first < light || dark < first {
		t.Errorf("light rules at %d aren't between the media queries at %d and %d", first, light, dark)
	}
}

func TestManifest(t *testing.T) {
	b, err := os.ReadFile("quicklook.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Types []struct {
			ID         string
			Extensions []string
		}
	}
	if err := json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	types := make(map[string]bool)
	extensions := make(map[string]bool)
	for _, typ := range manifest.Types {
		types[typ.ID] = true
		if _, ok := languages[typ.ID]; !ok {
			t.Errorf("%s has no language", typ.ID)
		}
		for _, ext := range typ.Extensions {
			if extensions[ext] {
				t.Errorf(".%s is declared twice", ext)
			}
			extensions[ext] = true
			p := render(t, "testdata/sample."+ext, typ.ID)
			checkGolden(t, p.Data, "testdata/sample."+ext+".html")
		}
	}
	for id := range languages {
		if !types[id] {
			t.Errorf("%s isn't in quicklook.json", id)
		}
	}
	for ext, id := range map[string]string{"css": "public.css", "yaml": "public.yaml", "yml": "public.yaml"} { // declared by macOS
		if !types[id] {
			t.Errorf("%s isn't in quicklook.json", id)
		}
		extensions[ext] = true
		p := render(t, "testdata/sample."+ext, id)
		checkGolden(t, p.Data, "testdata/sample."+ext+".html")
	}
	samples, err := filepath.Glob("testdata/sample.*")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range samples {
		path = strings.TrimSuffix(path, ".html")
		if ext := strings.TrimPrefix(filepath.Ext(path), "."); !extensions[ext] {
			t.Errorf("%s has an extension that isn't in quicklook.json", path)
		}
	}
}

// checkGolden compares the body of a page, which has everything that depends on the file except the title.
func checkGolden(t *testing.T, page []byte, path string) {
	t.Helper()
	i := bytes.Index(page, []byte("<body"))
	if i < 0 {
		t.Fatalf("%s: page has no body", path)
	}
	got := page[i:]
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("HTML differs from %s, run go test . -update and review the changes. Got:\n%s", path, got)
	}
}

func TestLexers(t *testing.T) {
	for id, lang := range languages {
		if _, err := lang.newLexer(); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func TestDetectAssembly(t *testing.T) {
	for _, test := range []struct{ name, src, want string }{
		{"Z80", "loop:\tld a, (hl)\n\tinc hl\n\tdjnz loop\n", "Z80 Assembly"},
		{"Z80 with only LDIR", "start\n\tLDIR\n\tret\n", "Z80 Assembly"},
		{"Game Boy", "\tld [hl+], a\n\tld a, [rLY]\n", "Game Boy Assembly"},
		{"old Game Boy syntax", "\tld a,(hl+)\n\tldh (LCDC),a\n\tswap a\n", "Game Boy Assembly"},
		{"Game Boy data", "SECTION \"Tiles\", ROM0[$1000]\n\tdb $00\n", "Game Boy Assembly"},
		{"Z80 with block instructions", "\tldi\n\tldd\n\tld a, (ix+1)\n\tex de, hl\n", "Z80 Assembly"},
		{"x86", "section .text\n_start:\n\tmov eax, 1\n\txor ebx, ebx\n\tint 0x80\n", "x86 Assembly"},
		{"x86-64", "main:\tpush rbp\n\tlea rdi, [rel msg]\n\tcall puts\n", "x86 Assembly"},
		{"DOS", "\tMOV AX, @DATA\n\tMOV DS, AX\n", "x86 Assembly"},
		{"x86 listing", "166a:0d66  55             PUSH BP\n166a:0d67  0bc0           OR AX,AX\n", "x86 Assembly"},
		{"Z80 interrupt register", "\tld i, a\n", "Z80 Assembly"},
		{"x86 listing with separate bytes", "  401000:\t8b ec                \tmov    ebp,esp\n", "x86 Assembly"},
		{"Z80 listing", "8000  21 00 40    ld hl, 4000h\n8003  c9          ret\n", "Z80 Assembly"},
		{"CHIP-8", "start:\tld v0, $20\n\tld i, $203\n\tld [i], v0\n\tdrw v0, v1, 5\n", "CHIP-8 Assembly"},
		{"Z80 with a label like a CHIP-8 register", "\tld a, (v1)\n\tld b, v2\n\tand v1\n", "Z80 Assembly"},
		{"6502", "\tlda #$00\n\tsta $d020\n\trts\n", "6502 Assembly"},
		{"6502 with labels and suffixes", "loop: LDA.w table,x\n@1\tiny\n\tbne loop\n", "6502 Assembly"},
		{"6502 listing", "C000  A9 00     LDA #$00\nC002  8D 20 D0  STA $D020\n", "6502 Assembly"},
		{"6805", "\tlda #1\n\tsta port\n\tbrclr 1, port, *\n\tasla\n", "Assembly"},
		{"6809", "\tlda #1\n\tldb ,x\n\tpshs a\n\tsta 5\n", "Assembly"},
		{"8080", "\tlda count\n\tmvi b, 1\n\tlxi h, table\n\tsta count\n", "Assembly"},
		{"8051", "\tmov a, #1\n\tswap a\n\tdjnz r7, loop\n\tsjmp $\n", "8051 Assembly"},
		{"8048", "\tmov a, #1\n\torl a, #2\n\toutl p1, a\n\tjmp loop\n", "Assembly"},
		{"AVR", "\tldi r16, 0xff\n\tout DDRB, r16\n\tld r17, X+\n\tpush r16\n", "AVR Assembly"},
		{"68000", "\tmove.l d0, a1\n\tlea table(pc), a0\n\trts\n", "68000 Assembly"},
		{"ARM", "\tldr r0, [r1]\n\tpush {r4, lr}\n\tbx lr\n", "ARM Assembly"},
		{"ARM with immediates", "\tmov r0, #1\n\tadd r0, r0, #4\n\tstr r0, [sp]\n", "ARM Assembly"},
		{"ARM64", "\tstp x29, x30, [sp, #-16]!\n\tadrp x0, msg@PAGE\n\tmov w0, #0\n", "ARM Assembly"},
		{"MIPS", "main:\tli $v0, 4\n\taddiu $sp, $sp, -8\n\tsyscall\n", "MIPS Assembly"},
		{"MIPS without dollar signs", "\tli a0, 1\n\tlw a1, 0(a0)\n\taddiu sp, sp, 8\n\tjr ra\n", "MIPS Assembly"},
		{"RISC-V", "main:\tli a7, 4\n\tla a0, msg\n\tecall\n", "RISC-V Assembly"},
		{"RISC-V with numbered registers", "\taddi x5, x0, 1\n\tsw x5, 0(x6)\n", "RISC-V Assembly"},
		{"PIC", "\tbanksel PORTB\n\tmovlw 0x01\n\tmovwf PORTB\n\tgoto $\n", "PIC Assembly"},
		{"Z80 with jumps", "\tjr nz, loop\n\tjr done\n\tld a, 1\n", "Z80 Assembly"},
		{"hexadecimal like a MIPS register", "\tlda $a0\n\tsta $a1\n", "6502 Assembly"},
		{"ambiguous", "\tmov r0, r1\n\tadd r0, r1\n\tpush r0\n", "Assembly"},
		{"comment", "; mov eax, ebx\n; ld a, b\n", "Assembly"},
		{"string", "\tdb \"add ax to bx\"\n", "Assembly"},
		{"empty", "", "Assembly"},
	} {
		if got := detectAssembly("", test.src).name; got != test.want {
			t.Errorf("%s is detected as %s, want %s", test.name, got, test.want)
		}
	}
}

func TestCommentMarker(t *testing.T) {
	for _, test := range []struct{ name, src, want string }{
		{"after code", "\tnop\t# text\n\thalt\n", hashComments},
		{"lines", "#\n# text\n#\n\tnop\n", hashComments},
		{"semicolons", "; # text\n\tmov b, #1 ; # text\n", ""},
		{"immediate", "\tmov r0, #1\n\tmov r1, #'#'\n", ""},
		{"preprocessor", "#include \"a.inc\"\n#macro b()\n#endmacro\n", ""},
		{"none", "\tnop\n", ""},
	} {
		lang := detectAssembly("", test.src)
		if lang.name != "Assembly" || lang.lexer != test.want {
			t.Errorf("%s is detected as %q with lexer %q, want lexer %q", test.name, lang.name, lang.lexer, test.want)
		}
	}
}

func TestDetectConfig(t *testing.T) {
	for _, test := range []struct{ name, src, title, code string }{
		{"a.toml", "[a]\nb = true\n", "TOML, 2 lines, a.toml", `<span class="kc">true</span>`},
		{"a.TOML", "[a]\nb = true\n", "TOML, 2 lines, a.TOML", `<span class="kc">true</span>`},
		{"a.cfg", "; text\n[a]\nb = c d\n", "INI, 3 lines, a.cfg", `<span class="c1">; text</span>`},
		{"a.config", "\n<a b=\"c\"/>\n", "XML, 2 lines, a.config", `<span class="na">b=</span>`},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := render(t, writeFile(t, test.name, test.src), "public.toml")
			if p.Title != test.title {
				t.Errorf("title is %q, want %q", p.Title, test.title)
			}
			if !strings.Contains(string(p.Data), test.code) {
				t.Errorf("preview doesn't contain %s", test.code)
			}
		})
	}
}

func TestAssemblyTokens(t *testing.T) {
	for _, test := range []struct {
		lang language
		src  string
		want []string
	}{
		{z80, "ld bc, counter", []string{"k:ld", "p:,"}},
		{z80, "jp nz, printloop", []string{"k:jp", "k:nz", "p:,"}},
		{x86, "mov eax, csum", []string{"nf:mov", "nb:eax", "p:,", "nv:csum"}},
		{x86, "cpuid", []string{"nf:cpuid"}},
		{
			language{lexer: x86.lexer, listing: true},
			"166a:0da9  4a  DEC DX\n166a:0daa  41 42  DB 'AB'",
			[]string{"c:166a:0da9  4a  ", "nf:DEC", "nb:DX", "c:166a:0daa  41 42  ", "kd:DB", "s:'AB'"},
		},
		{gameBoy, "\tld a, [hl+]", []string{"k:ld", "k:a", "p:,", "p:[", "k:hl+", "p:]"}},
		{gameBoy, "\t.db 01b, $ff\n.end:\tret", []string{"nb:\t.db", "mb:01b", "p:,", "mh:$ff", "p:.", "nl:end", "p::", "k:ret"}},
		{mos6502, "loop:\tlda #$0f,x ; c", []string{"nl:loop:", "k:lda", "p:#", "mh:$0f", "p:,", "nb:x", "c1:; c"}},
		{mos6502, "@1\tbne loop-1", []string{"nl:@1", "k:bne", "o:-", "mi:1"}},
		{mos6502, "ptr = %01\n.org $c000", []string{"nl:ptr", "o:=", "mb:%01", "nb:.org", "mh:$c000"}},
		{mos6502, "\tdb \"a;b\", 'c'\nldaa\tldax", []string{"nb:db", `s:"a;b"`, "p:,", "s:'c'", "nl:ldaa"}},
		{chip8, "\tld v0, $20 ; c", []string{"k:ld", "nb:v0", "p:,", "mh:$20", "c1:; c"}},
		{chip8, "\tld i, #1F", []string{"k:ld", "nb:i", "p:,", "mh:#1F"}},
		{i8051, "00101$:\tmov a, #0ffh", []string{"nl:00101$:", "k:mov", "nb:a", "p:,", "p:#", "mh:0ffh"}},
		{m68k, "* c\nloop\tmove.l (a0)+, d0\n\tdc.b 'a',0", []string{
			"c1:* c", "nl:loop", "k:move.l", "p:(", "nb:a0", "p:)", "o:+", "p:,", "nb:d0", "nb:dc.b", "s:'a'", "p:,", "mi:0",
		}},
		{mips, ".text\nli $a0, 5 # c", []string{"nb:.text", "k:li", "nb:$a0", "p:,", "mi:5", "c1:# c"}},
		{riscv, "f:\taddi sp, sp, -16 # c", []string{"nl:f:", "k:addi", "nb:sp", "p:,", "nb:sp", "p:,", "o:-", "mi:16", "c1:# c"}},
		{arm, "\tAREA x\nf\tPROC\n\tldr r0, [r1, #4] @ c", []string{
			"nb:AREA", "nl:f", "nb:PROC", "k:ldr", "nb:r0", "p:,", "p:[", "nb:r1", "p:,", "p:#", "mi:4", "p:]", "c1:@ c",
		}},
		{arm, "\tadrp x0, msg@PAGE", []string{"k:adrp", "nb:x0", "p:,"}},
		{avr, ".def t = r16\n\tldi t, 0b01", []string{"nb:.def", "o:=", "nb:r16", "k:ldi", "p:,", "mb:0b01"}},
		{pic, "\tmovlw b'01'\n\tmovwf x, f", []string{"k:movlw", "mb:b'01'", "k:movwf", "p:,", "nb:f"}},
		{language{}, `lda #';' ; load`, []string{"c1:; load"}},
		{language{}, `db "a;b" ; text`, []string{"c1:; text"}},
		{language{}, "* text\n*=$c000\n\tmul 2*3 // text", []string{"c1:* text", "c1:// text"}},
		{language{}, "/* a\n; b */ mov #1", []string{"cm:/* a\n; b */"}},
		{language{lexer: hashComments}, "#include <a>\n# b\nla $a0, \"#\" ; #c", []string{"c1:# b", "c1:#c"}},
	} {
		lexer, err := test.lang.newLexer()
		if err != nil {
			t.Fatal(err)
		}
		tokens, err := lexer.Tokenise(nil, test.src)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, token := range tokens.Tokens() {
			if class := chroma.StandardTypes[token.Type]; class != "" && token.Type != chroma.TextWhitespace {
				got = append(got, class+":"+token.Value)
			}
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("tokens of %q are %q, want %q", test.src, got, test.want)
		}
	}
}
