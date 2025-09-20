package main

import (
	"bufio"
	"bytes"

	"github.com/mattn/go-runewidth"
)

type OutputFormatter struct {
	out      *bufio.Writer
	maxWidth int

	text, code *bytes.Buffer
	width      int
}

func (f *OutputFormatter) Flush() {
	if f.width > 0 {
		f.text.WriteTo(f.out)
		f.text.Reset()
		f.out.WriteByte('\n')
		f.code.WriteTo(f.out)
		f.code.Reset()
		f.out.WriteByte('\n')
		f.width = 0
	}
}

func (f *OutputFormatter) Append(text, code string) {
	textWidth := runewidth.StringWidth(text)
	codeWidth := len(code)
	width := max(textWidth, codeWidth) + 1
	if f.width+width > f.maxWidth {
		f.Flush()
	}
	f.text.WriteString(text)
	for i := 0; i < width-textWidth; i++ {
		f.text.WriteByte(' ')
	}
	f.code.WriteString(code)
	for i := 0; i < width-codeWidth; i++ {
		f.code.WriteByte(' ')
	}
	f.width += width + 1
}
