package ast

import (
	"reflect"
	"testing"
)

func TestValidateRules(t *testing.T) {
	pos := func(line int) Pos {
		return Pos{Filename: "g.peg", Line: line, Col: 1}
	}
	ruleRef := func(line int, name string) *RuleRefExpr {
		ref := NewRuleRefExpr(pos(line))
		ref.Name = NewIdentifier(pos(line), name)
		return ref
	}
	rule := func(line int, name string, expr Expression) *Rule {
		r := NewRule(pos(line), NewIdentifier(pos(line), name))
		r.Expr = expr
		return r
	}
	seq := func(line int, exprs ...Expression) *SeqExpr {
		s := NewSeqExpr(pos(line))
		s.Exprs = exprs
		return s
	}
	recovery := func(line int, expr, recoverExpr Expression) *RecoveryExpr {
		r := NewRecoveryExpr(pos(line))
		r.Expr = expr
		r.RecoverExpr = recoverExpr
		return r
	}

	tests := []struct {
		name  string
		rules []*Rule
		want  []string
	}{
		{
			name: "valid grammar reports nothing",
			rules: []*Rule{
				rule(1, "A", ruleRef(1, "B")),
				rule(2, "B", NewLitMatcher(pos(2), "b")),
			},
		},
		{
			name: "reference to undefined rule is reported",
			rules: []*Rule{
				rule(1, "A", ruleRef(1, "Missing")),
			},
			want: []string{
				"g.peg:1:1 (0): rule A references undefined rule Missing",
			},
		},
		{
			name: "nested references to undefined rules are reported in source order",
			rules: []*Rule{
				rule(1, "A", seq(1, ruleRef(1, "Missing1"), ruleRef(2, "B"))),
				rule(3, "B", seq(3, NewLitMatcher(pos(3), "b"), ruleRef(4, "Missing2"))),
			},
			want: []string{
				"g.peg:1:1 (0): rule A references undefined rule Missing1",
				"g.peg:4:1 (0): rule B references undefined rule Missing2",
			},
		},
		{
			name: "references inside recovery expressions are reported",
			rules: []*Rule{
				rule(1, "A", recovery(1, ruleRef(1, "Missing1"), seq(2, NewThrowExpr(pos(2)), ruleRef(2, "Missing2")))),
			},
			want: []string{
				"g.peg:1:1 (0): rule A references undefined rule Missing1",
				"g.peg:2:1 (0): rule A references undefined rule Missing2",
			},
		},
		{
			name: "rule defined more than once is reported at each later definition",
			rules: []*Rule{
				rule(1, "A", ruleRef(1, "B")),
				rule(2, "B", NewLitMatcher(pos(2), "b1")),
				rule(3, "B", NewLitMatcher(pos(3), "b2")),
				rule(4, "B", NewLitMatcher(pos(4), "b3")),
			},
			want: []string{
				"g.peg:3:1 (0): rule B is defined more than once, first definition at g.peg:2:1 (0)",
				"g.peg:4:1 (0): rule B is defined more than once, first definition at g.peg:2:1 (0)",
			},
		},
		{
			name: "grammar from issue 84 reports duplicate and undefined references",
			rules: []*Rule{
				rule(1, "A", ruleRef(1, "B")),
				rule(2, "B", ruleRef(2, "Missing")),
				rule(3, "B", NewLitMatcher(pos(3), "b")),
			},
			want: []string{
				"g.peg:2:1 (0): rule B references undefined rule Missing",
				"g.peg:3:1 (0): rule B is defined more than once, first definition at g.peg:2:1 (0)",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidateRules(&Grammar{Rules: tt.rules})

			var got []string
			for _, err := range errs {
				got = append(got, err.Error())
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("want:\n%q\ngot:\n%q", tt.want, got)
			}
		})
	}
}
