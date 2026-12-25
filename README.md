# Due

> Small kernel, Due power.

**The most elegant language for people, language models, and compilers.**

```due
[def fib
 [fn [n: Int -> Int]
  [n
   [0 ~> 0]
   [1 ~> 1]
   [_ ~> [[n 1 - fib] [n 2 - fib] +]]
   match]]]

[def main!
 [fn [=> Unit]
  [10 fib int->string print!]]]
```

This prints `55`. The first two Fibonacci numbers are 0 and 1; each later number is the sum of the two before it.
Values come first and operations follow: `[n 1 - fib]` subtracts 1 from `n`, then applies `fib`.

## Quick start

You need Go (see `go.mod` for the version) and a C11 compiler, such as GCC or Clang. From the repository root:

```sh
go build -o due .
./due run examples/demo.due
```

| Command | Description |
| --- | --- |
| `./due check main.due` | Check a program without building it |
| `./due run main.due` | Build and run a program |
| `./due build -o app main.due` | Build an executable |
| `./due build -debug main.due` | Build with ASan, UBSan, and leak checking |
| `./due emit-c -o main.c main.due` | Emit C source |

To compile the emitted C yourself, use `cc -std=c11 -ffp-contract=off -o main main.c`.

Next, read the [tutorial](docs/tutor.md) or the full [language specification](docs/spec.md).

## A tour of the language

### Computation

Each operation takes the arguments specified by its type and produces a result. There is no operator precedence. Nesting is optional and can make structure clearer; both of these give 20:

```due
[2 3 + 4 *]
[[2 3 +] 4 *]
```

A flat sequence reads as a pipeline. This one doubles each number, keeps those above 5, and adds them:

```due
[def process-numbers
 [fn [xs: [Int List] -> Int]
  [xs
   [fn [x: Int -> Int] [x 2 *]] map
   [fn [x: Int -> Bool] [x 5 >]] filter
   0 [fn +] fold]]]

[def total [[1 2 3 4 list] process-numbers]]
```

`total` is 14. A function name on its own is a call; `[fn +]` passes the function itself.

### Data

Records have named fields. Construction, field access, and update are all postfix:

```due
[type Point [x: Float y: Float]]

[def distance-sq
 [fn [p1: Point p2: Point -> Float]
  [def dx [p1 :x p2 :x -.]]
  [def dy [p1 :y p2 :y -.]]
  [[dx dx *.] [dy dy *.] +.]]]

[def corner [x: 3.0 y: 4.0 Point]]
[def raised [corner y: 5.0 update]]
```

Values are immutable: `update` produces a new `Point` and leaves `corner` unchanged. There are no implicit conversions, so `Int` and `Float` use separate operators, such as `+` and `+.`.

### Effects

Functions are pure by default (`->`). A function that may have effects uses `=>`, and its name ends in `!`:

```due
[def greet!
 [fn [name: String => Unit]
  ["Hello, " name str-concat print!]]]
```

Effects are therefore visible both in a function's type and wherever it is called.

### Code as data

A program is a tree of atoms and bracketed lists. Declarations, expressions, types, and patterns all share this form, so code can be built and inspected as ordinary data:

```due
[def double-ast
 [fn [e: Expr -> Expr]
  [quote [[e unquote] [e unquote] +]]]]

[def my-code [[quote [10 20 *]] double-ast]]
```

`my-code` holds the expression `[[10 20 *] [10 20 *] +]`. It is not executed: Due has no macros or runtime `eval`.

### Notation at a glance

| Notation | Meaning |
| --- | --- |
| `->` | A pure function |
| `=>` | A function that may have effects |
| `!` | Marks effectful function names and calls |
| `~>` | Separates a match pattern from its branch |
| `x:` | Labels a parameter or field |
| `:x` | Reads a field |
| `m:f` | Refers to `f` in imported module `m` |

## Design

The guiding rule is **one mechanism, one notation**. A feature should earn its place by making programs clearer, not merely shorter.

The same constraints serve three readers:

- **People** should find it easy to read and write. Symbols are few, and flat sequences avoid deep nesting.
- **Language models** should be able to learn it from one specification. Regular syntax, explicit effects, and static checks leave less to guess and expose many mistakes early.
- **Compilers** should find it easy to analyze. A uniform tree, static types, immutable values, and marked effects provide a simple basis for checking, optimization, and verification.

Due takes structural ideas from Lisp and computational ideas from Forth, without aiming to reproduce either.

### Goals

Three directions:

- Memory safety without manual memory management
- Deterministic memory reclamation in the reference implementation, with no tracing garbage collector
- Automatic proof of stated program properties

## Specification and implementation

The [specification](docs/spec.md) defines what a Due program means, independently of any compiler. This repository contains the reference compiler, written in Go and targeting C11. Other implementations may target native code, WebAssembly, or another language, provided they preserve the specified behavior.

## Development

```sh
gofmt -l .       # list unformatted files
go vet ./...
go test ./...
```

| Path | Contents |
| --- | --- |
| `*.go` | Reference compiler source and tests |
| `runtime/` | C runtime header |
| `std/` | Standard library: `option` and `result` |
| `examples/` | Example programs |
| `docs/` | Language specification and tutorial |

## License

See [LICENSE](LICENSE).
