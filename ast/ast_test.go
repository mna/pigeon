package ast

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

var charClasses = []string{
	"[]",
	"[]i",
	"[^]",
	"[^]i",
	"[a]",
	"[ab]i",
	"[^abc]i",
	`[\a]`,
	`[\b\nt]`,
	`[\b\nt\pL]`,
	`[\p{Greek}\tz\\\pN]`,
	`[-]`,
	`[--]`,
	`[---]`,
	`[a-z]`,
	`[a-zB0-9]`,
	`[A-Z]i`,
	`[a-]`,
	`[----]`,
	`[\x00-\x05]`,
}

var expChars = []string{
	"",
	"",
	"",
	"",
	"a",
	"ab",
	"abc",
	"\a",
	"\b\nt",
	"\b\nt",
	"\tz\\",
	"-",
	"--",
	"",
	"",
	"B",
	"",
	"a-",
	"-",
	"",
}

var expUnicodeClasses = [][]string{
	9:  {"L"},
	10: {"Greek", "N"},
	19: nil,
}

var expRanges = []string{
	13: "--",
	14: "az",
	15: "az09",
	16: "AZ",
	18: "--",
	19: "\x00\x05",
}

func TestCharClassParse(t *testing.T) {
	for i, c := range charClasses {
		m := NewCharClassMatcher(Pos{}, c)

		ic := strings.HasSuffix(c, "i")
		if m.IgnoreCase != ic {
			t.Errorf("%q: want ignore case: %t, got %t", c, ic, m.IgnoreCase)
		}
		iv := c[1] == '^'
		if m.Inverted != iv {
			t.Errorf("%q: want inverted: %t, got %t", c, iv, m.Inverted)
		}

		if n := utf8.RuneCountInString(expChars[i]); len(m.Chars) != n {
			t.Errorf("%q: want %d chars, got %d", c, n, len(m.Chars))
		} else if string(m.Chars) != expChars[i] {
			t.Errorf("%q: want %q, got %q", c, expChars[i], string(m.Chars))
		}

		if n := utf8.RuneCountInString(expRanges[i]); len(m.Ranges) != n {
			t.Errorf("%q: want %d chars, got %d", c, n, len(m.Ranges))
		} else if string(m.Ranges) != expRanges[i] {
			t.Errorf("%q: want %q, got %q", c, expRanges[i], string(m.Ranges))
		}

		if n := len(expUnicodeClasses[i]); len(m.UnicodeClasses) != n {
			t.Errorf("%q: want %d Unicode classes, got %d", c, n, len(m.UnicodeClasses))
		} else if n > 0 {
			want := expUnicodeClasses[i]
			got := m.UnicodeClasses
			for j, wantClass := range want {
				if wantClass != got[j] {
					t.Errorf("%q: range table %d: want %v, got %v", c, j, wantClass, got[j])
				}
			}
		}
	}
}

// The optional nodes Grammar.Init and Rule.DisplayName are nil if absent, so
// String must not dereference a nil receiver.
func TestNilString(t *testing.T) {
	if got := (*CodeBlock)(nil).String(); got != "<nil>" {
		t.Errorf("CodeBlock: want %q, got %q", "<nil>", got)
	}
	if got := (*StringLit)(nil).String(); got != "<nil>" {
		t.Errorf("StringLit: want %q, got %q", "<nil>", got)
	}
}

func TestCharClassOctalEscapes(t *testing.T) {
	cases := []struct {
		raw    string
		chars  []rune
		ranges []rune
	}{
		{raw: `[\000\177\200\277\377]`, chars: []rune{'\x00', '\x7f', '\u0080', '\u00bf', '\u00ff'}},
		{raw: `[\000-\377]`, ranges: []rune{'\x00', '\u00ff'}},
		{raw: `[\200-\277]`, ranges: []rune{'\u0080', '\u00bf'}},
		{raw: `[\400]`},
		{raw: `[\400-\477]`, chars: []rune{'-'}},
		{raw: `[\777]`},
	}
	for _, tc := range cases {
		m := NewCharClassMatcher(Pos{}, tc.raw)
		if !slices.Equal(m.Chars, tc.chars) {
			t.Errorf("%q: want chars %q, got %q", tc.raw, tc.chars, m.Chars)
		}
		if !slices.Equal(m.Ranges, tc.ranges) {
			t.Errorf("%q: want ranges %q, got %q", tc.raw, tc.ranges, m.Ranges)
		}
	}
}
