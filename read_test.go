package main

import (
	"errors"
	"strings"
	"testing"

	"samuelks.com/quicklook"
)

func TestEncoding(t *testing.T) {
	for _, test := range []struct{ name, content, want string }{
		{"empty", "", ""},
		{"UTF-8", "// héllo 世界 😀\n", "// héllo 世界 😀\n"},
		{"UTF-8 with BOM", "\xef\xbb\xbf// é\n", "// é\n"},
		{"UTF-16 LE", "\xff\xfe/\x00/\x00\xe9\x00\x16\x4e\x3d\xd8\x00\xde", "//é世😀"},
		{"UTF-16 BE", "\xfe\xff\x00/\x00/\x00\xe9\x4e\x16\xd8\x3d\xde\x00", "//é世😀"},
		{"UTF-16 with half a character", "\xff\xfea\x00b", "a"},
		{"Latin-1", "// caf\xe9 \xa9\n", "// café ©\n"},
		{"UTF-8 with an incomplete character", "// \xc3", "// Ã"},
		{"line endings", "a\r\nb\rc\n", "a\nb\nc\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			src, err := readSource(writeFile(t, "a.go", test.content))
			if err != nil {
				t.Fatal(err)
			}
			if src.text != test.want || src.truncated {
				t.Errorf("got %q, truncated %t, want %q", src.text, src.truncated, test.want)
			}
		})
	}
}

func TestBinary(t *testing.T) {
	for name, content := range map[string]string{
		"NUL":       "package main\x00",
		"UTF-16":    "\xff\xfea\x00\x00\x00",
		"UTF-32 LE": "\xff\xfe\x00\x00a\x00\x00\x00",
	} {
		if _, err := quicklook.Render(t.Context(), writeFile(t, "a.go", content), goType); !errors.Is(err, errBinary) {
			t.Errorf("%s: got error %v, want %v", name, err, errBinary)
		}
	}
}

func TestTruncate(t *testing.T) {
	for _, test := range []struct {
		name, content string
		size          int // of the text
		truncated     bool
	}{
		{"exact size", strings.Repeat("a", maxShown), maxShown, false},
		{"one byte more", strings.Repeat("a", maxShown+1), maxShown, true},
		{"split character", "a" + strings.Repeat("é", maxShown/2), maxShown - 1, true},
		{"split 4 byte character", "a" + strings.Repeat("😀", maxShown/4), maxShown - 3, true},
	} {
		src, err := readSource(writeFile(t, "a.go", test.content))
		if err != nil {
			t.Fatal(err)
		}
		if len(src.text) != test.size || src.truncated != test.truncated || !strings.HasPrefix(test.content, src.text) {
			t.Errorf("%s: got %d bytes, truncated %t, want the first %d bytes, truncated %t",
				test.name, len(src.text), src.truncated, test.size, test.truncated)
		}
	}
}
