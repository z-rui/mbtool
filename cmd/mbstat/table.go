package main

import (
	"bytes"
	"slices"
	"unicode/utf8"

	"github.com/z-rui/mbtool"
)

type LookupTable struct {
	*mbtool.CodeTable
	MaxCodeLen int

	words map[[2]rune][]string
}

func NewLookupTable(codeTable *mbtool.CodeTable) *LookupTable {
	t := &LookupTable{
		CodeTable: codeTable,
		words:     make(map[[2]rune][]string),
	}
	for code, texts := range t.CodeTable.CodeToText {
		for _, text := range texts {
			runes := []rune(text)
			if len(runes) == 1 {
				continue
			}
			id := [2]rune(runes[:2])
			wordCodes := t.words[id]
			if !slices.Contains(wordCodes, code) {
				t.words[id] = append(wordCodes, code)
			}
		}
		if len(code) > t.MaxCodeLen {
			t.MaxCodeLen = len(code)
		}
	}
	return t
}

func (t *LookupTable) LookupLongest(b []byte) (n int, code string) {
	r, n := utf8.DecodeRune(b)
	if r == utf8.RuneError {
		return
	}
	code, _ = t.FullCode[r]
	r1, _ := utf8.DecodeRune(b[n:])
	if r1 == utf8.RuneError {
		return
	}
	id := [2]rune{r, r1}
	wordCodes, ok := t.words[id]
	if !ok {
		return
	}
	for _, code1 := range wordCodes {
		for _, text := range t.CodeTable.CodeToText[code1] {
			if len(text) >= n && bytes.HasPrefix(b, []byte(text)) {
				if len(text) > n || len(code1) < len(code) {
					code = code1
				}
				n = len(text)
			}
		}
	}
	return
}
