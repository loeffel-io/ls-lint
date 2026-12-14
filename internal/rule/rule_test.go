package rule

import "testing"

type ruleTest struct {
	value    string
	expected bool
	err      error
}

func TestRuleErrorMessages(t *testing.T) {
	tests := []struct {
		key      string
		expected string
	}{
		{key: "lowercase", expected: "lowercase"},
		{key: "camelcase", expected: "camelCase"},
		{key: "pascalcase", expected: "PascalCase"},
		{key: "snakecase", expected: "snake_case"},
		{key: "screamingsnakecase", expected: "SCREAMING_SNAKE_CASE"},
		{key: "kebabcase", expected: "kebab-case"},
	}

	for _, test := range tests {
		if res := RulesIndex[test.key].GetErrorMessage(); res != test.expected {
			t.Errorf("rule %s failed with unmatched error message - expected %s, got %s", test.key, test.expected, res)
		}
	}
}
