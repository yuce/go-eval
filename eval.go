// Package eval provides a Go library for evaluating expressions and returning boolean results.
// It is designed for rule engines or conditional logic evaluation.
package eval

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Value is the interface all values in go-eval implement.
type Value interface {
	Bool() (bool, error)
	Int() (int, error)
	Str() (string, error)
	List() ([]Value, error)
}

// BoolValue represents a boolean value.
type BoolValue bool

func (v BoolValue) Bool() (bool, error) { return bool(v), nil }
func (v BoolValue) Int() (int, error)   { return 0, fmt.Errorf("cannot convert bool %v to int", v) }
func (v BoolValue) Str() (string, error) {
	return "", fmt.Errorf("cannot convert bool %v to string", v)
}
func (v BoolValue) List() ([]Value, error) {
	return nil, fmt.Errorf("cannot convert bool %v to list", v)
}

// IntValue represents an integer value.
type IntValue int

func (v IntValue) Bool() (bool, error)  { return false, fmt.Errorf("cannot convert int %d to bool", v) }
func (v IntValue) Int() (int, error)    { return int(v), nil }
func (v IntValue) Str() (string, error) { return "", fmt.Errorf("cannot convert int %d to string", v) }
func (v IntValue) List() ([]Value, error) {
	return nil, fmt.Errorf("cannot convert int %d to list", v)
}

// StrValue represents a string value.
type StrValue string

func (v StrValue) Bool() (bool, error) {
	return false, fmt.Errorf("cannot convert string %q to bool", v)
}
func (v StrValue) Int() (int, error)    { return 0, fmt.Errorf("cannot convert string %q to int", v) }
func (v StrValue) Str() (string, error) { return string(v), nil }
func (v StrValue) List() ([]Value, error) {
	return nil, fmt.Errorf("cannot convert string %q to list", v)
}

// ListValue represents a list value.
type ListValue []Value

func (v ListValue) Bool() (bool, error)    { return false, fmt.Errorf("cannot convert list to bool") }
func (v ListValue) Int() (int, error)      { return 0, fmt.Errorf("cannot convert list to int") }
func (v ListValue) Str() (string, error)   { return "", fmt.Errorf("cannot convert list to string") }
func (v ListValue) List() ([]Value, error) { return []Value(v), nil }

// Func is a user-provided function that takes variable arguments and returns a value.
type Func func(inputs ...Value) (Value, error)

// Bool evaluates a script returning a boolean result.
func Bool(script string, vars map[string]Value, funs map[string]Func) (bool, error) {
	// Tokenize
	tokens, err := tokenize(script)
	if err != nil {
		return false, err
	}

	// Parse
	expr, err := parse(tokens)
	if err != nil {
		return false, err
	}

	// Evaluate
	val, err := evaluate(expr, vars, funs)
	if err != nil {
		return false, err
	}

	return val.Bool()
}

// --- Tokenizer ---

type tokenType int

const (
	tokEOF tokenType = iota
	tokIdent
	tokLiteral
	tokLParen
	tokRParen
	tokLBracket
	tokRBracket
	tokComma
	tokOp
)

type token struct {
	typ  tokenType
	lit  string
	kind string // for literals: "bool", "int", "str"
}

func tokenize(script string) ([]token, error) {
	var tokens []token
	i := 0
	n := len(script)

	for i < n {
		// Skip whitespace
		if script[i] == ' ' || script[i] == '\t' || script[i] == '\n' || script[i] == '\r' {
			i++
			continue
		}

		// Comment: '#' runs to the end of the line.
		if script[i] == '#' {
			for i < n && script[i] != '\n' {
				i++
			}
			continue
		}

		// Single-char tokens
		switch script[i] {
		case '(':
			tokens = append(tokens, token{typ: tokLParen, lit: "("})
			i++
			continue
		case ')':
			tokens = append(tokens, token{typ: tokRParen, lit: ")"})
			i++
			continue
		case '[':
			tokens = append(tokens, token{typ: tokLBracket, lit: "["})
			i++
			continue
		case ']':
			tokens = append(tokens, token{typ: tokRBracket, lit: "]"})
			i++
			continue
		case ',':
			tokens = append(tokens, token{typ: tokComma, lit: ","})
			i++
			continue
		}

		// String literal
		if script[i] == '"' {
			str, next, err := parseString(script, i)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, token{typ: tokLiteral, lit: str, kind: "str"})
			i = next
			continue
		}

		// Identifier or keyword
		if isIdentStart(script[i]) {
			start := i
			for i < n && isIdentChar(script[i]) {
				i++
			}
			word := script[start:i]
			switch word {
			case "true", "false":
				tokens = append(tokens, token{typ: tokLiteral, lit: word, kind: "bool"})
			case "and", "or", "xor", "not", "in":
				tokens = append(tokens, token{typ: tokOp, lit: word})
			default:
				tokens = append(tokens, token{typ: tokIdent, lit: word})
			}
			continue
		}

		// Multi-char operators: !=, <=, >=
		if i+1 < n && script[i] == '!' && script[i+1] == '=' {
			tokens = append(tokens, token{typ: tokOp, lit: "!="})
			i += 2
			continue
		}
		if i+1 < n && script[i] == '<' && script[i+1] == '=' {
			tokens = append(tokens, token{typ: tokOp, lit: "<="})
			i += 2
			continue
		}
		if i+1 < n && script[i] == '>' && script[i+1] == '=' {
			tokens = append(tokens, token{typ: tokOp, lit: ">="})
			i += 2
			continue
		}

		// Single-char operators: ==, <, >, +, -, *, /
		switch script[i] {
		case '=':
			if i+1 < n && script[i+1] == '=' {
				tokens = append(tokens, token{typ: tokOp, lit: "=="})
				i += 2
			} else {
				return nil, fmt.Errorf("unexpected character '=' at position %d", i+1)
			}
		case '<':
			tokens = append(tokens, token{typ: tokOp, lit: "<"})
			i++
		case '>':
			tokens = append(tokens, token{typ: tokOp, lit: ">"})
			i++
		case '+':
			tokens = append(tokens, token{typ: tokOp, lit: "+"})
			i++
		case '*':
			tokens = append(tokens, token{typ: tokOp, lit: "*"})
			i++
		case '/':
			tokens = append(tokens, token{typ: tokOp, lit: "/"})
			i++
		case '-':
			// Emit "-" as a plain operator token; the parser decides
			// whether it is binary subtraction or a unary minus.
			tokens = append(tokens, token{typ: tokOp, lit: "-"})
			i++
		default:
			// Try to parse as integer
			if isDigit(script[i]) {
				start := i
				for i < n && isDigit(script[i]) {
					i++
				}
				// A digit immediately followed by identifier characters
				// (e.g. "1abc") would otherwise tokenize as a number
				// followed by an identifier, yielding a confusing error
				// far from the source of the problem.
				if i < n && isIdentChar(script[i]) {
					badStart := start
					badChar := script[i]
					for i < n && isIdentChar(script[i]) {
						i++
					}
					return nil, fmt.Errorf("invalid number %q at position %d: digits must not be followed by %q", script[badStart:i], badStart+1, badChar)
				}
				numStr := script[start:i]
				val, err := strconv.Atoi(numStr)
				if err != nil {
					return nil, fmt.Errorf("invalid integer: %s", numStr)
				}
				tokens = append(tokens, token{typ: tokLiteral, lit: strconv.Itoa(val), kind: "int"})
			} else {
				return nil, fmt.Errorf("unexpected character %q at position %d", script[i], i+1)
			}
		}
	}

	tokens = append(tokens, token{typ: tokEOF, lit: ""})
	return tokens, nil
}

func parseString(script string, i int) (string, int, error) {
	if script[i] != '"' {
		return "", 0, fmt.Errorf("expected '\"' at position %d", i)
	}
	i++
	var sb strings.Builder
	for i < len(script) {
		if script[i] == '\\' {
			i++
			if i >= len(script) {
				return "", 0, fmt.Errorf("unexpected end of string")
			}
			switch script[i] {
			case '"':
				sb.WriteByte('"')
			case '\\':
				sb.WriteByte('\\')
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			default:
				return "", 0, fmt.Errorf("invalid escape sequence: \\%c", script[i])
			}
			i++
		} else if script[i] == '"' {
			i++
			return sb.String(), i, nil
		} else {
			sb.WriteByte(script[i])
			i++
		}
	}
	return "", 0, fmt.Errorf("unterminated string literal")
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentChar(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9') || c == ':'
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// --- Parser ---

// Expression AST nodes
type expr interface {
	isExpr()
}

type litExpr struct {
	val Value
}

type identExpr struct {
	name string
}

type callExpr struct {
	name string
	args []expr
}

type unaryExpr struct {
	op      string
	operand expr
}

type binaryExpr struct {
	op    string
	left  expr
	right expr
}

type listExpr struct {
	elems []expr
}

func (litExpr) isExpr()    {}
func (identExpr) isExpr()  {}
func (callExpr) isExpr()   {}
func (unaryExpr) isExpr()  {}
func (binaryExpr) isExpr() {}
func (listExpr) isExpr()   {}

// Recursive descent parser with operator precedence climbing.
// Precedence levels (lowest to highest):
// 0: or
// 1: and, xor
// 2: ==, !=, <, <=, >, >=
// 3: in, not in
// 4: +, -
// 5: *, /
// 6: not (unary); - (unary, at the atom level)
// 7: call
// 8: atom (literals, identifiers, parenthesized)
//
// Note: "not" binds tighter than "in", matching the documented precedence table
// (not > * > / > + > - > in). E.g. "not true in [true]" parses as
// "(not true) in [true]", and "not false and true" as "(not false) and true".
// Reaching into a binary expression requires parentheses: "(not true) in
// [true]".

type parser struct {
	tokens []token
	pos    int
	depth  int // current recursion depth, guards against stack overflow
}

// maxParseDepth limits nesting (parentheses, lists, chained "not") so that
// hostile or buggy scripts cannot overflow the stack. Because the evaluator
// recurses proportionally to AST depth, this bound protects evaluation as
// well.
const maxParseDepth = 1000

func parse(tokens []token) (expr, error) {
	p := &parser{tokens: tokens, pos: 0}
	e, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.current().typ != tokEOF {
		return nil, fmt.Errorf("unexpected token: %s", p.current().lit)
	}
	return e, nil
}

func (p *parser) current() token {
	return p.tokens[p.pos]
}

func (p *parser) advance() token {
	t := p.tokens[p.pos]
	p.pos++
	return t
}

func (p *parser) expect(typ tokenType, lit string) error {
	t := p.current()
	if t.typ != typ || (lit != "" && t.lit != lit) {
		got := t.lit
		if t.typ == tokEOF {
			got = "end of input"
		}
		return fmt.Errorf("expected %q, got %q", lit, got)
	}
	p.advance()
	return nil
}

func (p *parser) parseOr() (expr, error) {
	left, err := p.parseAndXor()
	if err != nil {
		return nil, err
	}
	for p.current().typ == tokOp && p.current().lit == "or" {
		p.advance()
		right, err := p.parseAndXor()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: "or", left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseAndXor() (expr, error) {
	left, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	for p.current().typ == tokOp && (p.current().lit == "and" || p.current().lit == "xor") {
		op := p.current().lit
		p.advance()
		right, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseComparison() (expr, error) {
	left, err := p.parseIn()
	if err != nil {
		return nil, err
	}
	for p.current().typ == tokOp && (p.current().lit == "==" || p.current().lit == "!=" ||
		p.current().lit == "<" || p.current().lit == "<=" || p.current().lit == ">" || p.current().lit == ">=") {
		op := p.current().lit
		p.advance()
		right, err := p.parseIn()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseIn() (expr, error) {
	left, err := p.parseAddSub()
	if err != nil {
		return nil, err
	}
	switch {
	case p.current().typ == tokOp && p.current().lit == "in":
		p.advance()
		right, err := p.parseAddSub()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: "in", left: left, right: right}
	case p.current().typ == tokOp && p.current().lit == "not" &&
		p.pos+1 < len(p.tokens) && p.tokens[p.pos+1].typ == tokOp && p.tokens[p.pos+1].lit == "in":
		// "not in" is a single membership operator; a unary "not" would
		// be invalid here anyway since its operand cannot start with "in".
		p.advance()
		p.advance()
		right, err := p.parseAddSub()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: "not in", left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseAddSub() (expr, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return nil, err
	}
	for p.current().typ == tokOp && (p.current().lit == "+" || p.current().lit == "-") {
		op := p.current().lit
		p.advance()
		right, err := p.parseMulDiv()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) parseMulDiv() (expr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.current().typ == tokOp && (p.current().lit == "*" || p.current().lit == "/") {
		op := p.current().lit
		p.advance()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *parser) enter() error {
	if p.depth >= maxParseDepth {
		return fmt.Errorf("expression nests deeper than %d levels", maxParseDepth)
	}
	p.depth++
	return nil
}

func (p *parser) leave() { p.depth-- }

func (p *parser) parseNot() (expr, error) {
	tok := p.current()
	if tok.typ == tokOp && (tok.lit == "not" || tok.lit == "-") {
		// "not in" (membership) is handled in parseIn; a standalone
		// unary "not" must be followed by a full operand expression.
		if tok.lit == "not" && p.pos+1 < len(p.tokens) &&
			p.tokens[p.pos+1].typ == tokOp && p.tokens[p.pos+1].lit == "in" {
			return nil, fmt.Errorf("unexpected token: in")
		}
		// Unary "not" and unary "-" both apply to a complete unary
		// operand and chain freely ("not not x", "--x", "- - 1").
		if err := p.enter(); err != nil {
			return nil, err
		}
		p.advance()
		operand, err := p.parseNot()
		p.leave()
		if err != nil {
			return nil, err
		}
		return &unaryExpr{op: tok.lit, operand: operand}, nil
	}
	return p.parseCall()
}

func (p *parser) parseCall() (expr, error) {
	e, err := p.parseAtom()
	if err != nil {
		return nil, err
	}

	// Check if this is a function call
	if ident, ok := e.(*identExpr); ok && p.current().typ == tokLParen {
		p.advance() // consume '('
		if p.current().typ == tokEOF {
			return nil, fmt.Errorf("expected \")\", got \"end of input\"")
		}
		var args []expr
		if p.current().typ != tokRParen {
			args, err = p.parseExprList()
			if err != nil {
				return nil, err
			}
		}
		if err := p.expect(tokRParen, ")"); err != nil {
			return nil, err
		}
		return &callExpr{name: ident.name, args: args}, nil
	}

	return e, nil
}

func (p *parser) parseAtom() (expr, error) {
	t := p.current()

	switch t.typ {
	case tokLiteral:
		p.advance()
		var val Value
		switch t.kind {
		case "bool":
			val = BoolValue(t.lit == "true")
		case "int":
			v, err := strconv.Atoi(t.lit)
			if err != nil {
				return nil, fmt.Errorf("invalid integer literal: %s: %w", t.lit, err)
			}
			val = IntValue(v)
		case "str":
			val = StrValue(t.lit)
		}
		return &litExpr{val: val}, nil

	case tokIdent:
		p.advance()
		return &identExpr{name: t.lit}, nil

	case tokLParen:
		if err := p.enter(); err != nil {
			return nil, err
		}
		p.advance() // consume '('
		e, err := p.parseOr()
		if err != nil {
			p.leave()
			return nil, err
		}
		if err := p.expect(tokRParen, ")"); err != nil {
			p.leave()
			return nil, err
		}
		p.leave()
		return e, nil

	case tokLBracket:
		if err := p.enter(); err != nil {
			return nil, err
		}
		p.advance() // consume '['
		var elems []expr
		if p.current().typ != tokRBracket {
			var parseErr error
			elems, parseErr = p.parseExprList()
			if parseErr != nil {
				p.leave()
				return nil, parseErr
			}
		}
		if err := p.expect(tokRBracket, "]"); err != nil {
			p.leave()
			return nil, err
		}
		p.leave()
		return &listExpr{elems: elems}, nil

	case tokEOF:
		return nil, fmt.Errorf("unexpected end of expression")

	default:
		return nil, fmt.Errorf("unexpected token: %s", t.lit)
	}
}

func (p *parser) parseExprList() ([]expr, error) {
	var exprs []expr
	for {
		e, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, e)
		if p.current().typ != tokComma {
			break
		}
		p.advance() // consume ','
	}
	return exprs, nil
}

// --- Evaluator ---

func evaluate(e expr, vars map[string]Value, funs map[string]Func) (Value, error) {
	switch n := e.(type) {
	case *litExpr:
		return n.val, nil

	case *identExpr:
		val, ok := vars[n.name]
		if !ok {
			return nil, fmt.Errorf("unknown variable: %s", n.name)
		}
		if val == nil {
			return nil, fmt.Errorf("variable %q has a nil value", n.name)
		}
		return val, nil

	case *callExpr:
		if fn, ok := funs[n.name]; ok {
			args := make([]Value, len(n.args))
			for i, arg := range n.args {
				v, err := evaluate(arg, vars, funs)
				if err != nil {
					return nil, err
				}
				args[i] = v
			}
			result, err := fn(args...)
			if err != nil {
				return nil, err
			}
			if result == nil {
				return nil, fmt.Errorf("function %q returned no value", n.name)
			}
			return result, nil
		}
		return nil, fmt.Errorf("unknown function: %s", n.name)

	case *unaryExpr:
		switch n.op {
		case "not":
			val, err := evaluate(n.operand, vars, funs)
			if err != nil {
				return nil, err
			}
			b, err := val.Bool()
			if err != nil {
				return nil, fmt.Errorf("not: operand is not a bool: %w", err)
			}
			return BoolValue(!b), nil
		case "-":
			val, err := evaluate(n.operand, vars, funs)
			if err != nil {
				return nil, err
			}
			i, err := val.Int()
			if err != nil {
				return nil, fmt.Errorf("-: operand is not int: %w", err)
			}
			if i == math.MinInt {
				return nil, errors.New("-: integer overflow")
			}
			return IntValue(-i), nil
		default:
			return nil, fmt.Errorf("unknown unary operator: %s", n.op)
		}

	case *binaryExpr:
		return evalBinary(n, vars, funs)

	case *listExpr:
		elems := make([]Value, len(n.elems))
		for i, elem := range n.elems {
			v, evalErr := evaluate(elem, vars, funs)
			if evalErr != nil {
				return nil, evalErr
			}
			elems[i] = v
		}
		return ListValue(elems), nil

	default:
		return nil, fmt.Errorf("unknown expression type")
	}
}

func evalBinary(n *binaryExpr, vars map[string]Value, funs map[string]Func) (Value, error) {
	switch n.op {
	case "or":
		return evalOr(n, vars, funs)
	case "and":
		return evalAnd(n, vars, funs)
	case "xor":
		left, err := evaluate(n.left, vars, funs)
		if err != nil {
			return nil, err
		}
		right, err := evaluate(n.right, vars, funs)
		if err != nil {
			return nil, err
		}
		lb, err := left.Bool()
		if err != nil {
			return nil, fmt.Errorf("xor: left operand is not a bool: %w", err)
		}
		rb, err := right.Bool()
		if err != nil {
			return nil, fmt.Errorf("xor: right operand is not a bool: %w", err)
		}
		return BoolValue(lb != rb), nil

	case "==", "!=":
		return evalEqual(n, vars, funs)

	case "<", "<=", ">", ">=":
		return evalOrder(n, vars, funs)

	case "in":
		return evalIn(n, vars, funs)
	case "not in":
		contains, err := evalIn(n, vars, funs)
		if err != nil {
			return nil, fmt.Errorf("not in: %w", err)
		}
		b, err := contains.Bool()
		if err != nil {
			return nil, err
		}
		return BoolValue(!b), nil

	case "+", "-":
		return evalAddSub(n, vars, funs)

	case "*", "/":
		return evalMulDiv(n, vars, funs)

	default:
		return nil, fmt.Errorf("unknown operator: %s", n.op)
	}
}

// Short-circuit OR
func evalOr(n *binaryExpr, vars map[string]Value, funs map[string]Func) (Value, error) {
	left, err := evaluate(n.left, vars, funs)
	if err != nil {
		return nil, err
	}
	lb, err := left.Bool()
	if err != nil {
		return nil, fmt.Errorf("or: left operand is not a bool: %w", err)
	}
	if lb {
		return BoolValue(true), nil
	}
	right, err := evaluate(n.right, vars, funs)
	if err != nil {
		return nil, err
	}
	rb, err := right.Bool()
	if err != nil {
		return nil, fmt.Errorf("or: right operand is not a bool: %w", err)
	}
	return BoolValue(rb), nil
}

// Short-circuit AND
func evalAnd(n *binaryExpr, vars map[string]Value, funs map[string]Func) (Value, error) {
	left, err := evaluate(n.left, vars, funs)
	if err != nil {
		return nil, err
	}
	lb, err := left.Bool()
	if err != nil {
		return nil, fmt.Errorf("and: left operand is not a bool: %w", err)
	}
	if !lb {
		return BoolValue(false), nil
	}
	right, err := evaluate(n.right, vars, funs)
	if err != nil {
		return nil, err
	}
	rb, err := right.Bool()
	if err != nil {
		return nil, fmt.Errorf("and: right operand is not a bool: %w", err)
	}
	return BoolValue(rb), nil
}

func evalEqual(n *binaryExpr, vars map[string]Value, funs map[string]Func) (Value, error) {
	left, err := evaluate(n.left, vars, funs)
	if err != nil {
		return nil, err
	}
	right, err := evaluate(n.right, vars, funs)
	if err != nil {
		return nil, err
	}

	result, err := valuesEqual(left, right)
	if err != nil {
		return nil, err
	}

	if n.op == "!=" {
		result = !result
	}
	return BoolValue(result), nil
}

func valuesEqual(a, b Value) (bool, error) {
	// Compare only same-typed values; cross-type comparisons are errors
	// with a precise message naming both types.
	switch av := a.(type) {
	case BoolValue:
		bv, ok := b.(BoolValue)
		if !ok {
			return false, typeMismatch(a, b)
		}
		return av == bv, nil
	case IntValue:
		bv, ok := b.(IntValue)
		if !ok {
			return false, typeMismatch(a, b)
		}
		return av == bv, nil
	case StrValue:
		bv, ok := b.(StrValue)
		if !ok {
			return false, typeMismatch(a, b)
		}
		return av == bv, nil
	case ListValue:
		bv, ok := b.(ListValue)
		if !ok {
			return false, typeMismatch(a, b)
		}
		if len(av) != len(bv) {
			return false, nil
		}
		for i := range av {
			eq, err := valuesEqual(av[i], bv[i])
			if err != nil {
				return false, err
			}
			if !eq {
				return false, nil
			}
		}
		return true, nil
	default:
		return false, fmt.Errorf("cannot compare incompatible types: %T vs %T", a, b)
	}
}

// typeMismatch reports an equality comparison between two values of
// different concrete types.
func typeMismatch(a, b Value) error {
	return fmt.Errorf("cannot compare incompatible types: %T vs %T", a, b)
}

func evalOrder(n *binaryExpr, vars map[string]Value, funs map[string]Func) (Value, error) {
	left, err := evaluate(n.left, vars, funs)
	if err != nil {
		return nil, err
	}
	right, err := evaluate(n.right, vars, funs)
	if err != nil {
		return nil, err
	}

	// Try int comparison
	if li, lErr := left.Int(); lErr == nil {
		ri, rErr := right.Int()
		if rErr != nil {
			return nil, fmt.Errorf("order comparison: right operand is not int: %w", rErr)
		}
		switch n.op {
		case "<":
			return BoolValue(li < ri), nil
		case "<=":
			return BoolValue(li <= ri), nil
		case ">":
			return BoolValue(li > ri), nil
		case ">=":
			return BoolValue(li >= ri), nil
		}
	}

	// Try string comparison
	if ls, lErr := left.Str(); lErr == nil {
		rs, rErr := right.Str()
		if rErr != nil {
			return nil, fmt.Errorf("order comparison: right operand is not string: %w", rErr)
		}
		switch n.op {
		case "<":
			return BoolValue(ls < rs), nil
		case "<=":
			return BoolValue(ls <= rs), nil
		case ">":
			return BoolValue(ls > rs), nil
		case ">=":
			return BoolValue(ls >= rs), nil
		}
	}

	return nil, fmt.Errorf("order comparison: operands are not int or string")
}

func evalIn(n *binaryExpr, vars map[string]Value, funs map[string]Func) (Value, error) {
	val, err := evaluate(n.left, vars, funs)
	if err != nil {
		return nil, err
	}
	listVal, err := evaluate(n.right, vars, funs)
	if err != nil {
		return nil, err
	}
	list, err := listVal.List()
	if err != nil {
		return nil, fmt.Errorf("in: right operand is not a list: %w", err)
	}
	for _, elem := range list {
		eq, err := valuesEqual(val, elem)
		if err != nil {
			return nil, err
		}
		if eq {
			return BoolValue(true), nil
		}
	}
	return BoolValue(false), nil
}

func evalAddSub(n *binaryExpr, vars map[string]Value, funs map[string]Func) (Value, error) {
	left, err := evaluate(n.left, vars, funs)
	if err != nil {
		return nil, err
	}
	right, err := evaluate(n.right, vars, funs)
	if err != nil {
		return nil, err
	}
	li, err := left.Int()
	if err != nil {
		return nil, fmt.Errorf("%s: left operand is not int: %w", n.op, err)
	}
	ri, err := right.Int()
	if err != nil {
		return nil, fmt.Errorf("%s: right operand is not int: %w", n.op, err)
	}
	switch n.op {
	case "+":
		sum, err := checkedAdd(li, ri)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.op, err)
		}
		return IntValue(sum), nil
	case "-":
		diff, err := checkedSub(li, ri)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.op, err)
		}
		return IntValue(diff), nil
	}
	return nil, fmt.Errorf("unknown operator: %s", n.op)
}

func evalMulDiv(n *binaryExpr, vars map[string]Value, funs map[string]Func) (Value, error) {
	left, err := evaluate(n.left, vars, funs)
	if err != nil {
		return nil, err
	}
	right, err := evaluate(n.right, vars, funs)
	if err != nil {
		return nil, err
	}
	li, err := left.Int()
	if err != nil {
		return nil, fmt.Errorf("%s: left operand is not int: %w", n.op, err)
	}
	ri, err := right.Int()
	if err != nil {
		return nil, fmt.Errorf("%s: right operand is not int: %w", n.op, err)
	}
	switch n.op {
	case "*":
		prod, err := checkedMul(li, ri)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.op, err)
		}
		return IntValue(prod), nil
	case "/":
		if ri == 0 {
			return nil, errors.New("/: division by zero")
		}
		if li == math.MinInt && ri == -1 {
			return nil, errors.New("/: integer overflow")
		}
		return IntValue(li / ri), nil
	}
	return nil, fmt.Errorf("unknown operator: %s", n.op)
}

// checkedAdd returns a + b or an error on signed integer overflow
// (same-sign operands yielding an opposite-sign result).
func checkedAdd(a, b int) (int, error) {
	sum := a + b
	if (a^b) >= 0 && (a^sum) < 0 {
		return 0, fmt.Errorf("integer overflow: %d + %d", a, b)
	}
	return sum, nil
}

// checkedSub returns a - b or an error on signed integer overflow
// (same-sign operands yielding an opposite-sign result).
func checkedSub(a, b int) (int, error) {
	diff := a - b
	if (a^-b) >= 0 && (a^diff) < 0 {
		return 0, fmt.Errorf("integer overflow: %d - %d", a, b)
	}
	return diff, nil
}

// checkedMul returns a * b or an error on signed integer overflow.
func checkedMul(a, b int) (int, error) {
	prod := a * b
	if a != 0 && prod/a != b { // multiplication or division cannot round-trip
		return 0, fmt.Errorf("integer overflow: %d * %d", a, b)
	}
	return prod, nil
}
