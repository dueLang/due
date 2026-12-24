# Due

> Small kernel, Due power.

**A small language for _building and operating_ computational machines.**

Due is a statically typed, postfix language that compiles to C11. The compiler is written in Go.

```due
[2 3 + 4 *]
```

This adds 2 and 3, then multiplies by 4. The result is 20.

## Quick start

You need:

- Go (see `go.mod` for the version)
- A C11 compiler, such as GCC

Run these from the repository root:

```sh
go build -o due .
./due run examples/demo.due
```

New to Due? Start with the [tutorial](tutor.md).
For the full definition, see the [language specification](spec.md).

## Idea

A program describes a machine and runs values through it.

- **Declarations** describe what exists: types, values, and functions.
- **Expressions** describe what happens: values enter, operations act, and results follow.

## Computation

Due uses postfix application. Values come first; operations follow them.

There is no operator precedence. Each operation consumes the arguments specified by its type and produces a result.

Nested lists define separate computations:

```due
[[a b *] [c d *] +]
```

A computation may be written as a flat sequence, or its structure may be made explicit through nesting.

## Structure

A Due program is a tree of atoms and lists. There is one compound form: the bracketed list. It represents declarations, expressions, types, patterns, and code data.

The meaning of an application is determined by static types and function signatures. A function name denotes a call; `[fn f]` denotes the function itself.

Code may be constructed, inspected, and written as data. It is not executed as data.

## Rules

| Symbol | Meaning |
| --- | --- |
| `->` | A pure function |
| `=>` | A function that may have effects |
| `!` | Marks effectful function names and calls |
| `~>` | Separates a match pattern from its branch |

- Static typing, with no implicit conversions.
- Functions are pure by default.
- No mutable variables or hidden control flow.
- No macros or runtime `eval`.
- Tail calls use bounded stack space.

## Usage

| Command | Description |
| --- | --- |
| `./due check main.due` | Check a program without building it |
| `./due run main.due` | Build and run a program |
| `./due build -o app main.due` | Build an executable |
| `./due build -debug main.due` | Build with ASan, UBSan, and leak checking |
| `./due emit-c -o main.c main.due` | Emit C source |

To compile the emitted C yourself:

```sh
gcc -std=c11 -ffp-contract=off -o main main.c
```

## Design

Due takes structural ideas from Lisp and computational ideas from Forth. It does not aim to reproduce either language.

Its aim is to keep the language small while making computation explicit, composition simple, and program structure predictable.

The programmer describes relationships and operations. The compiler checks their meaning and organizes their execution.

Due is intended to be readable by people and machines alike.

## Development

```sh
gofmt -l .       # list unformatted files
go vet ./...
go test ./...
go build -o due .
```

### Layout

| Path | Contents |
| --- | --- |
| `*.go` | Compiler source and tests |
| `runtime/` | C runtime header |
| `std/` | Standard library: `option` and `result` |
| `examples/` | Example programs |
| `spec.md` | Language specification |
| `tutor.md` | Tutorial |

## License

See [LICENSE](LICENSE).
