# Specification: go-eval

`go-eval` is a Go library for evaluating expressions and returning results. It specifically provides a mechanism to evaluate scripts that return boolean values, often used for rule engines or conditional logic.

## API

### Core Function

The library provides a single entry point:

```go
func Bool(script string, vars map[string]Value, funs map[string]Func) (bool, error)
```

- **`script`**: A string containing the expression to evaluate.
- **`vars`**: A map of variable names to their corresponding `Value`.
- **`funs`**: A map of function names to their corresponding `Func` implementation.
- **Returns**: The boolean result of the evaluation or an error if parsing or evaluation fails (e.g., type mismatch, unknown identifier).

### Types

#### Value Interface

All values in `go-eval` implement the `Value` interface:

```go
type Value interface {
    Bool() (bool, error)
    Int() (int, error)
    Str() (string, error)
    List() ([]Value, error)
}
```

#### Concrete Value Types

1.  **`BoolValue (bool)`**
    - `Bool()`: Returns value, nil.
    - All other methods return an error.
2.  **`IntValue (int)`**
    - `Int()`: Returns value, nil.
    - All other methods return an error.
3.  **`StrValue (string)`**
    - `Str()`: Returns value, nil.
    - All other methods return an error.
4.  **`ListValue ([]Value)`**
    - `List()`: Returns value, nil.
    - All other methods return an error.

#### Func Type

```go
type Func func(inputs ...Value) (Value, error)
```

## Script Language

### Identifiers

Identifiers can represent variables or functions. They follow standard naming conventions (alphanumeric and underscore, usually starting with a letter or underscore).

Functions may also contain the `:` character.

### Literals

- **Boolean**: `true`, `false`
- **Integer**: e.g., `42`, `-1`
- **String**: e.g., `"hello world"`
- **List**: e.g., `[1, 2, "three"]`

### Comments

A `#` character starts a comment that runs to the end of the line. Comments may appear anywhere whitespace is allowed (including at the end of the script).

### Operators and Precedence

Operators are listed from highest to lowest precedence:

1.  `(` `)` (Grouping)
2.  `func()` (Function Call)
3.  `not` (Logical NOT)
4.  `*`, `/` (Multiplication, Division)
5.  `+`, `-` (Addition, Subtraction)
6.  `in`, `not in` (List Membership)
7.  `==`, `!=`, `<`, `<=`, `>`, `>=` (Comparison)
8.  `and`, `xor` (Logical AND, XOR)
9.  `or` (Logical OR)

#### Operator Behavior

- **Math (`+`, `-`, `*`, `/`)**: Defined for `(int, int)`.
- **Membership (`in`, `not in`)**: Defined for `(Value, ListValue)`.
- **Equality (`==`, `!=`)**: Defined for `(bool, bool)`, `(int, int)`, `(str, str)`, `(list, list)`.
- **Ordering (`<`, `<=`, `>`, `>=`)**: Defined for `(int, int)`, `(string, string)`.
- **Logic (`or`, `and`, `xor`, `not`)**: Defined for `bool`.
    - `and` and `or` MUST support short-circuit evaluation.

### Error Handling

Evaluation fails with an error if:
- An identifier is not found in `vars` or `funs`.
- An operator is applied to incompatible types.
- A function call returns an error.
- A script is syntactically invalid.

## Example Usage

```go
script := `
    (str:upper(OS) == "LINUX" and ARCH in ["amd64", "arm64"]) or
    (OS == "openbsd" and ARCH == "arm64")
`
vars := map[string]Value{
    "OS": StrValue("linux"),
    "ARCH": StrValue("amd64"),
}
funs := map[string]Func{
    "str:upper": func(inputs ...Value) (Value, error) {
        if len(inputs) != 1 {
            return nil, fmt.Errorf("str_upper: expected 1 argument, got %d", len(inputs))
        }
        s, err := inputs[0].Str()
        if err != nil {
            return nil, fmt.Errorf("str_upper: %w", err)
        }
        return StrValue(strings.ToUpper(s)), nil
    },
}
ok, err := eval.Bool(script, vars, funs)
// ok == true, err == nil
```
