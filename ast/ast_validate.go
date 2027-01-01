package ast

import "fmt"

// ValidateRules of grammar g, reporting every reference to an undefined rule
// and every rule that is defined more than once, in source order.
//
// Neither problem prevents generating a parser: a reference to an undefined
// rule fails when the generated parser reaches it, and of multiple rules with
// the same name the last one is used. The problems are returned so the caller
// can warn about them.
func ValidateRules(g *Grammar) []error {
	defined := make(map[string]*Rule, len(g.Rules))
	for _, rule := range g.Rules {
		defined[rule.Name.Val] = rule
	}

	var errs []error
	first := make(map[string]*Rule, len(g.Rules))
	for _, rule := range g.Rules {
		name := rule.Name.Val
		if prev, ok := first[name]; ok {
			errs = append(errs, fmt.Errorf("%s: rule %s is defined more than once, first definition at %s", rule.Pos(), name, prev.Pos()))
		} else {
			first[name] = rule
		}

		Inspect(rule.Expr, func(expr Expression) bool {
			if ref, ok := expr.(*RuleRefExpr); ok {
				if _, ok := defined[ref.Name.Val]; !ok {
					errs = append(errs, fmt.Errorf("%s: rule %s references undefined rule %s", ref.Pos(), name, ref.Name.Val))
				}
			}
			return true
		})
	}
	return errs
}
