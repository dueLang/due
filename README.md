# Due

Due: Small kernel, Due power -- **A small language for building and operating computational machines.**

## Idea

A program describes a machine and runs values through it.

Declarations define the machine: its types, values, and functions.

Executable expressions operate the machine: values enter, operations act, and results follow.

The distinction is simple:

- Declarations describe what exists.
- Expressions describe what happens.

## Computation

Due uses postfix application.

```due
[2 3 + 4 *]
```

Values come first. Operations follow them.

There is no operator precedence. Each operation consumes the arguments specified by its type and produces a result.

Nested lists define separate computations.

```due
[[a b *] [c d *] +]
```

The programmer may write a computation as a flat sequence or make its structure explicit through nesting.

## Structure

A Due program is a tree of atoms and lists.

The same structure represents declarations, expressions, types, patterns, and code data.

There is one compound form: the bracketed list.

The meaning of an application is determined by static types and function signatures. A function name denotes a call; `[fn f]` denotes the function itself.

## Rules

- Static typing. No implicit conversions.
- Pure functions by default.
- `->` denotes a pure function.
- `=>` denotes a function that may have effects.
- `!` marks effectful function names and calls.
- `~>` separates a match pattern from its branch.
- No mutable variables or hidden control flow.
- No macros or runtime `eval`.
- Tail calls use bounded stack space.

Code may be constructed, inspected, and written as data. It is not executed as data.

## Design

Due takes structural ideas from Lisp and computational ideas from Forth.

It does not aim to reproduce either language.

Its aim is to keep the language small while making computation explicit, composition simple, and program structure predictable.

The programmer describes relationships and operations. The compiler checks their meaning and organizes their execution.

Due is intended to be readable by people and machines alike.
