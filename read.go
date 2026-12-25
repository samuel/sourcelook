package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// maxShown is how much of a file is read and shown, in bytes.
const maxShown = 2 << 20

var errBinary = errors.New("not a text file")

// source is the text of a file.
type source struct {
	text      string // UTF-8 with lines that end in \n
	truncated bool   // the file is larger than maxShown
}

func readSource(path string) (source, error) {
	f, err := os.Open(path)
	if err != nil {
		return source{}, err
	}
	defer f.Close() //nolint:errcheck // the file is only read
	b, err := io.ReadAll(io.LimitReader(f, maxShown+1))
	if err != nil {
		return source{}, err
	}
	var src source
	if len(b) > maxShown {
		b = b[:maxShown]
		src.truncated = true
	}
	text, err := decode(b, src.truncated)
	if err != nil {
		return source{}, err
	}
	src.text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
	return src, nil
}

// decode converts UTF-8, UTF-16 with a byte order mark, or Latin-1 to UTF-8. If b is truncated then it can
// end with a part of a character, which is removed.
func decode(b []byte, truncated bool) (string, error) {
	var text string
	switch {
	case bytes.HasPrefix(b, []byte{0xfe, 0xff}):
		text = decodeUTF16(b[2:], func(b []byte) uint16 { return uint16(b[0])<<8 | uint16(b[1]) })
	case bytes.HasPrefix(b, []byte{0xff, 0xfe}):
		text = decodeUTF16(b[2:], func(b []byte) uint16 { return uint16(b[1])<<8 | uint16(b[0]) })
	default:
		b = bytes.TrimPrefix(b, []byte("\ufeff"))
		if truncated {
			b = trimPartialRune(b)
		}
		if utf8.Valid(b) {
			text = string(b)
		} else {
			text = decodeLatin1(b)
		}
	}
	if strings.ContainsRune(text, 0) {
		return "", errBinary
	}
	return text, nil
}

func decodeUTF16(b []byte, unit func([]byte) uint16) string {
	units := make([]uint16, 0, len(b)/2)
	for ; len(b) >= 2; b = b[2:] {
		units = append(units, unit(b))
	}
	return string(utf16.Decode(units))
}

func decodeLatin1(b []byte) string {
	runes := make([]rune, len(b))
	for i, c := range b {
		runes[i] = rune(c)
	}
	return string(runes)
}

func trimPartialRune(b []byte) []byte {
	for i := len(b) - 1; i >= max(0, len(b)-utf8.UTFMax); i-- {
		if utf8.RuneStart(b[i]) {
			if !utf8.FullRune(b[i:]) {
				return b[:i]
			}
			break
		}
	}
	return b
}
