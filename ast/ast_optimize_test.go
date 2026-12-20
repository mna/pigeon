package ast

import (
	"reflect"
	"testing"
	// "github.com/pmezard/go-difflib/difflib"
	// goon "github.com/shurcooL/go-goon"
)

var cases = []struct {
	in  *Grammar
	out *Grammar
}{
	// Case 0
	{
		in: &Grammar{
			Rules: []*Rule{
				{
					Name: &Identifier{
						posValue: posValue{
							Val: "Input",
						},
					},
					Expr: &SeqExpr{
						Exprs: []Expression{
							&LitMatcher{
								posValue: posValue{
									Val: "a",
								},
							},
							&RuleRefExpr{
								Name: &Identifier{
									posValue: posValue{
										Val: "innerseq",
									},
								},
							},
							&AndExpr{
								Expr: &RuleRefExpr{
									Name: &Identifier{
										posValue: posValue{
											Val: "innerseq",
										},
									},
								},
							},
							&ChoiceExpr{
								Alternatives: []Expression{
									&LitMatcher{
										posValue: posValue{
											Val: "c1",
										},
									},
									&ChoiceExpr{
										Alternatives: []Expression{
											&LitMatcher{
												posValue: posValue{
													Val: "c2",
												},
											},
											&LitMatcher{
												posValue: posValue{
													Val: "c3",
												},
											},
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: "c4",
										},
									},
								},
							},
							&SeqExpr{
								Exprs: []Expression{
									&LitMatcher{
										posValue: posValue{
											Val: "s1",
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: "s2",
										},
									},
								},
							},
							&LitMatcher{
								posValue: posValue{
									Val: "c",
								},
							},
							&ChoiceExpr{
								Alternatives: []Expression{
									&LitMatcher{
										posValue: posValue{
											Val: "\n",
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: "\r",
										},
									},
									&CharClassMatcher{
										posValue: posValue{
											Val: "[\t]",
										},
										Chars: []rune{
											'\t',
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: "a",
										},
									},
								},
							},
						},
					},
				},
				{
					Name: &Identifier{
						posValue: posValue{
							Val: "innerseq",
						},
					},
					Expr: &LitMatcher{
						posValue: posValue{
							Val: "b",
						},
					},
				},
				{
					Name: &Identifier{
						posValue: posValue{
							Val: "innerseq2",
						},
					},
					Expr: &LitMatcher{
						posValue: posValue{
							Val: "b",
						},
					},
				},
			},
		},
		out: &Grammar{
			Rules: []*Rule{
				{
					Name: &Identifier{
						posValue: posValue{
							Val: "Input",
						},
					},
					Expr: &SeqExpr{
						Exprs: []Expression{
							&LitMatcher{
								posValue: posValue{
									Val: "ab",
								},
							},
							&AndExpr{
								Expr: &LitMatcher{
									posValue: posValue{
										Val: "b",
									},
								},
							},
							&ChoiceExpr{
								Alternatives: []Expression{
									&LitMatcher{
										posValue: posValue{
											Val: "c1",
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: "c2",
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: "c3",
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: "c4",
										},
									},
								},
							},
							&LitMatcher{
								posValue: posValue{
									Val: "s1s2c",
								},
							},
							&CharClassMatcher{
								posValue: posValue{
									Val: "[\\n\\r\\ta]",
								},
								Chars: []rune{
									'\n', '\r', '\t', 'a',
								},
							},
						},
					},
				},
			},
		},
	},
	// Case 1
	{
		in: &Grammar{
			Rules: []*Rule{
				{
					Name: &Identifier{
						posValue: posValue{
							Val: "x",
						},
					},
					Expr: &ChoiceExpr{
						Alternatives: []Expression{
							&SeqExpr{
								Exprs: []Expression{
									&RuleRefExpr{
										Name: &Identifier{
											posValue: posValue{
												Val: "y",
											},
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: ";",
										},
									},
								},
							},
							&SeqExpr{
								Exprs: []Expression{
									&LitMatcher{
										posValue: posValue{
											Val: "z",
										},
									},
									&RuleRefExpr{
										Name: &Identifier{
											posValue: posValue{
												Val: "b",
											},
										},
									},
								},
							},
						},
					},
				},
				{
					Name: &Identifier{
						posValue: posValue{
							Val: "y",
						},
					},
					Expr: &ChoiceExpr{
						Alternatives: []Expression{
							&LitMatcher{
								posValue: posValue{
									Val: "a",
								},
							},
							&RuleRefExpr{
								Name: &Identifier{
									posValue: posValue{
										Val: "b",
									},
								},
							},
						},
					},
				},
				{
					Name: &Identifier{
						posValue: posValue{
							Val: "b",
						},
					},
					Expr: &LitMatcher{
						posValue: posValue{
							Val: "b",
						},
					},
				},
			},
		},
		out: &Grammar{
			Rules: []*Rule{
				{
					Name: &Identifier{
						posValue: posValue{
							Val: "x",
						},
					},
					Expr: &ChoiceExpr{
						Alternatives: []Expression{
							&SeqExpr{
								Exprs: []Expression{
									&CharClassMatcher{
										posValue: posValue{
											Val: "[ab]",
										},
										Chars: []rune{
											'a', 'b',
										},
									},
									&LitMatcher{
										posValue: posValue{
											Val: ";",
										},
									},
								},
							},
							&LitMatcher{
								posValue: posValue{
									Val: "zb",
								},
							},
						},
					},
				},
			},
		},
	},
}

func TestOptimize(t *testing.T) {
	for i := range cases {
		Optimize(cases[i].in)
		if !reflect.DeepEqual(cases[i].in, cases[i].out) {
			t.Errorf("%d: not equal", i)
			// dumpin := goon.Sdump(cases[i].in)
			// dumpout := goon.Sdump(cases[i].out)
			// fmt.Println("=== want:")
			// fmt.Println(dumpout)
			// fmt.Println("=== got:")
			// fmt.Println(dumpin)
			// fmt.Println("=== diff:")
			// diff := difflib.UnifiedDiff{
			// 	A:        difflib.SplitLines(dumpout),
			// 	B:        difflib.SplitLines(dumpin),
			// 	FromFile: "want",
			// 	ToFile:   "got",
			// 	Context:  3,
			// }
			// text, _ := difflib.GetUnifiedDiffString(diff)
			// fmt.Println(text)
		}
	}
}

func TestOptimizeUndefinedRuleRef(t *testing.T) {
	ident := func(name string) *Identifier {
		return &Identifier{posValue: posValue{Val: name}}
	}
	ruleRef := func(name string) *RuleRefExpr {
		return &RuleRefExpr{Name: ident(name)}
	}
	lit := func(val string) *LitMatcher {
		return &LitMatcher{posValue: posValue{Val: val}}
	}
	rule := func(name string, expr Expression) *Rule {
		return &Rule{Name: ident(name), Expr: expr}
	}

	tests := []struct {
		name string
		in   []*Rule
		want []*Rule
	}{
		{
			name: "reference to undefined rule is kept",
			in: []*Rule{
				rule("A", ruleRef("Missing")),
			},
			want: []*Rule{
				rule("A", ruleRef("Missing")),
			},
		},
		{
			name: "duplicate rule with reference to undefined rule is kept",
			in: []*Rule{
				rule("A", ruleRef("B")),
				rule("B", ruleRef("Missing")),
				rule("B", lit("x")),
			},
			want: []*Rule{
				rule("A", ruleRef("B")),
				rule("B", ruleRef("Missing")),
				rule("B", lit("x")),
			},
		},
		{
			name: "nested references to undefined rules are kept",
			in: []*Rule{
				rule("A", &SeqExpr{Exprs: []Expression{
					lit("a"),
					&ZeroOrMoreExpr{Expr: ruleRef("Missing1")},
					&LabeledExpr{Label: ident("l"), Expr: ruleRef("Missing2")},
				}}),
			},
			want: []*Rule{
				rule("A", &SeqExpr{Exprs: []Expression{
					lit("a"),
					&ZeroOrMoreExpr{Expr: ruleRef("Missing1")},
					&LabeledExpr{Label: ident("l"), Expr: ruleRef("Missing2")},
				}}),
			},
		},
		{
			name: "defined rule next to undefined references is still inlined",
			in: []*Rule{
				rule("A", &ChoiceExpr{Alternatives: []Expression{
					ruleRef("Missing1"),
					ruleRef("Missing2"),
					ruleRef("B"),
				}}),
				rule("B", lit("b")),
			},
			want: []*Rule{
				rule("A", &ChoiceExpr{Alternatives: []Expression{
					ruleRef("Missing1"),
					ruleRef("Missing2"),
					lit("b"),
				}}),
			},
		},
		{
			name: "rule referencing undefined rule is not inlined",
			in: []*Rule{
				rule("A", ruleRef("B")),
				rule("B", &SeqExpr{Exprs: []Expression{lit("x"), ruleRef("Missing")}}),
			},
			want: []*Rule{
				rule("A", ruleRef("B")),
				rule("B", &SeqExpr{Exprs: []Expression{lit("x"), ruleRef("Missing")}}),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Grammar{Rules: tt.in}

			Optimize(g)

			want := &Grammar{Rules: tt.want}
			if !reflect.DeepEqual(g, want) {
				t.Errorf("want:\n%s\ngot:\n%s", want, g)
			}
		})
	}
}

func TestOptimizeClonesRecoveryExpr(t *testing.T) {
	ident := func(name string) *Identifier {
		return &Identifier{posValue: posValue{Val: name}}
	}
	ruleRef := func(name string) *RuleRefExpr {
		return &RuleRefExpr{Name: ident(name)}
	}
	recovery := func() *RecoveryExpr {
		return &RecoveryExpr{
			Expr:        &CharClassMatcher{posValue: posValue{Val: "[a]"}, Chars: []rune{'a'}},
			RecoverExpr: &SeqExpr{Exprs: []Expression{&ThrowExpr{Label: "l2"}, &AnyMatcher{posValue: posValue{Val: "."}}}},
			Labels:      []FailureLabel{"l1"},
		}
	}

	g := &Grammar{Rules: []*Rule{
		{Name: ident("A"), Expr: &SeqExpr{Exprs: []Expression{ruleRef("B"), ruleRef("B")}}},
		{Name: ident("B"), Expr: recovery()},
	}}

	Optimize(g)

	want := &Grammar{Rules: []*Rule{
		{Name: ident("A"), Expr: &SeqExpr{Exprs: []Expression{recovery(), recovery()}}},
	}}
	if !reflect.DeepEqual(g, want) {
		t.Fatalf("want:\n%s\ngot:\n%s", want, g)
	}

	// Both inlined copies of B must be independent of each other.
	exprs := g.Rules[0].Expr.(*SeqExpr).Exprs
	r0, r1 := exprs[0].(*RecoveryExpr), exprs[1].(*RecoveryExpr)
	if r0 == r1 {
		t.Fatal("want inlined recovery expressions to be distinct")
	}
	if r0.Expr == r1.Expr || r0.RecoverExpr == r1.RecoverExpr {
		t.Error("want children of inlined recovery expressions to be distinct")
	}
	if &r0.Labels[0] == &r1.Labels[0] {
		t.Error("want labels of inlined recovery expressions to be distinct")
	}
	t0 := r0.RecoverExpr.(*SeqExpr).Exprs[0]
	t1 := r1.RecoverExpr.(*SeqExpr).Exprs[0]
	if t0 == t1 {
		t.Error("want inlined throw expressions to be distinct")
	}
}

func TestOptimizeInlinesInRecoveryExpr(t *testing.T) {
	ident := func(name string) *Identifier {
		return &Identifier{posValue: posValue{Val: name}}
	}
	ruleRef := func(name string) *RuleRefExpr {
		return &RuleRefExpr{Name: ident(name)}
	}
	lit := func(val string) *LitMatcher {
		return &LitMatcher{posValue: posValue{Val: val}}
	}

	// A <- B "x" / (B //{l} "y")
	// B <- "b"
	//
	// B is inlined in the first alternative of A, so B must be inlined in the
	// recovery expression as well, before B is removed as unused.
	g := &Grammar{Rules: []*Rule{
		{Name: ident("A"), Expr: &ChoiceExpr{Alternatives: []Expression{
			&SeqExpr{Exprs: []Expression{ruleRef("B"), lit("x")}},
			&RecoveryExpr{Expr: ruleRef("B"), RecoverExpr: lit("y"), Labels: []FailureLabel{"l"}},
		}}},
		{Name: ident("B"), Expr: lit("b")},
	}}

	Optimize(g)

	want := &Grammar{Rules: []*Rule{
		{Name: ident("A"), Expr: &ChoiceExpr{Alternatives: []Expression{
			lit("bx"),
			&RecoveryExpr{Expr: lit("b"), RecoverExpr: lit("y"), Labels: []FailureLabel{"l"}},
		}}},
	}}
	if !reflect.DeepEqual(g, want) {
		t.Errorf("want:\n%s\ngot:\n%s", want, g)
	}
}

func TestOptimizeClonesMatchers(t *testing.T) {
	ident := func(name string) *Identifier {
		return &Identifier{posValue: posValue{Val: name}}
	}
	ruleRef := func(name string) *RuleRefExpr {
		return &RuleRefExpr{Name: ident(name)}
	}
	lit := func(val string) *LitMatcher {
		return &LitMatcher{posValue: posValue{Val: val}}
	}
	anyMatcher := func() *AnyMatcher {
		return &AnyMatcher{posValue: posValue{Val: "."}}
	}

	// A <- B "x" / B "y" / C C
	// B <- "b"
	// C <- .
	//
	// Combining "b" "x" into "bx" must not change the other inlined copy of B.
	g := &Grammar{Rules: []*Rule{
		{Name: ident("A"), Expr: &ChoiceExpr{Alternatives: []Expression{
			&SeqExpr{Exprs: []Expression{ruleRef("B"), lit("x")}},
			&SeqExpr{Exprs: []Expression{ruleRef("B"), lit("y")}},
			&SeqExpr{Exprs: []Expression{ruleRef("C"), ruleRef("C")}},
		}}},
		{Name: ident("B"), Expr: lit("b")},
		{Name: ident("C"), Expr: anyMatcher()},
	}}

	Optimize(g)

	want := &Grammar{Rules: []*Rule{
		{Name: ident("A"), Expr: &ChoiceExpr{Alternatives: []Expression{
			lit("bx"),
			lit("by"),
			&SeqExpr{Exprs: []Expression{anyMatcher(), anyMatcher()}},
		}}},
	}}
	if !reflect.DeepEqual(g, want) {
		t.Fatalf("want:\n%s\ngot:\n%s", want, g)
	}

	exprs := g.Rules[0].Expr.(*ChoiceExpr).Alternatives[2].(*SeqExpr).Exprs
	if exprs[0] == exprs[1] {
		t.Error("want inlined any matchers to be distinct")
	}
}
