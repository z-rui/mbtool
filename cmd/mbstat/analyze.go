package main

import (
	"bufio"
	"bytes"
	"cmp"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	counterMaxItems = flag.Int("count", 15, "")
)

type Counter map[string]int

func mapKeys[K comparable, V any, M ~map[K]V](m M) (keys []K) {
	keys = make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return
}

func (cc Counter) WriteTo(w io.Writer) (n int64, err error) {
	keys := mapKeys(cc)
	slices.SortFunc(keys, func(a, b string) int {
		x := cc[a]
		y := cc[b]
		return -cmp.Compare(x, y)
	})
	k := len(keys)
	if k > *counterMaxItems {
		k = *counterMaxItems
	}
	nn, err := fmt.Fprintf(w, "{")
	if err != nil {
		return
	}
	n += int64(nn)
	for _, key := range keys[:k] {
		nn, err = fmt.Fprintf(w, "%s: %d, ", key, cc[key])
		if err != nil {
			return
		}
		n += int64(nn)
	}
	if len(keys) > *counterMaxItems {
		nn, err = fmt.Fprintf(w, "...}")
	} else {
		nn, err = fmt.Fprintf(w, "}")
	}
	if err != nil {
		return
	}
	n += int64(nn)
	return
}

func (cc Counter) String() string {
	w := bytes.NewBuffer(nil)
	cc.WriteTo(w)
	return w.String()
}

const maxWordLen = 5

type AnalyzerStats struct {
	NumCodeChars   int
	NumChars       int
	NumInputUnits  int
	NumAutoCommit  int
	NumCollisions  int
	RealCollisions Counter
	UnCodedChars   Counter

	RuneLengths  []Counter
	WordLengths  []Counter
	WordByLength []Counter
	UnknownWord  Counter
}

func NewAnalyzerStats(maxCodeLen int) *AnalyzerStats {
	s := &AnalyzerStats{
		RealCollisions: make(Counter),
		UnCodedChars:   make(Counter),
		RuneLengths:    make([]Counter, maxCodeLen),
		WordLengths:    make([]Counter, maxCodeLen),
		WordByLength:   make([]Counter, maxWordLen),
		UnknownWord:    make(Counter),
	}
	for i := 0; i < maxCodeLen; i++ {
		s.RuneLengths[i] = make(Counter)
		s.WordLengths[i] = make(Counter)
	}
	for i := 0; i < maxWordLen; i++ {
		s.WordByLength[i] = make(Counter)
	}
	return s
}

func (s *AnalyzerStats) Dump(w io.Writer) {
	totalKeys := s.NumCodeChars + s.NumInputUnits - s.NumAutoCommit
	fmt.Fprintf(w, "总字数：%d\t平均词长%.2f\n", s.NumChars, float64(s.NumChars)/float64(s.NumInputUnits))
	fmt.Fprintf(w, "总码长：%d\t平均每词%.2f\n", s.NumCodeChars, float64(s.NumCodeChars)/float64(s.NumInputUnits))
	fmt.Fprintf(w, "总击键：%d\t平均每字%.2f\n", totalKeys, float64(totalKeys)/float64(s.NumChars))
	fmt.Fprintf(w, "重码率（非首选）：%.2f%%\n", 100*float64(len(s.RealCollisions))/float64(s.NumInputUnits))
	fmt.Fprintf(w, "重码率（含首选）：%.2f%%\n", 100*float64(s.NumCollisions)/float64(s.NumInputUnits))
	fmt.Fprintf(w, "码表外字(%d)：%v\n", len(s.UnCodedChars), s.UnCodedChars)
	for i := 0; i < len(s.RuneLengths); i++ {
		fmt.Fprintf(w, "%d码字(%d): %v\n", i+1, len(s.RuneLengths[i]), s.RuneLengths[i])
		if len(s.WordLengths[i]) > 0 {
			fmt.Fprintf(w, "%d码词(%d): %v\n", i+1, len(s.WordLengths[i]), s.WordLengths[i])
		}
	}
	fmt.Fprintf(w, "非首选重码(%d): %v\n", len(s.RealCollisions), s.RealCollisions)
	for i, v := range s.WordByLength {
		more := ""
		if i == len(s.WordByLength)-1 {
			more = "以上"
		}
		fmt.Fprintf(w, "%d字%s词(%d): %v\n", i+2, more, len(v), v)
	}
	fmt.Fprintf(w, "未编码词(%d): %v\n", len(s.UnknownWord), s.UnknownWord)
}

type Analyzer struct {
	out    *bufio.Writer
	lookup *LookupTable

	stats *AnalyzerStats
}

func max[T cmp.Ordered](a, b T) T {
	if a < b {
		return b
	}
	return a
}

func (a *Analyzer) AnalyzeLine(line []byte) error {
	formatter := &OutputFormatter{
		out:      a.out,
		maxWidth: 80,
		text:     bytes.NewBuffer(nil),
		code:     bytes.NewBuffer(nil),
	}
	defer formatter.Flush()
	unkBuffer := []byte{}
	unkCounter := 0
	for {
		if len(line) < 1 || line[0] == '\n' {
			break
		}
		n, code := a.lookup.LookupLongest(line)
		text := string(line[:n])
		stats := a.stats
		isCollision := false
		isDefault := true
		appendUnk := false
		if code != "" {
			uc := utf8.RuneCountInString(text)
			stats.NumChars += uc
			stats.NumCodeChars += len(code)
			stats.NumInputUnits++
			candidates := a.lookup.CodeToText[code]
			if len(candidates) > 1 {
				stats.NumCollisions++
				isCollision = true
			}
			isDefault = candidates[0] == text
			if !isDefault {
				stats.RealCollisions[text]++
			}
			if len(code) == a.lookup.MaxCodeLen && isDefault {
				stats.NumAutoCommit++
			}
			if uc == 1 {
				stats.RuneLengths[len(code)-1][text]++
				if !strings.ContainsAny(text, "的了一是他个我") {
					appendUnk = true
				}
			} else {
				stats.WordLengths[len(code)-1][text]++
				i := uc - 2
				if i >= maxWordLen {
					i = maxWordLen - 1
				}
				stats.WordByLength[i][text]++
			}
		} else {
			r, n := utf8.DecodeRuneInString(text)
			if len(text) == n && unicode.Is(unicode.Han, r) {
				stats.UnCodedChars[text]++
				code = "!!"
			}
		}
		if appendUnk {
			unkCounter++
			unkBuffer = append(unkBuffer, text...)
		} else {
			if unkCounter > 1 {
				stats.UnknownWord[string(unkBuffer)]++
			}
			unkCounter = 0
			unkBuffer = unkBuffer[:0]
		}
		if !isDefault {
			code += "!"
		} else if isCollision {
			code += "*"
		}
		formatter.Append(text, code)
		line = line[n:]
	}
	return nil
}

func NewAnalyzer(w io.Writer, lookup *LookupTable) *Analyzer {
	return &Analyzer{
		out:    bufio.NewWriter(w),
		lookup: lookup,
		stats:  NewAnalyzerStats(lookup.MaxCodeLen),
	}
}

func (a Analyzer) Analyze(r io.Reader) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		a.AnalyzeLine(sc.Bytes())
		a.out.WriteByte('\n')
	}
	a.stats.Dump(a.out)
	a.out.Flush()
}
