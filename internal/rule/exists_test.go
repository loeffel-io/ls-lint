package rule

import (
	"errors"
	"reflect"
	"strconv"
	"sync"
	"testing"
)

func TestExists_GetParameters(t *testing.T) {
	tests := []*struct {
		params   []string
		expected []string
		err      error
	}{
		{params: []string{"3"}, expected: []string{"3"}, err: nil},
		{params: []string{"0"}, expected: []string{"0"}, err: nil},
		{params: []string{"1-4"}, expected: []string{"1-4"}, err: nil},
		{params: []string{"-1"}, expected: []string{"0"}, err: strconv.ErrSyntax},
		{params: []string{"2342323423234"}, expected: []string{"0"}, err: strconv.ErrRange},
		{params: []string{"1-"}, expected: []string{"0"}, err: strconv.ErrSyntax},
		{params: []string{"1-2342323423234"}, expected: []string{"0"}, err: strconv.ErrRange},
	}

	i := 0
	for _, test := range tests {
		rule := new(Exists).Init()

		err := rule.SetParameters(test.params)
		if !errors.Is(err, test.err) {
			t.Errorf("Test %d failed with unmatched error - %e", i, err)
			return
		}

		params := rule.GetParameters()
		if !reflect.DeepEqual(params, test.expected) {
			t.Errorf("Test %d failed with unmatched return value - %+v", i, params)
			return
		}

		i++
	}
}

func TestExists_Validate(t *testing.T) {
	tests := []*struct {
		rule  *Exists
		fail  bool
		count uint16
		valid bool
		err   error
	}{
		{rule: &Exists{name: "exists", exclusive: true, min: 1, max: 1, count: 1, RWMutex: new(sync.RWMutex)}, fail: true, count: 1, valid: true, err: nil},
		{rule: &Exists{name: "exists", exclusive: true, min: 1, max: 3, count: 0, RWMutex: new(sync.RWMutex)}, fail: true, count: 0, valid: false, err: nil},
		{rule: &Exists{name: "exists", exclusive: true, min: 3, max: 6, count: 8, RWMutex: new(sync.RWMutex)}, fail: true, count: 8, valid: false, err: nil},
		{rule: &Exists{name: "exists", exclusive: true, min: 3, max: 6, count: 6, RWMutex: new(sync.RWMutex)}, fail: false, count: 7, valid: true, err: nil},
	}

	i := 0
	for _, test := range tests {
		valid, err := test.rule.Validate("", "", test.fail)

		if !errors.Is(err, test.err) {
			t.Errorf("Test %d failed with unmatched error - %e", i, err)
			return
		}

		if test.rule.count != test.count {
			t.Errorf("Test %d failed with unmatched count value - %d", i, test.rule.count)
			return
		}

		if valid != test.valid {
			t.Errorf("Test %d failed with unmatched return value - %+v", i, valid)
			return
		}

		i++
	}
}

func TestExists_GetErrorMessage(t *testing.T) {
	tests := []*struct {
		params   []string
		names    []string
		expected string
	}{
		{params: []string{"1"}, names: []string{}, expected: "exists:1 (found 0)"},
		{params: []string{"0"}, names: []string{"src/b.js", "src/a.js"}, expected: "exists:0 (found 2: src/a.js, src/b.js)"},
		{params: []string{"1-2"}, names: []string{"src/a.js"}, expected: "exists:1-2 (found 1: src/a.js)"},
	}

	i := 0
	for _, test := range tests {
		rule := new(Exists)
		rule.Init()

		if err := rule.SetParameters(test.params); err != nil {
			t.Errorf("Test %d failed with unmatched error - %e", i, err)
			return
		}

		for _, name := range test.names {
			// the linter counts first, then records the name
			if _, err := rule.Validate(name, "", false); err != nil {
				t.Errorf("Test %d failed with unmatched error - %e", i, err)
				return
			}
			rule.AddName(name)
		}

		if res := rule.GetErrorMessage(); res != test.expected {
			t.Errorf("Test %d failed with unmatched error message - expected %s, got %s", i, test.expected, res)
			return
		}

		i++
	}
}
