package phrase

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
)

// TableRule 词组编码规则按一定规律将各字的构词码的前若干码组合在一起，形成词组编码。
// 长度为 N 的规则可以编码 >= N 字词。
// 设第 i 个元素为 x。
// 如果 x > 0，表示使用第 i 个构词码的前 x 码；
// 如果 x < 0，表示使用倒数第 -i 个元素的前 -x 码。
type TableRule []int8

func (r TableRule) EncodeStemCodes(stemCodes []string) (string, error) {
	sum := 0
	for _, n := range r {
		sum += int(n)
	}
	b := make([]byte, 0, sum)
	for i, n := range r {
		if n < 0 {
			i = len(stemCodes) - (len(r) - i)
			n = -n
		}
		stem := stemCodes[i]
		if int(n) > len(stem) {
			return "", fmt.Errorf("%d字词规则“%v”无法使用构词码“%s”", len(stemCodes), r, stem)
		}
		b = append(b, stem[:n]...)
	}
	return string(b), nil
}

// UnmarshalText 将文本格式的规则描述转换为编码规则。
// 每个元素用十进制数表示，元素之间用空格分隔。
func (r *TableRule) UnmarshalText(text []byte) error {
	fields := bytes.Split(text, []byte{' '})
	*r = make(TableRule, len(fields))
	for i, b := range fields {
		v, err := strconv.ParseInt(string(b), 10, 8)
		if err != nil {
			return err
		}
		(*r)[i] = int8(v)
	}
	return nil
}

// TableRuleSet 表示一组词组编码规则，分别用于编码字数为2,3,...的词组。
// 字数过大的，用最后一个规则。
type TableRuleSet []TableRule

func (rs TableRuleSet) EncodeStemCodes(stemCodes []string) (string, error) {
	n := len(stemCodes)
	if n < 2 {
		return "", errors.New("至少需要2个字")
	}
	if n <= len(rs) {
		return rs[n-2].EncodeStemCodes(stemCodes)
	}
	return rs[len(rs)-1].EncodeStemCodes(stemCodes)
}

// UnmarshalText 将文本格式的规则描述转换为编码规则。
// 元素之间用 ',' 分隔。
func (rs *TableRuleSet) UnmarshalText(text []byte) error {
	fields := bytes.Split(text, []byte{','})
	*rs = make(TableRuleSet, len(fields))
	for i, b := range fields {
		var r TableRule
		err := r.UnmarshalText(b)
		if err != nil {
			return err
		}
		if len(r) > i+2 {
			return fmt.Errorf("%d字词规则“%s”有%d个部分", i+2, b, len(r))
		}
		(*rs)[i] = r
	}
	return nil
}

func ParseTableRuleSet(s string) (rs TableRuleSet, err error) {
	err = rs.UnmarshalText([]byte(s))
	return
}
