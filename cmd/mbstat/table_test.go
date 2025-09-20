package main

import (
	"testing"

	"github.com/z-rui/mbtool"
)

var table *LookupTable

func init() {
	codeTable := mbtool.NewCodeTable()
	codeTable.Add("ABCD", "你")
	codeTable.Add("EFGH", "好")
	codeTable.Add("IJKL", "吗")
	codeTable.Add("ABEF", "你好")
	codeTable.Add("AEIJ", "你好吗")
	table = NewLookupTable(codeTable)
}

func testLookupLongestCase(t *testing.T, inputStr, expectedMatch, expectedCode string) {
	b := []byte(inputStr)
	n, code := table.LookupLongest(b)
	if s := string(b[:n]); s != expectedMatch {
		t.Fatalf("输入“%s”应匹配词组“%s”，实为“%s”", inputStr, expectedMatch, s)
	}
	if code != expectedCode {
		t.Errorf("词组“%s”编码应为%s，实为%s", expectedMatch, expectedCode, code)
	}
}

func TestLookupLongest(t *testing.T) {
	testLookupLongestCase(t, "你", "你", "ABCD")
	testLookupLongestCase(t, "你好", "你好", "ABEF")
	testLookupLongestCase(t, "你真好", "你", "ABCD")
	testLookupLongestCase(t, "你好吗", "你好吗", "AEIJ")
	testLookupLongestCase(t, "你好漂亮", "你好", "ABEF")
	testLookupLongestCase(t, "你好吗？", "你好吗", "AEIJ")
}
