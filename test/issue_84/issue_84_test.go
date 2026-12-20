package issue84

import (
	"strings"
	"testing"

	optimizedgrammar "github.com/mna/pigeon/test/issue_84/optimized-grammar"
)

func TestUndefinedRuleRef(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		want   any
		errMsg string
	}{
		{name: "later duplicate rule definition is used", input: "b", want: "b"},
		{name: "reference to undefined rule fails at runtime", input: "c", errMsg: "undefined rule: Missing"},
	}

	type parser func(string, []byte, ...any) (any, error)
	parsers := map[string]parser{
		"standard": func(filename string, b []byte, _ ...any) (any, error) {
			return Parse(filename, b)
		},
		"optimized-grammar": func(filename string, b []byte, _ ...any) (any, error) {
			return optimizedgrammar.Parse(filename, b)
		},
	}

	for name, parse := range parsers {
		for _, c := range cases {
			t.Run(name+": "+c.name, func(t *testing.T) {
				got, err := parse("", []byte(c.input))
				if c.errMsg != "" {
					if err == nil || !strings.Contains(err.Error(), c.errMsg) {
						t.Fatalf("want error to contain %q, got %v", c.errMsg, err)
					}
					return
				}
				if err != nil {
					t.Fatalf("want no error, got %v", err)
				}
				if got != c.want {
					t.Fatalf("want %v, got %v", c.want, got)
				}
			})
		}
	}
}
