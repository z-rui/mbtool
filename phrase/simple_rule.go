package phrase

import "strings"

// SimpleRule 词组编码规则简单地将所有字的构词码连接在一起。
type SimpleRule struct{}

func (rule SimpleRule) EncodeStemCodes(stemCodes []string) (string, error) {
	return strings.Join(stemCodes, ""), nil
}
