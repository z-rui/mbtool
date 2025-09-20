package mbtool

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"unicode/utf8"
)

// ErrMissingRuneCode 表示由于缺少某字符的定义而无法编码
type ErrMissingRuneCode struct {
	Rune rune // 无法编码的字符
}

func (err ErrMissingRuneCode) Error() string {
	return fmt.Sprintf("找不到“%c”的定义", err.Rune)
}

// PhraseRule 表示词组规则。
// EncodeStemCodes 方法接受一组构词码。每个构词码对应一个字。输出该词对应的编码。
type PhraseRule interface {
	EncodeStemCodes(stemCodes []string) (string, error)
}

// CodeTable 表示码表。
type CodeTable struct {
	CodeToText map[string][]string // 编码到候选
	StemCode   map[rune]string     // 构词码
	FullCode   map[rune]string     // 单字的全码
	PhraseRule PhraseRule          // 构词规则，设为 nil 则禁止构词
}

// NewCodeTable 创建一个新的码表。
func NewCodeTable() *CodeTable {
	return &CodeTable{
		CodeToText: make(map[string][]string),
		StemCode:   make(map[rune]string),
		FullCode:   make(map[rune]string),
	}
}

// AddStem 将 code 添加为 text 的构词码。
// text 必须是单字。
func (t *CodeTable) AddStem(code string, text string) error {
	r, n := utf8.DecodeRuneInString(text)
	if n != len(text) {
		return fmt.Errorf("构词码只能用于单字，不可用于“%s”", text)
	}
	code0, ok := t.StemCode[r]
	if ok {
		log.Printf("“%c”已有构词码%s；新构词码%s", r, code0, code)
	}
	if code == "" {
		return fmt.Errorf("“%s”：构词码不能为空", text)
	}
	t.StemCode[r] = code
	return nil
}

// Add 将 code 添加为 text 的编码。
func (t *CodeTable) Add(code string, text string) error {
	if code == "" {
		return fmt.Errorf("“%s”：编码不能为空", text)
	}
	texts := t.CodeToText[code]
	if !slices.Contains(texts, text) {
		t.CodeToText[code] = append(texts, text)
	}
	if r, n := utf8.DecodeRuneInString(text); n == len(text) {
		if _, ok := t.FullCode[r]; !ok {
			t.FullCode[r] = code
		}
	}
	return nil
}

// EncodeRune 为单字 r 编码
func (t *CodeTable) EncodeRune(r rune) (string, error) {
	if code, ok := t.FullCode[r]; ok {
		return code, nil
	}
	return "", ErrMissingRuneCode{r}
}

// EncodePhrase 为词组 w 编码。w 必须是 2 字及以上词。
// 如果 PhraseRule 为 nil 则拒绝编码。
func (t *CodeTable) EncodePhrase(w []rune) (string, error) {
	stemCodes := make([]string, len(w))
	for i, r := range w {
		if stem, ok := t.StemCode[r]; ok {
			stemCodes[i] = stem
		} else {
			return "", ErrMissingRuneCode{r}
		}
	}
	if t.PhraseRule == nil {
		return "", errors.New("构词规则未设置")
	}
	return t.PhraseRule.EncodeStemCodes(stemCodes)
}

// Encode 为 text 编码。
// text 可以是单字或词组。
// 如果
func (t *CodeTable) Encode(text string) (string, error) {
	r, n := utf8.DecodeRuneInString(text)
	if n == len(text) {
		return t.EncodeRune(r)
	} else {
		return t.EncodePhrase([]rune(text))
	}
}
