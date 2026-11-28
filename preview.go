package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/text/encoding/charmap"
	textunicode "golang.org/x/text/encoding/unicode"
)

// filePreview reads only regular files, so special files cannot block the UI.
func filePreview(path string, info os.FileInfo) ([]string, bool) {
	if info == nil || !info.Mode().IsRegular() {
		return []string{"(unable to read file)"}, false
	}
	f, err := os.Open(path)
	if err != nil {
		return []string{"(unable to read file)"}, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, previewLimit+1))
	if err != nil {
		return []string{"(unable to read file)"}, false
	}
	truncated := len(data) > previewLimit
	if truncated {
		data = data[:previewLimit]
		// A valid UTF-8 character may straddle the read limit.
		for n := 1; n <= 3 && n <= len(data); n++ {
			if !utf8.FullRune(data[len(data)-n:]) && utf8.Valid(data[:len(data)-n]) {
				data = data[:len(data)-n]
				break
			}
		}
	}
	var text string
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}), bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		if len(data)%2 != 0 {
			if !truncated {
				return []string{"(binary file)"}, false
			}
			data = data[:len(data)-1]
		}
		decoded, err := textunicode.UTF16(textunicode.LittleEndian, textunicode.UseBOM).NewDecoder().String(string(data))
		if err != nil {
			return []string{"(binary file)"}, false
		}
		text = decoded
	case bytes.IndexByte(data, 0) >= 0:
		return []string{"(binary file)"}, false
	case utf8.Valid(data):
		text = string(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}))
	default:
		decoded, err := charmap.Windows1252.NewDecoder().String(string(data))
		if err != nil {
			return []string{"(binary file)"}, false
		}
		text = decoded
	}
	if len(data) == 0 {
		return []string{"(empty)"}, false
	}
	text = ansi.Strip(text)
	text = strings.Map(func(r rune) rune {
		switch r {
		case '\n':
			return r
		case '\t':
			return ' '
		default:
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}
	}, text)
	lines := strings.Split(text, "\n")
	if strings.HasSuffix(text, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines, truncated
}

func previewLines(lines []string, truncated bool, height, width int) []string {
	if height <= 0 {
		return nil
	}
	if len(lines) > height {
		truncated = true
	}
	if truncated {
		lines = append(append([]string(nil), lines[:min(len(lines), height-1)]...), "(truncated)")
	}
	result := make([]string, height)
	for i := range result {
		if i < len(lines) {
			result[i] = fit(lines[i], width)
		} else {
			result[i] = fit("", width)
		}
	}
	return result
}
