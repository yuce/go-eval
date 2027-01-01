package eval_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/yuce/go-eval"
)

// errContains runs Bool and requires an error whose message contains sub.
func errContains(t *testing.T, script string, sub string) {
	t.Helper()
	_, err := eval.Bool(script, nil, nil)
	if err == nil {
		t.Errorf("Bool(%q): expected error containing %q, got nil", script, sub)
		return
	}
	if !strings.Contains(err.Error(), sub) {
		t.Errorf("Bool(%q): error = %q, want it to contain %q", script, err.Error(), sub)
	}
}

// --- Value tests ---

func TestBoolValue(t *testing.T) {
	v := eval.BoolValue(true)
	b, err := v.Bool()
	if err != nil {
		t.Errorf("eval.Bool() unexpected error: %v", err)
	}
	if !b {
		t.Errorf("eval.Bool() = %v, want true", b)
	}
	if _, err := v.Int(); err == nil {
		t.Errorf("Int() should return error")
	}
	if _, err := v.Str(); err == nil {
		t.Errorf("Str() should return error")
	}
	if _, err := v.List(); err == nil {
		t.Errorf("List() should return error")
	}
}

func TestIntValue(t *testing.T) {
	v := eval.IntValue(42)
	i, err := v.Int()
	if err != nil {
		t.Errorf("Int() unexpected error: %v", err)
	}
	if i != 42 {
		t.Errorf("Int() = %d, want 42", i)
	}
	if _, err := v.Bool(); err == nil {
		t.Errorf("eval.Bool() should return error")
	}
	if _, err := v.Str(); err == nil {
		t.Errorf("Str() should return error")
	}
	if _, err := v.List(); err == nil {
		t.Errorf("List() should return error")
	}
}

func TestStrValue(t *testing.T) {
	v := eval.StrValue("hello")
	s, err := v.Str()
	if err != nil {
		t.Errorf("Str() unexpected error: %v", err)
	}
	if s != "hello" {
		t.Errorf("Str() = %q, want %q", s, "hello")
	}
	if _, err := v.Bool(); err == nil {
		t.Errorf("eval.Bool() should return error")
	}
	if _, err := v.Int(); err == nil {
		t.Errorf("Int() should return error")
	}
	if _, err := v.List(); err == nil {
		t.Errorf("List() should return error")
	}
}

func TestListValue(t *testing.T) {
	v := eval.ListValue{eval.IntValue(1), eval.IntValue(2), eval.StrValue("three")}
	l, err := v.List()
	if err != nil {
		t.Errorf("List() unexpected error: %v", err)
	}
	if len(l) != 3 {
		t.Errorf("List() len = %d, want 3", len(l))
	}
	if _, err := v.Bool(); err == nil {
		t.Errorf("eval.Bool() should return error")
	}
	if _, err := v.Int(); err == nil {
		t.Errorf("Int() should return error")
	}
	if _, err := v.Str(); err == nil {
		t.Errorf("Str() should return error")
	}
}

// --- eval.Bool() function tests ---

func TestBoolLiteral(t *testing.T) {
	ok, err := eval.Bool("true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolVariables(t *testing.T) {
	ok, err := eval.Bool("flag", map[string]eval.Value{"flag": eval.BoolValue(true)}, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolUnknownVariable(t *testing.T) {
	_, err := eval.Bool("unknown", nil, nil)
	if err == nil {
		t.Errorf("expected error for unknown variable, got nil")
	}
}

func TestBoolAnd(t *testing.T) {
	ok, err := eval.Bool("true and true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("true and false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	ok, err = eval.Bool("false and true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	ok, err = eval.Bool("false and false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolOr(t *testing.T) {
	ok, err := eval.Bool("true or true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("true or false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("false or true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("false or false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolXor(t *testing.T) {
	ok, err := eval.Bool("true xor true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	ok, err = eval.Bool("true xor false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("false xor true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("false xor false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolNot(t *testing.T) {
	ok, err := eval.Bool("not true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	ok, err = eval.Bool("not false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("not not true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolShortCircuitAnd(t *testing.T) {
	// AND must short-circuit: if the left operand is false, the right
	// operand must never be evaluated. We verify this with a function that
	// records calls, so the assertion is direct rather than inferred from
	// an unknown-variable error.
	calls := 0
	funs := map[string]eval.Func{
		"bump": func(inputs ...eval.Value) (eval.Value, error) {
			calls++
			return eval.BoolValue(true), nil
		},
	}

	ok, err := eval.Bool("false and bump()", nil, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok {
		t.Errorf("got %v, want false", ok)
	}
	if calls != 0 {
		t.Errorf("right operand was evaluated %d time(s); want 0 (short-circuit)", calls)
	}

	// Sanity check: with a true left operand the function must be called.
	ok, err = eval.Bool("true and bump()", nil, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
	if calls != 1 {
		t.Errorf("left operand was true; want bump called 1 time, got %d", calls)
	}
}

func TestBoolShortCircuitOr(t *testing.T) {
	// OR must short-circuit: if the left operand is true, the right operand
	// must never be evaluated.
	calls := 0
	funs := map[string]eval.Func{
		"bump": func(inputs ...eval.Value) (eval.Value, error) {
			calls++
			return eval.BoolValue(true), nil
		},
	}

	ok, err := eval.Bool("true or bump()", nil, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
	if calls != 0 {
		t.Errorf("right operand was evaluated %d time(s); want 0 (short-circuit)", calls)
	}

	// Sanity check: with a false left operand the function must still be
	// called (short-circuit applies only to a true left operand).
	ok, err = eval.Bool("false or bump()", nil, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true (bump returns true)", ok)
	}
	if calls != 1 {
		t.Errorf("left operand was false; want bump called 1 time, got %d", calls)
	}
}

func TestBoolEquality(t *testing.T) {
	// Int equality
	ok, err := eval.Bool("1 == 1", nil, nil)
	if err != nil || !ok {
		t.Errorf("1 == 1: got %v, %v, want true, nil", ok, err)
	}

	ok, err = eval.Bool("1 == 2", nil, nil)
	if err != nil || ok {
		t.Errorf("1 == 2: got %v, %v, want false, nil", ok, err)
	}

	// String equality
	ok, err = eval.Bool(`"a" == "a"`, nil, nil)
	if err != nil || !ok {
		t.Errorf(`"a" == "a": got %v, %v, want true, nil`, ok, err)
	}

	ok, err = eval.Bool(`"a" == "b"`, nil, nil)
	if err != nil || ok {
		t.Errorf(`"a" == "b": got %v, %v, want false, nil`, ok, err)
	}

	// Bool equality
	ok, err = eval.Bool("true == true", nil, nil)
	if err != nil || !ok {
		t.Errorf("true == true: got %v, %v, want true, nil", ok, err)
	}

	// Inequality
	ok, err = eval.Bool("1 != 2", nil, nil)
	if err != nil || !ok {
		t.Errorf("1 != 2: got %v, %v, want true, nil", ok, err)
	}
}

func TestBoolOrdering(t *testing.T) {
	tests := []struct {
		script string
		want   bool
	}{
		{"1 < 2", true},
		{"2 < 1", false},
		{"1 <= 1", true},
		{"1 <= 2", true},
		{"2 <= 1", false},
		{"2 > 1", true},
		{"1 > 2", false},
		{"1 >= 1", true},
		{"2 >= 1", true},
		{"1 >= 2", false},
		{`"a" < "b"`, true},
		{`"b" < "a"`, false},
		{`"a" <= "a"`, true},
		{`"b" > "a"`, true},
		{`"a" >= "b"`, false},
	}

	for _, tc := range tests {
		ok, err := eval.Bool(tc.script, nil, nil)
		if err != nil {
			t.Errorf("%s: unexpected error: %v", tc.script, err)
			continue
		}
		if ok != tc.want {
			t.Errorf("%s: got %v, want %v", tc.script, ok, tc.want)
		}
	}
}

func TestBoolIn(t *testing.T) {
	ok, err := eval.Bool(`1 in [1, 2, 3]`, nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool(`1 in [2, 3, 4]`, nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	ok, err = eval.Bool(`"hello" in ["hello", "world"]`, nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool(`"foo" in ["hello", "world"]`, nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	// In with variable
	ok, err = eval.Bool(`x in [1, 2, 3]`, map[string]eval.Value{"x": eval.IntValue(2)}, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	// In with empty list
	ok, err = eval.Bool(`1 in []`, nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolMath(t *testing.T) {
	// Math result cannot convert to bool
	_, err := eval.Bool("1 + 1", nil, nil)
	if err == nil {
		t.Errorf("expected error: int result cannot convert to bool")
	}

	// Math in comparisons
	ok, err := eval.Bool("1 + 1 == 2", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("2 * 3 == 6", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("10 / 3 == 3", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("5 - 3 == 2", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolNegativeNumbers(t *testing.T) {
	ok, err := eval.Bool("-1 < 0", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("-1 + 1 == 0", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolParentheses(t *testing.T) {
	ok, err := eval.Bool("(true and false) or true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("true and (false or true)", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("not (true and true)", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolFunctionCall(t *testing.T) {
	funs := map[string]eval.Func{
		"negate": func(inputs ...eval.Value) (eval.Value, error) {
			if len(inputs) != 1 {
				return nil, fmt.Errorf("negate: expected 1 argument, got %d", len(inputs))
			}
			b, err := inputs[0].Bool()
			if err != nil {
				return nil, err
			}
			return eval.BoolValue(!b), nil
		},
	}

	ok, err := eval.Bool("negate(false)", nil, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("negate(true)", nil, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolFunctionWithColon(t *testing.T) {
	funs := map[string]eval.Func{
		"str:upper": func(inputs ...eval.Value) (eval.Value, error) {
			if len(inputs) != 1 {
				return nil, fmt.Errorf("str:upper: expected 1 argument, got %d", len(inputs))
			}
			s, err := inputs[0].Str()
			if err != nil {
				return nil, err
			}
			return eval.StrValue(strings.ToUpper(s)), nil
		},
	}

	ok, err := eval.Bool(`str:upper("hello") == "HELLO"`, nil, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolExampleFromSpec(t *testing.T) {
	script := `
        (str:upper(OS) == "LINUX" and ARCH in ["amd64", "arm64"]) or
        (OS == "openbsd" and ARCH == "arm64")
    `
	vars := map[string]eval.Value{
		"OS":   eval.StrValue("linux"),
		"ARCH": eval.StrValue("amd64"),
	}
	funs := map[string]eval.Func{
		"str:upper": func(inputs ...eval.Value) (eval.Value, error) {
			if len(inputs) != 1 {
				return nil, fmt.Errorf("str:upper: expected 1 argument, got %d", len(inputs))
			}
			s, err := inputs[0].Str()
			if err != nil {
				return nil, fmt.Errorf("str:upper: %w", err)
			}
			return eval.StrValue(strings.ToUpper(s)), nil
		},
	}

	ok, err := eval.Bool(script, vars, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	// Test the second clause
	vars2 := map[string]eval.Value{
		"OS":   eval.StrValue("openbsd"),
		"ARCH": eval.StrValue("arm64"),
	}
	ok, err = eval.Bool(script, vars2, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	// Test a case that should be false
	vars3 := map[string]eval.Value{
		"OS":   eval.StrValue("windows"),
		"ARCH": eval.StrValue("386"),
	}
	ok, err = eval.Bool(script, vars3, funs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolOperatorPrecedence(t *testing.T) {
	// (and-vs-or cases live in TestBoolAndOrPrecedence.)

	// * has higher precedence than +
	ok, err := eval.Bool("2 + 3 * 4 == 14", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	// + has higher precedence than comparison
	ok, err = eval.Bool("1 + 2 == 3", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	// comparison has higher precedence than and
	ok, err = eval.Bool("1 < 2 and 3 > 4", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolListComparison(t *testing.T) {
	ok, err := eval.Bool("[1, 2] == [1, 2]", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("[1, 2] == [1, 3]", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	ok, err = eval.Bool("[1, 2] == [1]", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	ok, err = eval.Bool("[] == []", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolUnknownFunction(t *testing.T) {
	_, err := eval.Bool("unknown()", nil, nil)
	if err == nil {
		t.Errorf("expected error for unknown function, got nil")
	}
}

func TestBoolDivisionByZero(t *testing.T) {
	_, err := eval.Bool("1 / 0", nil, nil)
	if err == nil {
		t.Errorf("expected error for division by zero, got nil")
	}
}

func TestBoolTypeMismatch(t *testing.T) {
	_, err := eval.Bool(`"hello" + 1`, nil, nil)
	if err == nil {
		t.Errorf("expected error for type mismatch, got nil")
	}

	_, err = eval.Bool(`"hello" < 1`, nil, nil)
	if err == nil {
		t.Errorf("expected error for type mismatch, got nil")
	}
}

func TestBoolIncompatibleComparison(t *testing.T) {
	_, err := eval.Bool(`true == 1`, nil, nil)
	if err == nil {
		t.Errorf("expected error for incompatible comparison, got nil")
	}
}

// addFunc returns an "add" function that sums two integer arguments.
// Shared by tests that need a two-argument numeric function fixture.
func addFunc() map[string]eval.Func {
	return map[string]eval.Func{
		"add": func(inputs ...eval.Value) (eval.Value, error) {
			if len(inputs) != 2 {
				return nil, fmt.Errorf("add: expected 2 arguments, got %d", len(inputs))
			}
			a, err := inputs[0].Int()
			if err != nil {
				return nil, err
			}
			b, err := inputs[1].Int()
			if err != nil {
				return nil, err
			}
			return eval.IntValue(a + b), nil
		},
	}
}

func TestBoolFunctionWithArgs(t *testing.T) {
	ok, err := eval.Bool("add(1, 2) == 3", nil, addFunc())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolNestedFunctionCalls(t *testing.T) {
	ok, err := eval.Bool("add(add(1, 2), 3) == 6", nil, addFunc())
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolVariableInList(t *testing.T) {
	ok, err := eval.Bool("x in [1, 2, 3]", map[string]eval.Value{"x": eval.IntValue(2)}, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	ok, err = eval.Bool("x in [1, 2, 3]", map[string]eval.Value{"x": eval.IntValue(4)}, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

func TestBoolComplexExpression(t *testing.T) {
	// Cases chosen so the expected result actually differs between them:
	// (not (a and b)) or (c and (d or e))
	script := `(not (a and b)) or (c and (d or e))`
	base := func(a, b, c, d, e bool) map[string]eval.Value {
		return map[string]eval.Value{
			"a": eval.BoolValue(a),
			"b": eval.BoolValue(b),
			"c": eval.BoolValue(c),
			"d": eval.BoolValue(d),
			"e": eval.BoolValue(e),
		}
	}

	tests := []struct {
		name string
		vars map[string]eval.Value
		want bool
	}{
		{
			name: "left false, right false",
			vars: base(true, true, false, false, false),
			want: false,
		},
		{
			// c=true makes the right disjunct true => result flips to true
			name: "c=true, d or e true",
			vars: base(true, true, true, false, true),
			want: true,
		},
		{
			// a=false makes the left disjunct true
			name: "a=false",
			vars: base(false, true, false, false, false),
			want: true,
		},
		{
			// c=true but right conjunct false => still false
			name: "c=true, d or e false",
			vars: base(true, true, true, false, false),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := eval.Bool(script, tt.vars, nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ok != tt.want {
				t.Errorf("got %v, want %v", ok, tt.want)
			}
		})
	}
}

func TestBoolEmptyScript(t *testing.T) {
	_, err := eval.Bool("", nil, nil)
	if err == nil {
		t.Errorf("expected error for empty script, got nil")
	}
}

func TestBoolSyntaxError(t *testing.T) {
	_, err := eval.Bool("true and", nil, nil)
	if err == nil {
		t.Errorf("expected error for syntax error, got nil")
	}
}

func TestBoolFunctionReturnsError(t *testing.T) {
	funs := map[string]eval.Func{
		"fail": func(inputs ...eval.Value) (eval.Value, error) {
			return nil, fmt.Errorf("this function always fails")
		},
	}

	_, err := eval.Bool("fail()", nil, funs)
	if err == nil {
		t.Errorf("expected error from function, got nil")
	}
}

func TestBoolInWithVariableList(t *testing.T) {
	vars := map[string]eval.Value{
		"items": eval.ListValue{eval.IntValue(1), eval.IntValue(2), eval.IntValue(3)},
	}
	ok, err := eval.Bool("2 in items", vars, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolInNonList(t *testing.T) {
	_, err := eval.Bool(`1 in 2`, nil, nil)
	if err == nil {
		t.Errorf("expected error: right operand of in is not a list")
	}
}

func TestBoolAndOrPrecedence(t *testing.T) {
	// and binds tighter than or
	// true or false and false => true or (false and false) => true or false => true
	ok, err := eval.Bool("true or false and false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	// false or false and true => false or (false and true) => false or false => false
	ok, err = eval.Bool("false or false and true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}

	// or has lower precedence than comparison
	// 1 == 1 or 2 == 3 => (1 == 1) or (2 == 3) => true
	ok, err = eval.Bool("1 == 1 or 2 == 3", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}
}

func TestBoolInPrecedence(t *testing.T) {
	// in has higher precedence than comparison
	// 1 in [1, 2] == true => (1 in [1, 2]) == true => true
	ok, err := eval.Bool("1 in [1, 2] == true", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got %v, want true", ok)
	}

	// Membership binds tighter: 2 in [1, 2] == false => (2 in [1, 2]) == false => false
	ok, err = eval.Bool("2 in [1, 2] == false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok {
		t.Errorf("got %v, want false (in binds tighter than ==)", ok)
	}
}

func TestBoolXorPrecedence(t *testing.T) {
	// xor is at same level as and
	// true xor true and false => true xor (true and false) => true xor false => true
	ok, err := eval.Bool("true xor true and false", nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if ok != false {
		t.Errorf("got %v, want false", ok)
	}
}

// --- Panic regression tests (REPORT_problems.md A1-A3) ---

// A1: a nil Value in vars must produce an error, not a panic.
func TestBoolNilVariableValue(t *testing.T) {
	ok, err := eval.Bool("x", map[string]eval.Value{"x": nil}, nil)
	if err == nil {
		t.Errorf("expected error for nil variable value, got ok=%v", ok)
	}
}

// A2: a user Func returning (nil, nil) must produce an error, not a panic.
func TestBoolFunctionReturnsNilValue(t *testing.T) {
	funs := map[string]eval.Func{
		"f": func(...eval.Value) (eval.Value, error) { return nil, nil },
	}
	ok, err := eval.Bool("f()", nil, funs)
	if err == nil {
		t.Errorf("expected error for nil function result, got ok=%v", ok)
	}
}

// A3: deeply nested input must produce an error, not a stack overflow.
func TestBoolExcessiveNesting(t *testing.T) {
	script := strings.Repeat("(", 100000) + "true" + strings.Repeat(")", 100000)
	_, err := eval.Bool(script, nil, nil)
	if err == nil {
		t.Errorf("expected error for excessively nested expression")
	}

	script = strings.Repeat("not ", 100000) + "true"
	_, err = eval.Bool(script, nil, nil)
	if err == nil {
		t.Errorf("expected error for excessively chained 'not' expression")
	}
}

// A3: nesting just under the limit must still evaluate correctly.
func TestBoolDeepNestingWithinLimit(t *testing.T) {
	script := strings.Repeat("(", 100) + "true and true" + strings.Repeat(")", 100)
	ok, err := eval.Bool(script, nil, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !ok {
		t.Errorf("got false, want true")
	}
}

// --- B1/B2 regression tests ---

// B1: "not" binds tighter than "in", "and", and "or" (see the precedence
// table in README.md/SPEC.md), so it applies to the unary operand that
// follows it, not to the whole binary expression.
func TestBoolNotPrecedenceOverIn(t *testing.T) {
	tests := []struct {
		script string
		want   bool
	}{
		// (not true) in [true] == false in [true] == false
		{"not true in [true]", false},
		// (not false) in [true] == true in [true] == true
		{"not false in [true]", true},
		// (not true) in [false] == false in [false] == true
		{"not true in [false]", true},
		// (not false) and true == true and true == true
		{"not false and true", true},
		// (not true) and false == false and false == false
		{"not true and false", false},
		// (not true) or true == false or true == true
		{"not true or true", true},
		// (not true) or false == false
		{"not true or false", false},
		// Parentheses still give explicit grouping.
		{"not (true and false)", true},
		{"(not true) and false", false},
		// Chained "not" still works.
		{"not not true", true},
	}
	for _, tc := range tests {
		ok, err := eval.Bool(tc.script, nil, nil)
		if err != nil {
			t.Errorf("Bool(%q) unexpected error: %v", tc.script, err)
			continue
		}
		if ok != tc.want {
			t.Errorf("Bool(%q) = %v, want %v", tc.script, ok, tc.want)
		}
	}
}

// B1 with variables.
func TestBoolNotPrecedenceOverInWithVars(t *testing.T) {
	vars := map[string]eval.Value{"x": eval.BoolValue(false)}
	// (not x) in [true] == true in [true] == true
	ok, err := eval.Bool("not x in [true]", vars, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	} else if !ok {
		t.Errorf("got false, want true ((not x) in [true])")
	}
}

// B2: the "not in" membership operator from SPEC.md must be supported.
func TestBoolNotIn(t *testing.T) {
	tests := []struct {
		script string
		want   bool
	}{
		{`1 not in [2, 3]`, true},
		{`2 not in [1, 2]`, false},
		{`"a" not in ["a", "b"]`, false},
		{`"c" not in ["a", "b"]`, true},
		{`true not in [false]`, true},
		{`1 not in []`, true},
	}
	for _, tc := range tests {
		ok, err := eval.Bool(tc.script, nil, nil)
		if err != nil {
			t.Errorf("Bool(%q) unexpected error: %v", tc.script, err)
			continue
		}
		if ok != tc.want {
			t.Errorf("Bool(%q) = %v, want %v", tc.script, ok, tc.want)
		}
	}
}

func TestBoolNotInWithVars(t *testing.T) {
	vars := map[string]eval.Value{"x": eval.IntValue(2)}
	ok, err := eval.Bool("x not in [1, 2]", vars, nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	} else if ok {
		t.Errorf("got true, want false (2 is in [1, 2])")
	}
}

// "not in" requires a list on the right and a bare "not" cannot dangle.
func TestBoolNotInErrors(t *testing.T) {
	if _, err := eval.Bool("1 not in 2", nil, nil); err == nil {
		t.Errorf("expected error for non-list right operand of 'not in'")
	}
	if _, err := eval.Bool("not in", nil, nil); err == nil {
		t.Errorf("expected error for bare 'not in'")
	}
	if _, err := eval.Bool("not not in [1]", nil, nil); err == nil {
		t.Errorf("expected error for 'not' directly followed by 'not in'")
	}
}

// B3: equality must report a precise type-mismatch error instead of
// returning false by fallthrough.
func TestBoolEqualityTypeMismatchErrors(t *testing.T) {
	tests := []struct {
		script string
		want   []string // substrings the error message must contain
	}{
		{`1 == true`, []string{"IntValue", "BoolValue"}},
		{`true == "yes"`, []string{"BoolValue", "StrValue"}},
		{`"1" == 1`, []string{"StrValue", "IntValue"}},
		{`1 == [1]`, []string{"IntValue", "ListValue"}},
		{`[1] == [true]`, []string{"IntValue", "BoolValue"}}, // element mismatch must error, not report false
	}
	for _, tc := range tests {
		if _, err := eval.Bool(tc.script, nil, nil); err == nil {
			t.Errorf("Bool(%q): expected type-mismatch error, got nil", tc.script)
			continue
		} else {
			msg := err.Error()
			for _, want := range tc.want {
				if !strings.Contains(msg, want) {
					t.Errorf("Bool(%q) error %q does not mention %q", tc.script, msg, want)
				}
			}
		}
	}
}

// B4: integer arithmetic must error on overflow instead of wrapping.
func TestBoolIntegerOverflow(t *testing.T) {
	const maxInt = 9223372036854775807
	tests := []struct {
		script string
		errStr string
	}{
		{fmt.Sprintf("%d + 1", maxInt), "overflow"},
		{fmt.Sprintf("%d + %d", maxInt, maxInt), "overflow"},
		{fmt.Sprintf("-%d - 2", maxInt), "overflow"},
		{fmt.Sprintf("%d * %d", maxInt, 2), "overflow"},
	}
	for _, tc := range tests {
		if _, err := eval.Bool(tc.script, nil, nil); err == nil {
			t.Errorf("Bool(%q): expected overflow error, got nil", tc.script)
		} else if !strings.Contains(err.Error(), tc.errStr) {
			t.Errorf("Bool(%q) error %q does not mention %q", tc.script, err.Error(), tc.errStr)
		}
	}
}

// MinInt / -1 overflows; MinInt cannot be written as a literal (its
// magnitude exceeds MaxInt), so it is built via unary minus on a variable.
func TestBoolIntegerOverflowMinIntDivision(t *testing.T) {
	vars := map[string]eval.Value{"big": eval.IntValue(math.MinInt)}
	if _, err := eval.Bool("-big / -1", vars, nil); err == nil {
		t.Errorf("expected overflow error for MinInt / -1, got nil")
	}
}

// B4/B5: no-wrap guarantee — a wrapping result must never flip a comparison.
func TestBoolNoWrapAroundComparisons(t *testing.T) {
	const maxInt = 9223372036854775807
	// Previously: MaxInt + 1 == MinInt wrapped around and returned true.
	if _, err := eval.Bool(fmt.Sprintf("%d + 1 == %d", maxInt, -maxInt-1), nil, nil); err == nil {
		t.Errorf("expected overflow error for %d + 1, got nil", maxInt)
	}
	// Ordinary arithmetic must still work, including negatives via unary minus.
	tests := []struct {
		script string
		want   bool
	}{
		{fmt.Sprintf("%d + 0 == %d", maxInt, maxInt), true},
		{fmt.Sprintf("%d - 1 < %d", maxInt, maxInt), true},
		{"- -1 == 1", true},
		{"--1 == 1", true},
		{"- 2 * -3 == 6", true},
		{"1 - -1 == 2", true},
		{"- - -1 == -1", true},  // chains to -(-(-1))
		{"not (-1 < 0)", false}, // negation of a comparison
	}
	for _, tc := range tests {
		ok, err := eval.Bool(tc.script, nil, nil)
		if err != nil {
			t.Errorf("Bool(%q) unexpected error: %v", tc.script, err)
			continue
		}
		if ok != tc.want {
			t.Errorf("Bool(%q) = %v, want %v", tc.script, ok, tc.want)
		}
	}
}

// B5: unary minus is parsed, not tokenized.
func TestBoolUnaryMinusParser(t *testing.T) {
	tests := []struct {
		script string
		want   bool
	}{
		{"-1 < 0", true},
		{"-1 + 1 == 0", true},
		{"- -1 == 1", true}, // the old tokenizer failed with "unexpected '-'"
		{"--1 == 1", true},  // chained unary minus
		{"- 5 == -5", true}, // whitespace between minus and operand
		{"(- -2) * 3 == 6", true},
		{"2 - -1 == 3", true}, // binary minus followed by unary minus
		{"[-1, 2] == [-1, 2]", true},
		{"- -1 in [1]", true}, // (not (-1)) in [1] per documented precedence
	}
	for _, tc := range tests {
		ok, err := eval.Bool(tc.script, nil, nil)
		if err != nil {
			t.Errorf("Bool(%q) unexpected error: %v", tc.script, err)
			continue
		}
		if ok != tc.want {
			t.Errorf("Bool(%q) = %v, want %v", tc.script, ok, tc.want)
		}
	}
}

// B5: unary minus is int-only; errors must be precise.
func TestBoolUnaryMinusErrors(t *testing.T) {
	tests := []struct {
		script string
		what   string
	}{
		{`-true`, "unary minus on bool"},
		{`-"x"`, "unary minus on string"},
		{`-[1]`, "unary minus on list"},
		{"-", "bare unary minus at EOF"},
	}
	for _, tc := range tests {
		if _, err := eval.Bool(tc.script, nil, nil); err == nil {
			t.Errorf("Bool(%q): expected error for %s, got nil", tc.script, tc.what)
		}
	}
}

// B6: a malformed integer literal must never silently become 0. The
// current tokenizer rejects such input; verify it does so with a clear
// error (this guards the Atoi error path in parseAtom).
func TestBoolInvalidIntegerLiteral(t *testing.T) {
	if _, err := eval.Bool("999999999999999999999999999999", nil, nil); err == nil {
		t.Errorf("expected error for out-of-range integer literal, got nil")
	}
}

// B7: expect() must describe EOF instead of reporting an empty token.
func TestBoolExpectEOFError(t *testing.T) {
	tests := []struct {
		script string
		what   string
	}{
		{`(true`, "unclosed paren"},
		{`[1, 2`, "unclosed list"},
		{`f(`, "unclosed call"},
	}
	for _, tc := range tests {
		_, err := eval.Bool(tc.script, nil, nil)
		if err == nil {
			t.Errorf("Bool(%q): expected error for %s, got nil", tc.script, tc.what)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, "end of input") {
			t.Errorf("Bool(%q) error %q does not mention \"end of input\"", tc.script, msg)
		}
	}
}

// B5: character positions in tokenizer errors are 1-based.
func TestBoolErrorPositionIsOneBased(t *testing.T) {
	_, err := eval.Bool("1 @ 2", nil, nil)
	if err == nil {
		t.Fatal("expected error for '@'")
	}
	if !strings.Contains(err.Error(), "position 3") {
		t.Errorf("error %q does not report 1-based position 3", err.Error())
	}
}

// C2: a digit immediately followed by identifier characters must produce a
// clear error at the source position instead of tokenizing into a number
// plus a stray identifier.
func TestBoolDigitFollowedByIdentChar(t *testing.T) {
	tests := []struct {
		script string
	}{
		{"1abc"},
		{"12x"},
		{"1:2"},
		{"9a bc"},
	}
	// Note: "123 _foo" (whitespace between the number and the identifier)
	// is intentionally excluded: the tokenizer sees two adjacent tokens,
	// which is the parser's job to reject, not the tokenizer's.
	for _, tc := range tests {
		_, err := eval.Bool(tc.script, nil, nil)
		if err == nil {
			t.Errorf("Bool(%q): expected error, got nil", tc.script)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, "invalid number") {
			t.Errorf("Bool(%q) error %q does not mention \"invalid number\"", tc.script, msg)
		}
	}
}

// C3: '#' starts a comment that runs to the end of the line.
func TestBoolComments(t *testing.T) {
	tests := []struct {
		script string
		want   bool
	}{
		{`# leading comment
1 + 1 == 2`, true},
		{`1 + 1 == 2 # trailing comment`, true},
		{`true # comment
# another comment
and false # another
`, false},
	}
	for _, tc := range tests {
		got, err := eval.Bool(tc.script, nil, nil)
		if err != nil {
			t.Errorf("Bool(%q): unexpected error: %v", tc.script, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Bool(%q) = %v, want %v", tc.script, got, tc.want)
		}
	}
}

// C3: '#' inside string literals is not a comment.
func TestBoolHashInsideString(t *testing.T) {
	got, err := eval.Bool(`"# not a comment" == "# not a comment"`, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got {
		t.Errorf("Bool with '#' inside string = %v, want true", got)
	}
}

// --- Error-path tests (REPORT_problems.md D) ---

func TestBoolUnterminatedString(t *testing.T) {
	errContains(t, `"abc`, "unterminated string literal")
}

func TestBoolInvalidEscapeSequence(t *testing.T) {
	errContains(t, `"ab\qc"`, `invalid escape sequence: \q`)
}

func TestBoolUnexpectedCharacter(t *testing.T) {
	errContains(t, "1 @ 2", `unexpected character '@' at position 3`)
	errContains(t, "1 = 2", `unexpected character '=' at position 3`)
}

func TestBoolExpectedCloseParen(t *testing.T) {
	errContains(t, "(true", `expected ")", got "end of input"`)
	errContains(t, "(true and", "unexpected end of expression")
}

func TestBoolUnknownVariableErrorMessage(t *testing.T) {
	errContains(t, "mystery", "unknown variable: mystery")
}

func TestBoolUnknownFunctionErrorMessage(t *testing.T) {
	errContains(t, "mystery()", "unknown function: mystery")
}

func TestBoolUnexpectedTokenMessage(t *testing.T) {
	errContains(t, "and true", "unexpected token: and")
	errContains(t, "[1, ]", "unexpected token: ]")
}

// --- Fuzz test (REPORT_problems.md D) ---

// FuzzBool must never panic on arbitrary input; it may return a value or an
// error, but never crash the library.
func FuzzBool(f *testing.F) {
	// Seed corpus covering valid scripts, the historical panic bugs (A1/A2/A3),
	// and assorted malformed input.
	seeds := []string{
		"true",
		"false",
		"1 + 2 * 3 == 7",
		`not x and (x in [1, 2]) or "s" == "s"`,
		"add(1, 2) == 3",
		"[1, true, \"a\"] == [1, true, \"a\"]",
		"not true in [true]",
		"1 not in [2, 3]",
		"# comment only\ntrue",
		"x == nil-ish",
		"(",
		")",
		"[",
		"f(",
		"true and",
		`"abc`,
		`"ab\q"`,
		"1abc",
		"0x10",
		"9223372036854775807 + 1",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	// A1/A2-style input: nil vars and a nil-returning function must not panic.
	f.Add("x")
	f.Add("f()")
	// A3: deep nesting must error, not overflow the stack.
	f.Add(strings.Repeat("(", 2000) + "true" + strings.Repeat(")", 2000))

	f.Fuzz(func(t *testing.T, script string) {
		vars := map[string]eval.Value{
			"x": eval.BoolValue(true),
			"y": nil, // historical panic input (A1)
		}
		funs := map[string]eval.Func{
			"f":     func(inputs ...eval.Value) (eval.Value, error) { return eval.BoolValue(true), nil },
			"nilfn": func(inputs ...eval.Value) (eval.Value, error) { return nil, nil }, // A2
			"add":   func(inputs ...eval.Value) (eval.Value, error) { return eval.IntValue(3), nil },
		}
		// Any outcome is fine (value or error) — a panic is not.
		_, _ = eval.Bool(script, vars, funs)
	})
}
