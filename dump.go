package mbtool

import (
	"bufio"
	"cmp"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/exp/slices"
)

// DumpOptions 为输出选项。用于 DumpCodeTable。
type DumpOptions struct {
	CodeSep    string // 代码和候选的分隔符
	TextSep    string // 候选的分隔符，为空时每行只有一个候选
	StemPrefix string // 构词码的前缀，为空时不输出构词码
	InlineStem bool   // 构词码放在同行

	CodeFold func(string) string // 代码输出转换（大小写等）
}

func mapKeys[K comparable, V any, M ~map[K]V](m M) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func dumpCode(out *bufio.Writer, code string, fold func(string) string) {
	if fold != nil {
		code = fold(code)
	}
	out.WriteString(code)
}

// DumpCodeTable 将码表输出。
func DumpCodeTable(w io.Writer, t *CodeTable, opts DumpOptions) error {
	if opts.TextSep != "" && opts.InlineStem {
		return errors.New("候选分隔符和行内构词码不可同时使用")
	}
	out := bufio.NewWriter(w)
	defer out.Flush()

	allCodes := mapKeys(t.CodeToText)
	slices.Sort(allCodes)

	for _, code := range allCodes {
		texts := t.CodeToText[code]
		if opts.TextSep != "" {
			dumpCode(out, code, opts.CodeFold)
			out.WriteString(opts.CodeSep)
			out.WriteString(strings.Join(texts, opts.TextSep))
			out.WriteByte('\n')
		} else {
			for _, text := range texts {
				dumpCode(out, code, opts.CodeFold)
				out.WriteString(opts.CodeSep)
				out.WriteString(text)
				if opts.InlineStem {
					r, n := utf8.DecodeRuneInString(text)
					if n == len(text) {
						if stem, ok := t.StemCode[r]; ok {
							out.WriteString(opts.CodeSep)
							dumpCode(out, stem, opts.CodeFold)
						}
					}
				}
				out.WriteByte('\n')
			}
		}
	}

	if opts.StemPrefix != "" {
		allRunes := mapKeys(t.StemCode)
		slices.SortFunc(allRunes, func(a, b rune) int {
			return cmp.Compare(t.StemCode[a], t.StemCode[b])
		})
		for _, r := range allRunes {
			stem := t.StemCode[r]
			if opts.CodeFold != nil {
				stem = opts.CodeFold(stem)
			}
			out.WriteString(opts.StemPrefix)
			out.WriteString(stem)
			out.WriteString(opts.CodeSep)
			out.WriteRune(r)
			out.WriteByte('\n')
		}
	}
	return nil
}
