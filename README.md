# go-eval

A small, dependency-free Go library for evaluating expressions that return boolean values. It is designed for rule engines and conditional logic, where you want to describe conditions as readable scripts evaluated against a set of variables and user-defined functions.

## Features

- **No dependencies** — pure standard library.
- **Typed values** — booleans, integers, strings, and lists with explicit type safety.
- **User-defined functions** — plug in your own Go functions into scripts by name.
- **Short-circuit logic** — `and` and `or` evaluate lazily, so the right-hand side is skipped when the result is already determined.
- **Readable script language** — a compact expression syntax with clear operator precedence.

## Installation

```sh
go get github.com/yuce/go-eval
```

Requires Go 1.27 or later.

## Quick Start

```go
package main

import (
	"fmt"
	"strings"

	eval "github.com/yuce/go-eval"
)

func main() {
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
		panic(err)
	}
	fmt.Println(ok) // true
}
```

## API

### `Bool`

```go
func Bool(script string, vars map[string]Value, funs map[string]Func) (bool, error)
```

The single entry point. It tokenizes, parses, and evaluates `script`, returning the boolean result or an error if parsing or evaluation fails (e.g., type mismatch, unknown identifier, division by zero).

- **`script`** — the expression to evaluate.
- **`vars`** — variable names mapped to their `Value`.
- **`funs`** — function names mapped to a `Func` implementation.

### `Value` interface

All values implement this interface:

```go
type Value interface {
	Bool() (bool, error)
	Int() (int, error)
	Str() (string, error)
	List() ([]Value, error)
}
```

The method matching a value's type returns the value and `nil`; the others return an error describing the invalid conversion.

| Type | Underlying | Successful method |
|------|-----------|-------------------|
| `BoolValue` | `bool` | `Bool()` |
| `IntValue` | `int` | `Int()` |
| `StrValue` | `string` | `Str()` |
| `ListValue` | `[]Value` | `List()` |

### `Func` type

```go
type Func func(inputs ...Value) (Value, error)
```

A user-provided function that accepts a variable number of values and returns a value or an error. Functions are referenced in scripts by name and may contain the `:` character (e.g., `str:upper`).

## Script Language

### Literals

| Kind | Examples |
|------|----------|
| Boolean | `true`, `false` |
| Integer | `42`, `-1` |
| String | `"hello world"` |
| List | `[1, 2, "three"]` |

String literals support the escape sequences `\"`, `\\`, `\n`, and `\t`.

Comments start with `#` and run to the end of the line; they are ignored by the tokenizer.

### Identifiers

Identifiers reference variables or functions. They are alphanumeric with underscores (and, for functions, the `:` character), typically starting with a letter or underscore.

### Operators and Precedence

Listed from **highest** to **lowest** precedence:

| Precedence | Operator(s) | Description |
|-----------|-------------|-------------|
| 1 | `( )` | Grouping |
| 2 | `func()` | Function call |
| 3 | `not`, `-` | Logical NOT, negation (unary) |
| 4 | `*`, `/` | Multiplication, division |
| 5 | `+`, `-` | Addition, subtraction |
| 6 | `in`, `not in` | List membership |
| 7 | `==`, `!=`, `<`, `<=`, `>`, `>=` | Comparison |
| 8 | `and`, `xor` | Logical AND, XOR |
| 9 | `or` | Logical OR |

### Operator Behavior

- **Math** (`+`, `-`, `*`, `/`) — defined for `(int, int)`. Division by zero is an error.
- **Membership** (`in`, `not in`) — defined for `(Value, ListValue)`; `in` is true if the left value equals any element of the right list, `not in` is its negation.
- **Equality** (`==`, `!=`) — defined for `(bool, bool)`, `(int, int)`, `(str, str)`, and `(list, list)`. Lists compare element-wise.
- **Ordering** (`<`, `<=`, `>`, `>=`) — defined for `(int, int)` and `(string, string)`.
- **Logic** (`or`, `and`, `xor`, `not`) — defined for `bool`. `and` and `or` support short-circuit evaluation.

### Error Handling

Evaluation returns an error when:

- An identifier is not found in `vars` or `funs`.
- An operator is applied to incompatible types.
- A user function returns an error.
- The script is syntactically invalid.
- Division by zero occurs.

## Development

```sh
# Run the tests
go test ./...
```
