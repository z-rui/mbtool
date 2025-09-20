package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/z-rui/mbtool"
	"github.com/z-rui/mbtool/phrase"
	"golang.org/x/exp/slices"
)

var (
	phraseRule mbtool.PhraseRule

	// 输入选项
	altFormat = flag.Bool("a", false, "输入采用输出格式。若为true，则也采用oCodeSep、textSep和stemPrefix")
	iCodeSep  = flag.String("S", "\t", "输入代码和候选之间的分隔符")
	// 输出选项
	outputFile = flag.String("o", "", "输出文件名。设为空则输出到标准输出")
	oCodeSep   = flag.String("s", "\t", "输出代码和候选之间的分隔符")
	textSep    = flag.String("t", "", "候选之间的分隔符。设为空则一行内只有一个候选")
	inlineStem = flag.Bool("I", false, "行内输出构词码（不可与textSep同用）")
	stemPrefix = flag.String("p", "", "构词码前缀。设为空则禁用构词码")
	lowerCase  = flag.Bool("l", false, "代码用小写字母")
)

func mapKeys[K comparable, V any, M ~map[K]V](m M) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func init() {
	predefinedRules := mapKeys(phrase.PredefinedRules)
	slices.Sort(predefinedRules)
	flag.Func("w",
		fmt.Sprintf("词组规则。若不为空则为词组码表生成模式。预定义的规则有：%v", predefinedRules),
		func(s string) error {
			var ok bool
			phraseRule, ok = phrase.PredefinedRules[s]
			if !ok {
				var rule phrase.TableRuleSet
				err := rule.UnmarshalText([]byte(s))
				if err != nil {
					return err
				}
				phraseRule = rule
			}
			return nil
		})
}

func mustOpen(filename string) *os.File {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	return f
}

func loadCodeTable() *mbtool.CodeTable {
	parseOpts := mbtool.ParseOptions{
		AltFormat:  *altFormat,
		CodeSep:    *iCodeSep,
		TextSep:    *textSep,
		StemPrefix: *stemPrefix,
	}
	if *altFormat {
		parseOpts.CodeSep = *oCodeSep
	}

	table := mbtool.NewCodeTable()
	table.PhraseRule = phraseRule

	var err error
	if inputFiles := flag.Args(); len(inputFiles) == 0 {
		log.Print("从标准输入中读取码表……")
		err = mbtool.ParseToCodeTable(table, os.Stdin, parseOpts)
	} else {
		for _, filename := range inputFiles {
			f := mustOpen(filename)
			err = mbtool.ParseToCodeTable(table, f, parseOpts)
			f.Close()
			if err != nil {
				break
			}
		}
	}
	if err != nil {
		log.Fatal(err)
	}
	return table
}

func dumpCodeTable(table *mbtool.CodeTable) {
	textCount := 0
	for _, texts := range table.CodeToText {
		textCount += len(texts)
	}
	codeCount := len(table.CodeToText)
	log.Printf("静态重码率%.2f%%", float64(textCount-codeCount)/float64(codeCount))
	dumpOpts := mbtool.DumpOptions{
		CodeSep:    *oCodeSep,
		TextSep:    *textSep,
		StemPrefix: *stemPrefix,
		InlineStem: *inlineStem,
	}
	if *lowerCase {
		dumpOpts.CodeFold = strings.ToLower
	}
	out := os.Stdout
	if *outputFile != "" {
		f, err := os.Create(*outputFile)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		out = f
	}
	if err := mbtool.DumpCodeTable(out, table, dumpOpts); err != nil {
		log.Fatal(err)
	}
}

func encodePhrases(w io.Writer, r io.Reader, table *mbtool.CodeTable) {
	out := bufio.NewWriter(w)
	defer out.Flush()

	sep := []byte(*iCodeSep)
	err := mbtool.ParseFile(r, func(line []byte) error {
		fields := bytes.Split(line, sep)
		text := fields[0]
		var payloads [][]byte
		if len(fields) == 1 {
			payloads = [][]byte{text}
		} else {
			payloads = bytes.Fields(fields[1])
		}
		for _, payload := range payloads {
			r, _ := utf8.DecodeRune(payload)
			if _, ok := table.FullCode[r]; ok {
				code, err := table.Encode(string(payload))
				if err != nil {
					log.Printf("无法编码“%s”：%s", text, err)
				} else {
					fmt.Fprintf(out, "%s%s%s\n", text, *oCodeSep, code)
				}
			} else {
				fmt.Fprintf(out, "%s%s%s\n", text, *oCodeSep, payload)
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	flag.Parse()

	table := loadCodeTable()
	if phraseRule != nil {
		encodePhrases(os.Stdout, os.Stdin, table)
	} else {
		dumpCodeTable(table)
	}
}
