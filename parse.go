package mbtool

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"unicode/utf8"
)

// ParseOptions 为输入选项。用于 ParseOptions。
// 如果 AltFormat == true，则 CodeSep, TextSep, StemPrefix 用于解析输入。
// 否则默认为三个域：候选、代码和构词码。
type ParseOptions struct {
	AltFormat  bool   // 替代输入格式：输入为代码在前，候选在后（同输出格式）。
	CodeSep    string // 代码和候选的分隔符
	TextSep    string // AltFormat == true 时作为候选的分隔符
	StemPrefix string // AltFormat == true 时作为构词码的前缀
}

type parser struct {
	AltFormat  bool
	CodeSep    []byte
	TextSep    []byte
	StemPrefix []byte
}

func isSingleRune(s string) bool {
	_, n := utf8.DecodeRuneInString(s)
	return n == len(s)
}

func (p *parser) ParseLine(t *CodeTable, line []byte) error {
	split := bytes.Split(line, p.CodeSep)
	text := string(split[0])
	var code string
	var err error
	if len(split) < 2 {
		err = fmt.Errorf("无效输入行，只有%d个域: %s", len(split), line)
	} else {
		code = string(split[1])
		if len(split) > 2 {
			err = t.AddStem(string(split[2]), text)
		}
	}
	if err != nil {
		return err
	}
	return t.Add(code, text)
}

func (p *parser) ParseLineAlt(t *CodeTable, line []byte) (err error) {
	split := bytes.SplitN(line, p.CodeSep, 2)
	if len(split) < 2 {
		return fmt.Errorf("无效输入行，只有%d个域: %s", len(split), line)
	}
	isStem := false
	code := split[0]
	if len(p.StemPrefix) > 0 && bytes.HasPrefix(code, p.StemPrefix) {
		isStem = true
		code = code[len(p.StemPrefix):]
	}
	var texts [][]byte
	if len(p.TextSep) == 0 {
		texts = [][]byte{split[1]}
	} else {
		texts = bytes.Split(split[1], p.TextSep)
	}
	codeStr := string(code)
	for _, text := range texts {
		text := string(text)
		var err error
		if isStem {
			err = t.AddStem(codeStr, text)
		} else {
			err = t.Add(codeStr, text)
		}
		if err != nil {
			break
		}
	}
	return
}

func (p *parser) Parse(t *CodeTable, r io.Reader) error {
	return ParseFile(r, func(line []byte) error {
		var err error
		if p.AltFormat {
			err = p.ParseLineAlt(t, line)
		} else {
			err = p.ParseLine(t, line)
		}
		if err != nil {
			log.Print(err)
		}
		return nil
	})
}

// ParseToCodeTable 从 io.Reader 中读取码表条目。
func ParseToCodeTable(t *CodeTable, r io.Reader, opts ParseOptions) error {
	if len(opts.CodeSep) == 0 {
		return errors.New("代码分隔符不可为空")
	}
	p := &parser{
		AltFormat:  opts.AltFormat,
		CodeSep:    []byte(opts.CodeSep),
		TextSep:    []byte(opts.CodeSep),
		StemPrefix: []byte(opts.StemPrefix),
	}
	return p.Parse(t, r)
}

func ParseFile(r io.Reader, callback func(line []byte) error) error {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		err := callback(line)
		if err != nil {
			return err
		}
	}
	return sc.Err()
}
