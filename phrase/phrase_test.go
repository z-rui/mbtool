package phrase

import (
	"fmt"
)

func ExampleSimpleRule() {
	rule := SimpleRule{}
	code, _ := rule.EncodeStemCodes([]string{"AB", "CD", "EF"})
	fmt.Println(code)
	// Output: ABCDEF
}

func ExampleTableRule() {
	rule := TableRule{1, 1, 1, -1}
	code, _ := rule.EncodeStemCodes([]string{"AB", "CD", "EF", "GH", "IJ"})
	fmt.Println(code)
	// Output: ACEI
}

func ExampleTableRuleSet() {
	ruleSet := TableRuleSet{
		{2, 2},
		{1, 1, 2},
		{1, 1, 1, -1},
	}
	code, _ := ruleSet.EncodeStemCodes([]string{"AB", "CD"})
	fmt.Println(code)
	code, _ = ruleSet.EncodeStemCodes([]string{"AB", "CD", "EF"})
	fmt.Println(code)
	code, _ = ruleSet.EncodeStemCodes([]string{"AB", "CD", "EF", "GH"})
	fmt.Println(code)
	code, _ = ruleSet.EncodeStemCodes([]string{"AB", "CD", "EF", "GH", "IJ"})
	fmt.Println(code)
	// Output:
	// ABCD
	// ACEF
	// ACEG
	// ACEI
}
