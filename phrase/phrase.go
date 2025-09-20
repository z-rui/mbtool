// Package phrase 提供了几个词组编码的方案。
package phrase

import (
	"github.com/z-rui/mbtool"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// PredefinedPhraseRules 包含了一些预定义词组规则。
var PredefinedRules = map[string]mbtool.PhraseRule{
	"py":  SimpleRule{},
	"wb":  must(ParseTableRuleSet("2 2,1 1 2,1 1 1 -1")),
	"zm":  must(ParseTableRuleSet("2 2,1 2 1,1 1 1 1")),
	"zm5": must(ParseTableRuleSet("2 2,1 2 1,1 1 1 1,1 1 1 1 1")),
}
