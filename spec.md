# The Due Programming Language -- Version 0.9

## 0. Introduction

Due is a small, statically typed language with explicit effects. Its programs are written as trees, and the same notation serves for programs and for data describing programs. It is intended to be read and written by people and machines alike.

The language rests on four ideas.

**Declarations come first; actions come last.** A declaration says what something is, and begins with a declaration word. An action computes something now, and ends with the word that does the work.

```due
[def area [w h *]]
```

Here `def` declares, and `*` acts.

**One form, one meaning.** There are no implicit conversions, no overloaded operators, and no shadowed names. A type is defined, constructed and matched in the same shape.

**Purity is the default.** A function with effects has `=>` in its type and `!` at the end of its name.

**The syntax is the tree.** A program consists of atoms and bracketed lists. There are no abbreviations, and nothing is expanded by the reader.

### 0.1 Notation

Blocks marked `due` contain source text. Blocks marked `text` contain grammar or other descriptive notation.

A *static error* must be reported before the program runs. A *trap* stops a running program (Section 3.4).

---

## 1. Lexical Conventions

### 1.1 Source Text

Source text is encoded in UTF-8. Identifiers and syntactic symbols use ASCII only; strings and comments may contain any Unicode character.

The only structural delimiters are `[` and `]`. The empty list `[]` is not permitted.

A semicolon begins a comment, which extends to the end of the line. A semicolon inside a string is an ordinary character.

A *word* is a maximal run of characters containing no white space, bracket, double quote or semicolon. Each word must belong, as a whole, to one of the classes below. Thus `1abc` is a static error, not a number followed by a name.

Full-width brackets, semicolons, colons, quotes and spaces outside strings and comments are static errors. The diagnostic should suggest the ASCII equivalent.

### 1.2 Reserved Words

| Class | Words | Position |
|---|---|---|
| Declaration | `import` `export` `type` `def` `fn` `quote` | first in a list |
| Action | `match` `list` `dict` `unquote` `splice` | last in a list |
| Marker | `->` `=>` `~>` `_` | as the grammar requires |

A reserved word in any other position is a static error, except where Section 12.1 permits it as data within `quote`.

### 1.3 Atoms

| Class | Description | Examples |
|---|---|---|
| Literal | number, string, boolean or unit | `42` `-5` `3.14` `"hi"` `true` `unit` |
| ValueSym | lower-case name, or operator | `x` `map` `some` `+.` |
| EffectSym | name followed by `!` | `print!` |
| TypeSym | capitalized name of two or more characters | `Int` `Option` |
| TypeVar | one capital letter | `A` `T` |
| ParamLabel | function parameter label | `x:` `action!:` |
| FieldLabel | record field label | `x:` |
| FieldSym | name preceded by `:` | `:x` |

```text
name       ::= lower (letter | digit | "-" | ">" | "=" | "?")*
operator   ::= ("+" | "-" | "*" | "/" | "%" | "=" | "<" | ">" | "!" | ".")+
ValueSym   ::= name | operator
EffectSym  ::= name "!"
TypeSym    ::= upper (letter | digit)+
TypeVar    ::= upper
ParamLabel ::= name "!"? ":"
FieldLabel ::= name ":"
FieldSym   ::= ":" name
Int        ::= "-"? digit+
Float      ::= "-"? digit+ "." digit+ (("e" | "E") ("+" | "-")? digit+)?
```

Reserved words, `true`, `false` and `unit` may not be used as names. An operator may not end in `!`. The markers `->`, `=>` and `~>` are not operators.

A word such as `x:` is a ParamLabel in a function signature and a FieldLabel in a record. A parameter label ends in `!` only when it names an effectful function; a field label never contains `!`.

`-5` is a literal. A `-` standing alone is subtraction.

### 1.4 Strings

A string is a sequence of Unicode scalar values enclosed in double quotes. The escapes are `\"`, `\\`, `\n` and `\t`; any other escape is a static error. A string literal may not contain an unescaped newline. All other characters stand for themselves.

---

## 2. Structure

### 2.1 Trees

```text
Node ::= Atom | [ Node+ ]
```

Every program is a sequence of Nodes. Not every sequence of Nodes is a program; the remaining rules are given in Appendix A.

### 2.2 Recognizing a Form

Look first at the beginning of the list. If there is no declaration word there, look at the end.

| Test | Form |
|---|---|
| first element is a declaration word | that declaration |
| last element is `match`, `list` or `dict` | that action |
| last element is a TypeSym | record construction |
| last element is a function name or FieldSym | application |
| otherwise | static error |

This table applies to definitions and expressions. Types, signatures, patterns and branches occur only where the grammar calls for them. `unquote` and `splice` occur only within `quote`.

### 2.3 Application

An operator follows its operands.

```due
[a b +]            ; a + b
[a b + c *]        ; (a + b) * c
[a [b c *] +]      ; a + (b * c)
[a b c f]          ; f(a, b, c)
```

There is no operator precedence. An operator consumes completed operands, not a fixed number of preceding words.

### 2.4 Calls and Function Values

| Form | Meaning |
|---|---|
| `f` within an application | call `f` |
| `[f]` | call `f` with no arguments |
| `[fn f]` | the function `f` as a value |
| bare function name elsewhere | static error |
| `x`, not a function | the value of `x` |
| `[x]`, where `x` is not a function | static error |

```due
[xs [fn double] map]
[xs 0 [fn +] fold]
```

Brackets are never used merely for grouping.

A function value produced by a nested list is an operand and is not called. To call it, first give it a name with `def`.

---

## 3. Evaluation

### 3.1 Environment

An expression is evaluated in an immutable lexical environment, which associates names with values. The operand stack described below is a means of definition. It is not visible to the program, and an implementation need not have one.

### 3.2 Evaluating an Application

An application is evaluated as follows.

1. Begin with an empty stack and scan the elements from left to right.
2. On a name of function type, remove the arguments its signature requires, call it, and push the result.
3. On a FieldSym, remove one record and push the value of the field.
4. On any other expression, evaluate it and push the result.
5. At the end, exactly one value must remain.

For `[a b + c *]`:

| Element | Stack afterwards |
|---|---|
| `a` | `a` |
| `b` | `a, b` |
| `+` | `a+b` |
| `c` | `a+b, c` |
| `*` | `(a+b)*c` |

Too few operands, too many results, or an operand of the wrong type is a static error.

Whether a name denotes a function is decided by its static type. A name whose type is a type variable is treated as an ordinary value.

### 3.3 Order

Arguments are taken in the order of the signature, so `[a b -]` means `a - b`.

Subexpressions are evaluated from left to right. Each nested list has its own stack. All function arguments are evaluated before the call, including those of `and` and `or`. Where evaluation must be conditional, use `match`.

### 3.4 Traps

Integer overflow, integer division by zero, exhaustion of resources and similar failures cause a trap. A trap terminates the program. It is not an effect and cannot be caught.

Failures that a program is expected to handle should be represented by `Option` or `Result`.

---

## 4. Declarations

### 4.1 `def`

```text
[def name expr]
```

```due
[def x 10]
[def y [x 2 *]]
```

A `def` associates a name with a value. It produces no value itself, and may appear only at the top level of a module or within a sequence (Section 6).

A name may not be redefined in the same scope or in an enclosed one. Built-in names belong to the outermost scope. Scopes that do not enclose one another may use the same names.

### 4.2 `type`

```text
[type TypeHead definition]
```

A product type has named fields.

```due
[type Point [x: Float y: Float]]
[type [A B Pair] [first: A second: B]]
```

A sum type has alternatives, each introduced by a constructor.

```due
[type Color [red green blue]]
[type Shape [[Float circle] [Float Float rect]]]
```

The three uses of a constructor have the same shape:

| Use | With payload | Without payload |
|---|---|---|
| Definition | `[T some]` | `none` |
| Construction | `[42 some]` | `none` |
| Pattern | `[v some]` | `none` |

The following types are built in and may not be redefined.

```due
[type [T Option] [none [T some]]]
[type [T E Result] [[T ok] [E err]]]
[type [A List] [nil [A [A List] cons]]]
```

Types are defined only at the top level of a module. They may be recursive.

### 4.3 `fn`

`fn` declares a function value. It has two forms.

The first declares a new function:

```text
[fn [parameters -> ReturnType]
 body1
 ...
 bodyN]
```

```due
[fn [x: Int y: Int -> Int]
 [x y +]]

[fn [-> Float]
 3.14159]
```

Parameter types and the return type must be given. Within the body, a parameter is known by its label without the colon. The body is a sequence and is evaluated only when the function is called. A function with effects is written with `=>` in place of `->`.

The second form refers to an existing function without calling it:

```due
[fn double]
```

The name must have a function type. It may denote a built-in function, an operator, a constructor with a payload, or a parameter.

### 4.4 `import` and `export`

```due
[import [sin cos] "std/math"]
[export [distance Point]]
```

These appear only at the top level of a module. Importing or exporting a type includes its constructors and fields. Modules may not depend on one another in a cycle.

### 4.5 `quote`

`quote` declares that its contents are data rather than an expression to be evaluated. It is described in Section 12.

---

## 5. Actions

### 5.1 `match`

```text
[target
 [pattern1 ~> body1 ... bodyN]
 [pattern2 ~> body1 ... bodyN]
 match]
```

```due
[opt
 [none ~> 0]
 [[v some] ~> v]
 match]
```

The target is a single expression. A computed target therefore needs its own brackets, as in `[[n 1 <=] ... match]`.

| Pattern | Examples |
|---|---|
| Literal | `0` `true` `"yes"` |
| Wildcard | `_` |
| Variable | `n` |
| Variant | `none` `[v some]` `[h t cons]` |
| Record | `[x: px y: _ Point]` |
| Code | `[quote [[a unquote] 0 +]]` |

The rules are these.

- Patterns may be nested. A record pattern must mention every field.
- The name of a visible constructor is a constructor pattern. Any other name binds a new variable, and may not shadow an existing one.
- A variable may be bound only once in a pattern.
- A floating-point literal may not be used as a pattern, except within a code pattern.
- Branches are tried from top to bottom, and only the selected branch is evaluated.
- Branches must be exhaustive and none may be redundant. Code patterns do not count towards exhaustiveness.
- All branches must have the same type.
- A branch is always written with `~>`. Its effects belong to the enclosing function.

### 5.2 `list` and `dict`

```due
[1 2 3 list]
["a" 1 "b" 2 dict]
```

These words collect every element before them in the list. Each element is a separate expression, so a computed element needs its own brackets: `[[a b +] c list]`.

Elements are evaluated from left to right. The elements of a list must have one type, as must the keys of a dictionary, and likewise its values. If a key is repeated, the last value is kept.

Neither form may be empty. The empty list is `nil`; the empty dictionary is `dict-empty`.

### 5.3 Records

```due
[x: 3.0 y: 4.0 Point]   ; construction
[pt :x]                 ; access
[p1 :x p2 :x -.]        ; access within an application
```

Each field must be given exactly once. Fields may appear in any order and are evaluated in the order written. Each label is followed by one expression, as in `[x: [a b +.] y: 0.0 Point]`.

A FieldSym is not a function value; `[fn :x]` is a static error.

---

## 6. Sequences

The body of a function or branch is a sequence.

```due
[fn [x: Int -> Int]
 [def a [x 2 *]]
 [def b [a 3 +]]
 b]
```

Items are evaluated in order, and a definition is visible to the items after it. The last item must be an expression, and its value is the value of the sequence. Each expression has its own stack.

The final `b` above is not written `[b]`, which would be a call with no arguments.

A compiler should warn when the result of a pure expression is discarded.

### 6.1 Standard Layout

- A declaration word shares a line with its name or signature.
- Each item of a sequence begins a new line, and closing brackets follow the last item.
- The target of a `match`, each branch, and the closing `match]` begin separate lines.

Layout has no effect on meaning.

---

## 7. Types

### 7.1 Type Expressions

The basic types are `Int`, `Float`, `Bool`, `String`, `Unit` and `Expr`.

```due
[Int List]
[String Int Dict]
[Int String Result]
[[Int List] Option]
[Int Int -> Int]
[String => Unit]
[-> Int]
[=> String]
```

Nested types must be bracketed. Dictionary keys must be `Int`, `Bool` or `String`. A program may not abstract over the key type; only the built-in dictionary operations do so.

### 7.2 Typing and Effects

Every expression has a type and an effect. The effect is either *pure* or *effectful*.

A call is effectful if the type of the function called has `=>`. An expression is effectful if evaluating it may execute an effectful call. Effects therefore propagate from every subexpression that may be evaluated:

- the arguments of an application, and the calls it makes;
- the items of a sequence;
- the elements of a list or dictionary, and the fields of a record;
- the target of a `match` and the bodies of all its branches, although only one branch is evaluated;
- the expressions in the `unquote` and `splice` holes of a `quote`, but not its other contents.

An `fn` expression is itself pure; the effect of its body is recorded in the function's type.

### 7.3 Checking

Each operator has one signature. The number and types of its arguments must agree with that signature, and the result of a function body must agree with the declared return type. A field access is resolved from the known record type of its operand.

All type errors are static errors.

### 7.4 Polymorphism

Due has rank-one parametric polymorphism. Type variables in a signature are implicitly universally quantified.

```due
[def identity
 [fn [x: A -> A]
  x]]
```

A type variable in an inner function refers to the variable of the same name in an enclosing function, if there is one. A polymorphic name is instantiated at each use.

Undetermined type variables in a pure definition may be generalized. In an effectful expression they are a static error.

### 7.5 Effects and Names

```due
[def greet!
 [fn [name: String => Unit]
  ["Hello, " print!]
  [name print!]
  ["\n" print!]]]
```

If the body of a function is effectful, its signature must use `=>`. A function whose body is pure may also be declared with `=>`; its type is then effectful, and calls to it are treated as such.

A binding whose type is a `=>` function must have a name ending in `!`. No other binding may have such a name. The rule applies to definitions, parameters and pattern variables.

Record field names do not carry `!`. An effectful function taken from a record must be bound to a name ending in `!` before it can be called.

As a result, every effectful call is marked where it occurs. The expression `[fn greet!]` obtains a function value and has no effect.

### 7.6 Pure Functions in Effectful Positions

A function of type `[T -> R]` may be supplied where `[T => R]` is required. The reverse is not permitted. This is a subtype relation: the value is not changed, and the relation does not extend through other type constructors.

### 7.7 Higher-order Effects

```due
[def twice!
 [fn [action!: [=> Unit] => Unit]
  [action!]
  [action!]]]
```

There is no effect polymorphism. Operations that need both forms, such as `map` and `map!`, are provided separately.

---

## 8. Modules and Recursion

### 8.1 Modules

A module consists of `import`, `export`, `type` and `def` declarations. Its top-level names are visible throughout the module.

Top-level definitions must be pure. They are initialized when the program starts, before `main!` is called, and an imported module is initialized before the module that imports it.

Within a module, values other than functions are initialized in order of dependency. Where there is no dependency, the order is that of the text. Initialization dependencies may not form a cycle; dependencies arising through function bodies are included.

### 8.2 Recursion

When the content of a `def` is directly a new `fn`, the name being defined is visible in the function's body.

Top-level functions may be mutually recursive. The compiler collects their signatures before checking their bodies. Local functions may call themselves but may not be mutually recursive.

### 8.3 Tail Calls

Due has no `loop`, `while` or `for`. Repetition is expressed by collection operations or by tail recursion. The latter is practical only because of the guarantee given here.

*Tail position* is defined as follows.

1. The last expression of a function body is in tail position.
2. If a `match` is in tail position, the last expression of each branch is in tail position.
3. If an application is in tail position, a function call made by its last operator is a *tail call*.

The target of a `match`, the arguments of a function, the elements of a list, dictionary or record, and all but the last expression of a sequence are not in tail position.

**Every conforming implementation must guarantee the following.**

- Any number of successive tail calls uses a bounded amount of call stack. The bound does not depend on the number of calls.
- The guarantee covers self-recursion, mutual recursion, calls between modules and calls through function values. It covers pure and effectful functions alike.
- The guarantee does not depend on the level of optimization. Debugging builds are not exempt.
- Tail calls preserve the order of evaluation and of effects.

Self-recursion:

```due
[def factorial-from
 [fn [n: Int acc: Int -> Int]
  [[n 1 <=]
   [true ~> acc]
   [false ~> [[n 1 -] [n acc *] factorial-from]]
   match]]]

[def factorial
 [fn [n: Int -> Int]
  [n 1 factorial-from]]]
```

Mutual recursion, for non-negative `n`:

```due
[def even?
 [fn [n: Int -> Bool]
  [n
   [0 ~> true]
   [_ ~> [n 1 - odd?]]
   match]]]

[def odd?
 [fn [n: Int -> Bool]
  [n
   [0 ~> false]
   [_ ~> [n 1 - even?]]
   match]]]
```

An effectful loop:

```due
[def echo!
 [fn [=> Unit]
  [[read-line!]
   ["quit" ~> unit]
   [line ~>
    [line print!]
    ["\n" print!]
    [echo!]]
   match]]]
```

In `[n [n 1 - f] *]` the call to `f` is not a tail call, since a multiplication remains to be done. Such recursion is legal, but its use of the stack may grow with depth. Exhausting the stack causes a trap.

### 8.4 Program Entry

Execution begins at `main!`, whose type is `[=> Unit]`.

```due
[def main!
 [fn [=> Unit]
  ["Name: " print!]
  [read-line! greet!]]]
```

---

## 9. Built-in Operations

### 9.1 Numbers

| Type | Representation | Range and precision |
|---|---|---|
| `Int` | 64-bit two's complement | -9223372036854775808 to 9223372036854775807 |
| `Float` | IEEE 754 binary64 | about 1.797693e308 in magnitude; 15 to 17 significant digits |

Representations and results are the same on all machines.

For `Int`:

- A literal out of range is a static error.
- Overflow in `+`, `-`, `*` or `/` causes a trap. Values do not wrap around.
- `/` truncates towards zero. The result of `%` has the sign of the dividend.
- `/` and `%` trap when the divisor is zero.
- Dividing the least integer by `-1` traps; the corresponding remainder is `0`.

For `Float`:

- Rounding is to nearest, with ties to even.
- Every operation is rounded to binary64. Extended precision and fused multiply-add may not be substituted.
- Division by zero and overflow yield infinities or NaN according to IEEE 754. They do not trap.
- If either operand is NaN, `!=.` yields `true` and all other comparisons yield `false`.
- A literal that rounds to infinity is a static error.
- The bit pattern of a NaN cannot be observed.

### 9.2 Arithmetic and Comparison

| Operators | Type |
|---|---|
| `+` `-` `*` `/` `%` | `[Int Int -> Int]` |
| `+.` `-.` `*.` `/.` | `[Float Float -> Float]` |
| `=` `!=` `<` `>` `<=` `>=` | `[Int Int -> Bool]` |
| `=.` `!=.` `<.` `>.` `<=.` `>=.` | `[Float Float -> Bool]` |

### 9.3 Booleans and Strings

| Name | Type |
|---|---|
| `and` `or` | `[Bool Bool -> Bool]` |
| `not` | `[Bool -> Bool]` |
| `bool=` | `[Bool Bool -> Bool]` |
| `str=` | `[String String -> Bool]` |
| `str-concat` | `[String String -> String]` |

### 9.4 Conversions

| Name | Type | Remarks |
|---|---|---|
| `int->float` | `[Int -> Float]` | may round when the magnitude exceeds 2^53 |
| `float->int` | `[Float -> Int]` | truncates; traps on NaN, infinity or overflow |
| `int->string` | `[Int -> String]` | decimal, without leading zeros |
| `float->string` | `[Float -> String]` | see below |
| `expr->string` | `[Expr -> String]` | see Section 12.4 |

`float->string` uses the fewest significant decimal digits that identify the value uniquely among binary64 numbers. If several such decimals exist, it uses the one nearest the value; if two are equally near, the one whose last digit is even.

Let the result be `d.ddd` times ten to the power `e`, with a non-zero leading digit. If `e` is at least -5 and less than 16, positional notation is used. Otherwise the form is `d.ddde+N` or `d.ddde-N`, with no leading zeros in `N`. At least one digit always follows the point. Zero is written `0.0` or `-0.0`.

The remaining values are written `inf`, `-inf` and `nan`. These are not literals.

### 9.5 Collections

| Name | Type |
|---|---|
| `map` | `[[A List] [A -> B] -> [B List]]` |
| `filter` | `[[A List] [A -> Bool] -> [A List]]` |
| `fold` | `[[A List] B [B A -> B] -> B]` |
| `map!` | `[[A List] [A => B] => [B List]]` |
| `each!` | `[[A List] [A => Unit] => Unit]` |
| `dict-empty` | `[K V Dict]` |
| `dict-get` | `[[K V Dict] K -> [V Option]]` |
| `dict-put` | `[[K V Dict] K V -> [K V Dict]]` |
| `dict-remove` | `[[K V Dict] K -> [K V Dict]]` |

`dict-empty` is a value; the others are functions. Collections are immutable.

List operations call their function arguments in list order. `fold` proceeds from the left. The call stack used by the operations themselves may not grow with the length of the list.

### 9.6 Input and Output

| Name | Type |
|---|---|
| `print!` | `[String => Unit]` |
| `read-line!` | `[=> String]` |

`print!` writes its argument to the standard output, encoded in UTF-8, and adds nothing. `read-line!` returns the next line of the standard input without its line terminator.

End of input, when no characters remain, causes `read-line!` to trap. Any other input or output failure also traps.

---

## 10. Closures and Storage

A function value consists of a signature, a body and the environment in which it was created.

```due
[def make-adder
 [fn [k: Int -> [Int -> Int]]
  [fn [x: Int -> Int]
   [x k +]]]]

[def add3 [3 make-adder]]
[def eight [5 add3]]
```

The environment is immutable.

Storage is managed by the implementation, not by the programmer. This specification does not prescribe a method, and in particular does not assume a garbage collector.

Whatever method is used, it may not weaken the guarantee of Section 8.3. Local resources no longer needed by the current call must be released or transferred before a tail call is made.

---

## 11. Execution

The observable behaviour of a program consists of:

- its final value;
- whether it terminates;
- the first trap, if any;
- its effects and their order.

A compiler may reorder computations or perform them in parallel, provided that the observable behaviour is that of the sequential evaluation described in Sections 3, 5, 6 and 8.

The point at which resources are exhausted may vary between implementations and machines. This does not relax the stack guarantees of Sections 8.3 and 9.5.

---

## 12. Code as Data

### 12.1 `quote`

```due
[quote x]
[quote [10 20 *]]
```

The value of a `quote` is a tree of type `Expr`. The parts written directly are not evaluated, and names in them are not resolved. Reserved words other than `quote`, `unquote` and `splice` may appear as data.

### 12.2 Holes

A hole in quoted code is filled by the value of an expression.

| Hole | Inserts | Required type |
|---|---|---|
| `[e unquote]` | one node | `Expr`, `Int`, `Float`, `Bool`, `String` or `Unit` |
| `[e splice]` | zero or more adjacent nodes | `[Expr List]` |

```due
[def double-ast
 [fn [e: Expr -> Expr]
  [quote [[e unquote] [e unquote] +]]]]

[def call-ast
 [fn [f: Expr args: [Expr List] -> Expr]
  [quote [[args splice] [f unquote]]]]]

[def add-n-ast
 [fn [e: Expr n: Int -> Expr]
  [quote [[e unquote] [n unquote] +]]]]
```

- Holes are evaluated from left to right. Each contains exactly one expression.
- A value of a basic type other than `Expr` becomes a literal node. A string becomes a string literal; it is not parsed as code.
- Inserting an infinity or NaN causes a trap, since neither has a literal form.
- The type of a hole must be known statically and may not be a type variable.
- `splice` may appear only within a list. If splicing would leave an empty list, a trap occurs.
- Holes may appear only within `quote`.
- `quote` may not be nested, even within the expression of a hole.

### 12.3 Code Patterns

The notation that constructs code also matches it.

```due
[def simplify
 [fn [e: Expr -> Expr]
  [e
   [[quote [[a unquote] 0 +]] ~> a]
   [[quote [[a unquote] 1 *]] ~> a]
   [_ ~> e]
   match]]]
```

- Parts written directly are compared node by node. Symbols are compared by spelling and literals by type and value. The bindings of names are not considered.
- Floating-point zeros of opposite sign are different literals.
- `[a unquote]` binds one node as an `Expr`. `[_ unquote]` matches any node.
- `[xs splice]` binds zero or more nodes as an `[Expr List]`. There may be at most one in each list.
- A hole in a pattern contains only a variable or `_`.
- A `_` written directly in quoted code matches only the symbol `_`.

### 12.4 Writing Code as Text

`expr->string` converts an `Expr` to source text. The text is determined completely by the tree:

- The elements of a list are separated by one space, with no space inside the brackets.
- Symbols are written as spelled.
- Integers are written as by `int->string`, and floating-point numbers as by `float->string`.
- Strings are enclosed in double quotes. The double quote, backslash, newline and tab are written as escapes; other characters stand for themselves.
- `true`, `false` and `unit` are written as such.
- No newline is added.

Reading the text again yields the same tree. Comments and layout are not part of a tree and do not appear.

`expr->string` does not check that the tree is a valid program. That is the business of the compiler that reads it.

The following program writes a definition:

```due
[def constant-ast
 [fn [name: Expr value: Int -> Expr]
  [quote [def [name unquote] [value unquote]]]]]

[def main!
 [fn [=> Unit]
  [[quote answer] 42 constant-ast expr->string print!]
  ["\n" print!]]]
```

Its output is:

```text
[def answer 42]
```

The output may be saved in a file and compiled in the ordinary way. A code generator is thus an ordinary program, run before the compiler and not inside it.

### 12.5 Limits

An `Expr` is pure data. It carries no environment and no binding identity; only a function value does so.

An `Expr` cannot be executed by the program that holds it. Due has no `eval`, no macros and no compile-time execution under the control of the program.

A compiler may fold constants and perform similar optimizations, but may not change observable behaviour or perform effects during compilation.

---

## 13. A Complete Program

```due
[type Point [x: Float y: Float]]

[def distance-sq
 [fn [p1: Point p2: Point -> Float]
  [def dx [p1 :x p2 :x -.]]
  [def dy [p1 :y p2 :y -.]]
  [[dx dx *.] [dy dy *.] +.]]]

[def safe-div
 [fn [a: Int b: Int -> [Int Option]]
  [b
   [0 ~> none]
   [_ ~> [a b / some]]
   match]]]

[def process-numbers
 [fn [xs: [Int List] -> Int]
  [xs
   [fn [x: Int -> Int] [x 2 *]] map
   [fn [x: Int -> Bool] [x 5 >]] filter
   0 [fn +] fold]]]

[def double-ast
 [fn [e: Expr -> Expr]
  [quote [[e unquote] [e unquote] +]]]]

[def print-line!
 [fn [text: String => Unit]
  [text print!]
  ["\n" print!]]]

[def greet!
 [fn [name: String => Unit]
  ["Hello, " name str-concat print-line!]]]

[def show-quotient!
 [fn [a: Int b: Int => Unit]
  [[a b safe-div]
   [none ~> ["undefined" print-line!]]
   [[q some] ~> [q int->string print-line!]]
   match]]]

[def origin [x: 0.0 y: 0.0 Point]]
[def corner [x: 3.0 y: 4.0 Point]]
[def total [[1 2 3 4 list] process-numbers]]
[def my-code [[quote [10 20 *]] double-ast]]

[def main!
 [fn [=> Unit]
  [["Ken" "Dennis" list] [fn greet!] each!]
  [origin corner distance-sq float->string print-line!]
  [total int->string print-line!]
  [7 2 show-quotient!]
  [7 0 show-quotient!]
  [my-code expr->string print-line!]]]
```

Its output is:

```text
Hello, Ken
Hello, Dennis
25.0
14
3
undefined
[[10 20 *] [10 20 *] +]
```

---

## 14. Design Rules

1. The bracketed list is the only compound structure.
2. A declaration begins with its word; an action ends with its word or operator.
3. A named definition consists of a declaration word, a name and a content, in that order.
4. Types are defined, constructed and matched in one shape. Code is constructed and matched in one shape.
5. The operand stack is not visible to the program.
6. In an application, a function name is a call. `[fn f]` is a value.
7. There are no reader abbreviations, and no second spelling for an existing structure.
8. Function bodies and branches are sequences.
9. Effects are declared by `=>` and marked by `!` at the call.
10. `Int` and `Float` occupy 64 bits and mean the same thing everywhere.
11. There is no loop construct. All tail calls run in bounded stack space.
12. Code may be built, examined and written out as data, but not executed.
13. A new feature must be justified by a complete program that cannot reasonably be written without it.

---

## 15. Restrictions

The following are not provided in Version 0.9.

| Area | Not provided |
|---|---|
| Lexical | Unicode identifiers; further string escapes |
| Types | type aliases; constraints on type variables |
| Effects | distinct kinds of effect; effect polymorphism |
| Errors | concise propagation of `Result`; recovery from I/O failure |
| Collections | iteration over dictionaries |
| Code | parsing strings into `Expr`; making symbols from strings; extracting literal values |
| Storage | programmer control of ownership, lifetime or release |
| Parallelism | programmer control of scheduling |
| Modules | renaming; qualified names |

The mapping from an import path to a file is defined by the implementation.

---

## Appendix A. Syntax Summary

In this summary `[` and `]` stand for themselves. The symbols `+`, `*`, `?`, `|` and parentheses belong to the notation, and comments begin with a semicolon.

```text
Module    ::= Top+
Top       ::= Import | Export | TypeDef | Def

; Declarations
Import    ::= [ import [ Name+ ] String ]
Export    ::= [ export [ Name+ ] ]
TypeDef   ::= [ type TypeHead TypeBody ]
Def       ::= [ def Binder Expr ]
Fn        ::= [ fn Signature Sequence ]
            | [ fn Binder ]
Quote     ::= [ quote Code ]

; Actions
Match     ::= [ Expr Branch+ match ]
List      ::= [ Expr+ list ]
Dict      ::= [ (Expr Expr)+ dict ]
Record    ::= [ (FieldLabel Expr)+ TypeSym ]
Apply     ::= [ (Expr | Operator)* Operator ]
Operator  ::= ValueSym | EffectSym | FieldSym

; Expressions
Expr      ::= Literal | ValueSym
            | Fn | Quote
            | Match | List | Dict | Record | Apply
Sequence  ::= (Def | Expr)* Expr
Branch    ::= [ Pattern BranchArrow Sequence ]

; Names and types
Name      ::= ValueSym | EffectSym | TypeSym
Binder    ::= ValueSym | EffectSym
TypeHead  ::= TypeSym | [ TypeVar+ TypeSym ]
TypeBody  ::= [ (FieldLabel Type)+ ] | [ Variant+ ]
Variant   ::= ValueSym | [ Type+ ValueSym ]
Type      ::= TypeSym | TypeVar
            | [ Type+ TypeSym ]
            | [ Type* FunctionArrow Type ]
Signature ::= [ (ParamLabel Type)* FunctionArrow Type ]

; Arrows
FunctionArrow ::= -> | =>
BranchArrow   ::= ~>

; Code and patterns
Code      ::= Atom
            | [ Expr unquote ]
            | [ (Code | [ Expr splice ])+ ]
Pattern   ::= Literal | _ | Binder
            | [ Pattern+ ValueSym ]
            | [ (FieldLabel Pattern)+ TypeSym ]
            | [ quote CodePat ]
CodePat   ::= Atom
            | [ Hole unquote ]
            | [ (CodePat | [ Hole splice ])+ ]
Hole      ::= ValueSym | _
```

In `Code` and `CodePat`, an Atom may be any atom or reserved word except `quote`, `unquote` and `splice`. The latter two appear only as the last element of a hole.

In an application, whether a ValueSym is an operand or an operator is decided by its static type.
