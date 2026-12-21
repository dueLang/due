# A Tutorial on Due
## Version 0.7

> **How to read this tutorial**
>
> - The chapters start with the simplest programs and end with the most delicate parts of the language. Each chapter assumes the ones before it.
> - Each chapter is a separate module. Within a chapter, the listings build on each other and their names do not clash.
> - A line of the form `; [f 5] ⇒ 5` is a comment. It gives the value of `[f 5]` when it is evaluated after the module's definitions, as the acceptance experiments of the Specification do. In a module that uses a top-level splice, the value is the one in the run of the expanded module. These lines are comments, so every listing is still a valid program.
> - A listing marked **(alone)** is meant to be compiled or run by itself, because it ends in an error.
> - References such as (Rs8), (C13) or (EF3) point to the *Due Language Specification 0.7* (Part I and Part II). The tutorial adds no rules. Where the two disagree, the Specification wins.
> - **※** marks something that belongs to the Type and Effect Specification, which is not yet frozen as a whole (Part II of 0.7 gives the effect and exhaustiveness clauses drafted for merge). The tutorial uses only the type names the Specification itself uses: `Int`, `Bool`, `String`, `Unit`, `Syntax`, `[List T]`, `[Ref T]`, `[-> A B]`, `[=> A B]`.

---

## Chapter 1: Reading Due text

All Due program text is made of brackets, atoms and comments.

```
; A comment runs from a semicolon to the end of the line.
[def answer 42]          ; an integer (unbounded range)
[def neg -1]             ; negative integer
[def yes true]           ; a boolean: true or false
[def greeting "hello"]   ; a string
```

The reader turns text into Syntax values (Rd1–Rd6):

| Text | Reads as |
|---|---|
| `[` … `]` | a Form, whose elements are read in order |
| `42`, `-1`, `true`, `"hi"` | an integer, boolean or string atom |
| `_` | the Wild atom |
| `n:`, `f!:` | a Label holding the identifier `n` or `f!` |
| any other identifier text | an identifier |

Four rules govern reading:

1. **Keywords are fixed.** The texts `def fn match case quote template unquote splice ref` always read as keywords, whatever the program around them defines. Nothing else is a keyword.
2. **A token is one identifier.** `List.map`, `is-even`, `-`, `->`, `emit!` and `map!` are each one identifier. The dot in `List.map` does not mean a path. `!` is an ordinary character to the reader; its meaning comes later, from the naming and effect rules (Chapter 21).
3. **Numbers and malformed tokens are strict (Rd6).** `-1` is an integer, while `-` alone is an identifier. Tokens that begin with a digit or `-` followed by a digit but are not integers (such as `1_000`), misplaced colons (`a:b`, `x::`), full-width punctuation (`［`, `］`, `：`), unknown string escapes (`"\q"`) and raw newlines inside strings are all rejected at read time with **E-L1**.
4. **No Unicode normalisation.** Identifier texts are compared code point by code point.

The reader looks at the text and nothing else (A2). It does not know which names are defined. That is decided later, by resolution (Chapter 4).

---

## Chapter 2: Definitions and application

```
[def a 1]
[def b [+ a 2]]
[def c [* b b]]
; b ⇒ 3
; c ⇒ 9
```

`[def x e]` gives the name `x` to the value of `e`.

A Form whose head is not a keyword is an **application**. `[+ a 2]` applies the function `+` to `a` and `2`. Evaluation goes in this order: the head, then the arguments from left to right, then the call (Ev5).

`+`, `-`, `*`, `=`, `list`, `deref`, `resolve`, `trace`, and the higher-order functions `map`, `map!`, `fold`, `fold!`, `for_each!` come from the **Prelude**, which is the outermost scope. They are ordinary names, not part of the syntax.

`+`, `-` and `*` compute exact results on integers of unbounded range (§9.5). They never overflow and raise no run-time error.

`=` compares integers, booleans and strings by value:

```
; [= 1 1]      ⇒ true
; [= "a" "b"]  ⇒ false
```

Chapters 8, 13–14 and 16 show what `=` does on Syntax, on Refs and on BindingIds.

---

## Chapter 3: Functions

### 3.1 The form of `fn`

```
[def square [fn [n: Int] Int [* n n]]]
[def add    [fn [a: Int b: Int] Int [+ a b]]]
[def seven  [fn [] Int 7]]
; [square 7] ⇒ 49
; [add 2 3]  ⇒ 5
; [seven]    ⇒ 7
```

The form is `[fn [ℓ₁ T₁ ℓ₂ T₂ …] R body…]`:

- The parameter list alternates labels and types. The label `n:` makes `n` a parameter, and `Int` is its type ※.
- `R` is the return type ※.
- What follows is the **body**.

A function with no parameters has the empty list `[]` and is called as `[seven]`.

An `fn` writes no effect. Every function type is either **PURE**, written `[-> T₁ … Tₙ R]`, or **EFFECTFUL**, written `[=> T₁ … Tₙ R]` (FT1). A function's effect is determined from its body (EF1), and any binder that holds an effectful function shows it by ending in `!` (FT2, NM1). All functions in Chapters 3–20 are PURE; Chapter 21 covers effects in full.

### 3.2 Bodies

A body is a sequence of `def`s and expressions in any order. **Its last element must be an expression**, and its value is the value of the body (Ev8).

```
[def sum-sq [fn [a: Int b: Int] Int
  [def a2 [* a a]]
  [def b2 [* b b]]
  [+ a2 b2]]]
; [sum-sq 3 4] ⇒ 25
```

Breaking either rule is a static error:

```
[def bad1 [fn [] Int [def x 1]]]             ; (alone) E-B1: last element is not an expression
[def bad2 [fn [n: Int] Int [+ [def m n] 1]]] ; (alone) E-N5: def not at the top level of a body
```

A `def` may appear only as a direct element of a body or of a module. It cannot appear inside an argument or any other expression.

### 3.3 Closures

The value of an `fn` is a closure. It captures the environment in which it was evaluated. A call always starts from that environment, never from the caller's (Ev4).

```
[def adder [fn [n: Int] [-> Int Int] [fn [k: Int] Int [+ k n]]]]
[def a5 [adder 5]]
[def a7 [adder 7]]
; [a5 1] ⇒ 6
; [a7 1] ⇒ 8
```

`a5` and `a7` come from two different calls of `adder`, so each has its own `n`.

---

## Chapter 4: Scope

### 4.1 Where scopes come from

Only five kinds of structure set up a scope (§6.1):

| Structure | Names it binds |
|---|---|
| Prelude | the standard library names |
| Module | the names of its `def`s, one scope per segment (Chapter 18; a module without top-level splices has one segment) |
| `fn` | its parameters and the names of its body's top-level `def`s, all in **one** scope |
| `case` | its pattern variables and the names of its body's top-level `def`s, all in **one** scope |
| `template` | the fragment scope (Chapter 11) |

Nothing else sets up a scope. In particular, an `fn`'s parameters and its local `def`s share one scope. They are not two scopes, one inside the other.

### 4.2 All names of a scope are visible at once

Resolution makes two passes over each scope (Rs0). The first collects every binder, and the second resolves everything else. So **the order of definitions does not matter for reference**:

```
[def is-even [fn [n: Int] Bool [match n [case 0 true]  [case _ [is-odd  [- n 1]]]]]]
[def is-odd  [fn [n: Int] Bool [match n [case 0 false] [case _ [is-even [- n 1]]]]]]
; [is-even 10] ⇒ true
```

`is-even` mentions `is-odd` before `is-odd` is written. No `rec` is needed (C1). The same holds inside a body:

```
[def p [fn [k: Int] Int
  [def twice [fn [m: Int] Int [once [once m]]]]
  [def once  [fn [m: Int] Int [+ m k]]]
  [twice 0]]]
; [p 3] ⇒ 6
```

Order does matter for *reading* values (Chapter 5), and for the splice barrier (Chapter 18).

### 4.3 Shadowing and duplicates

An inner scope may reuse a name from an outer one:

```
[def n 1]
[def f [fn [n: Int] Int n]]         ; this n is the parameter
[def g [fn [k: Int] Int [+ k n]]]   ; this n is the module's n
[def h [fn [n: Int] Int
  [def inner [fn [n: Int] Int [* n 10]]]
  [inner [+ n 1]]]]
; [f 5] ⇒ 5
; [g 5] ⇒ 6
; [h 1] ⇒ 20
```

**One** scope may not bind the same name twice (E-N2):

```
[def a 1] [def a 2]                     ; (alone) E-N2
[def bad [fn [n: Int] Int [def n 0] n]] ; (alone) E-N2: parameter and local def share one scope
```

### 4.4 Names that cannot be found

A name that no enclosing scope binds is E-N1:

```
[def oops [+ undefined-thing 1]]   ; (alone) E-N1
```

A keyword can never be used as a name, either as a binder or as a reference (E-N3):

```
[def ref 1]            ; (alone) E-N3
[def k [+ fn 1]]       ; (alone) E-N3
```

### 4.5 A known limitation

Once a Prelude name has been shadowed, the original cannot be reached *by text* inside that scope (C9). Due 0.7 has no paths or qualified names.

```
[def weird [fn [+: Int] Int +]]    ; inside weird, + is the parameter
; [weird 3] ⇒ 3
```

Syntax made by `template` before the shadowing still refers to the original. Chapter 19 shows where this matters.

---

## Chapter 5: Order of evaluation and initialisation

### 5.1 The rule

The elements of a body or module are evaluated in the order they are written.
- When a scope is entered, a cell is made for each `def`, and each cell starts out `uninit`.
- The `def` fills its cell when it is evaluated (Ev1, Ev2).
- Reading a cell that is still `uninit` is an error. It never gives a valid value (Ev3).

In addition, every `def` at the **top level of a module** must have a PURE initialiser (EF3, Chapter 21).

### 5.2 What the compiler checks

The compiler works out which references an initialiser **reads directly** (Rs11). Mentioning a name inside an `fn` body is not a direct read, because the body has not run yet. The check is:

> **An initialiser may not directly read its own definition or any later definition in the same scope (E-N4).**

```
[def id [fn [n: Int] Int n]]
[def a [id b]]     ; (alone) E-N4: b is read directly, and b comes later
[def b 1]
```

```
[def q [fn [] Int
  [def u [+ v 1]]  ; (alone) E-N4: the same rule inside a body
  [def v 1]
  u]]
```

### 5.3 What only the run can find

Some reads are hidden behind a call, where the compiler cannot see them. The run catches them instead:

```
[def get [fn [] Int c]]
[def d [get]]      ; (alone) passes the check; at run time stops with uninitialized
[def c 1]
```

`Direct([get])` is `{get}`, and `get` is defined before `d`, so the static check passes. But the call reads `c` before `c` has been filled, so the run stops.

An implementation may never discard a read that could find `uninit`, even if its result is unused (§8, C30): for example, `[* 0 [deref ra]]` still reads `ra` and still stops with `uninitialized` if the cell is unfilled.

**Rule of thumb.** A definition may *mention* a later definition inside an `fn`. It may not *read* a later definition while it is itself being initialised.

---

## Chapter 6: Matching values

### 6.1 The form of `match`

```
[def classify [fn [n: Int] Int
  [match n
    [case 0 100]
    [case 1 200]
    [case _ 300]]]]
; [classify 0] ⇒ 100
; [classify 9] ⇒ 300
```

The branches are tried in order, and the first that matches is taken (Ev6).

### 6.2 Exhaustiveness and unreachable branches

In Due 0.7, **every `match` must be exhaustive at compile time** (EX1), and **no branch may be unreachable** (EX2):

- A `match` is exhaustive when either (a) some branch has an irrefutable pattern (a bare `_` or a pattern variable), or (b) the scrutinee has a **closed type** and the branches cover every constructor.
- The closed types are `Bool` (`true`/`false`), `Option`, `Result` and closed sum types ※.
- `Int`, `String`, `Syntax`, `BindingId`, `Ref` and function types are **not** closed, so matching on them always requires an irrefutable branch. Quotation patterns never count toward coverage.

```
[def partial   [match 3 [case 0 1]]]                         ; (alone) E-TX1: not exhaustive
[def bad-bool  [fn [b: Bool] Int [match b [case true 1]]]]   ; (alone) E-TX1: false not covered
[def redundant [fn [b: Bool] Int
  [match b [case true 1] [case false 0] [case _ 2]]]]        ; (alone) E-TX2: unreachable branch
```

Because EX1 is checked at compile time, no program that compiles ever raises `no-match` at run time (I22).

### 6.3 The pattern language

| Pattern | Matches | Binds |
|---|---|---|
| `_` | anything | nothing |
| `x` | anything | `x` to the value |
| `0`, `true`, `"s"` | the equal literal | nothing |
| `[quote q]`, `[template q]` | Syntax (Chapters 10, 12) | the variables in its holes |
| constructor patterns | ※ | ※ |

```
[def sq-of-sum [match [+ 1 2] [case k [* k k]]]]
; sq-of-sum ⇒ 9
```

### 6.4 Rules for patterns

- **`_` belongs to patterns only.** A bare `_` anywhere else is E-N6. For example, `[def w _]` **(alone)** is E-N6.
- **No duplicate pattern variables.** A pattern may not use the same variable twice (E-P1).
- **The case scope.** Each `case` sets up one scope. It holds the pattern variables and the names of the body's top-level `def`s, so `[case k [def k 0] k]` is E-N2.
- **Patterns cannot see their own variables.** The pattern is processed in the environment *outside* the case (Rs6). Chapter 12 shows why this matters.

---

## Chapter 7: Recursion and activations

Each time a scope is entered (a function call, a case branch, a module segment), **fresh cells** are allocated for all its binders (Ev1). This keeps recursive calls apart:

```
[def fact [fn [n: Int] Int
  [def m n]
  [match m
    [case 0 1]
    [case _ [* [fact [- m 1]] m]]]]]
; [fact 5] ⇒ 120
```

Look at `[* [fact [- m 1]] m]`. The recursive call runs *before* the final `m` is read. If all calls shared one cell for `m`, the innermost call would leave `0` in it, and the result would be `0`. Each call has its own `m`, so the result is `120` (C12, I12).

From here on, two terms are used:

- A **definition** is a binder in the source. Its identity is called β.
- An **activation** is one entry into a scope at run time. It gives each definition of that scope one cell.

One definition can have many activations. Chapter 13 builds on this distinction.

---

## Chapter 8: Syntax as data with `quote`

### 8.1 Quoting

Program structure can be handled as a value of type `Syntax` (A1):

```
[def s1 [quote [f 1]]]
[def s2 [quote [fn [n: Int] Int n]]]
[def s3 [quote x]]
```

Everything written inside a quote is **literal structure**, called the *skeleton*. It is not evaluated and **not resolved** (Rs7). So:

- `f` in `s1` need not be defined anywhere. A quote never reports E-N1.
- Keywords may appear anywhere as data: `[quote [a fn]]` is legal.
- `_` inside a quote is just the Wild value: `[quote [f _]]` is legal.
- Labels are data: `[quote n:]` is legal. Outside a quotation and outside a parameter list, a Label cannot be evaluated (E-S1).

### 8.2 The state of an identifier

Every identifier in Syntax is in one of three states:

| State | Where it comes from |
|---|---|
| `Unbound` | the reader, `quote`, `Sym` |
| `Keyword` | the reader, `quote`, `Sym`, for texts in K |
| `Bound β` | resolution only: `template` or `resolve` |

`quote` gives only the first two. A program has no way to *make* a Bound identifier by hand (I3).

### 8.3 Equality on Syntax

`=` on Syntax compares structure and identifier states. Spans and node IDs are ignored (A8).

```
; [= [quote [f 1]] [quote [f 1]]]  ⇒ true
; [= [quote f] [quote g]]          ⇒ false
; [= [quote [f _]] [quote [f _]]]  ⇒ true
; [= [quote fn] [Sym "fn"]]        ⇒ true
; [= [quote g] [Sym "g"]]          ⇒ true
```

`[Sym "t"]` builds an identifier by the reader's rule. So `[Sym "fn"]` is a Keyword, and `[Sym "g"]` is Unbound (§20).

### 8.4 Building Syntax never runs it

A quoted program is data. Building it, storing it or matching it runs nothing. Syntax becomes part of a program in **exactly one way**: a top-level splice inserts generated declarations into the module, and they are then compiled like written source (A10, Chapter 18). Nothing runs Syntax at run time.

---

## Chapter 9: Holes: `unquote` and `splice`

### 9.1 `unquote`

The parts of a quotation that vary are written as holes. `[unquote e]` evaluates `e` and inserts **one node** (Q4):

```
[def call-of [fn [h: Syntax a: Syntax] Syntax
  [quote [[unquote h] [unquote a]]]]]
; [= [call-of [quote g] [quote 1]] [quote [g 1]]] ⇒ true
```

The expression in a hole is ordinary code. It is resolved in the surrounding environment, and here it refers to the parameters `h` and `a`.

What is inserted depends on the type of `e`:

| Type of `e` | Inserted node |
|---|---|
| `Syntax` | the Syntax itself, unchanged, with every identifier keeping its state and binding |
| `Int`, `Bool`, `String` | a new literal node holding that value |
| anything else | type error ※ |

```
[def num 7]
; [= [quote [f [unquote num]]] [quote [f 7]]]          ⇒ true
; [= [quote [f [unquote "[+ 1 2]"]]] [quote [f "[+ 1 2]"]]] ⇒ true
```

The second line matters: **a string is never code** (C25). It is inserted as a string literal and is never read or parsed.

### 9.2 `splice`

`[splice e]` inserts **zero or more sibling nodes**. `e` must have type `[List Syntax]`, and its elements are inserted in order (Q5). The Prelude function `list` builds such lists:

```
[def args [list [quote 1] [quote 2]]]
[def none [list]]
; [= [quote [g [splice args]]] [quote [g 1 2]]] ⇒ true
; [= [quote [g [splice none]]] [quote [g]]]     ⇒ true
```

The syntax tells you how many nodes a hole produces: `unquote` gives one, `splice` gives any number. You never need to look up a type to know (A5).

### 9.3 Rules for holes

| Rule | Example | Result |
|---|---|---|
| unquote takes Syntax, Int, Bool or String | `[quote [f [unquote [fn [] Int 1]]]]` | type error ※ |
| splice takes exactly `[List Syntax]` | `[quote [f [splice [list 1 2]]]]` | type error ※; convert to Syntax first |
| a splice hole must be an element of a Form | `[quote [splice args]]` | E-Q4 |
| holes are evaluated left to right | — | Q6 |
| a hole outside a quotation | `[unquote x]` in a body | E-Q1 (the one exception is Chapter 18) |
| no quotation inside a quotation | — | E-Q2 (Q7) |

*Note.* To stay well clear of Q7, this tutorial never writes a quotation inside a hole of another quotation. If you need one, name the inner one with `def` first and put the name in the hole.

---

## Chapter 10: Matching Syntax with `quote` patterns

### 10.1 Skeleton and holes

In a pattern, a quotation is a shape to match against. The skeleton must be present in the value, and the holes capture what is there:

```
[def is-fn [fn [s: Syntax] Bool
  [match s
    [case [quote [fn [unquote ps] [unquote r] [splice b]]] true]
    [case _ false]]]]
; [is-fn [quote [fn [n: Int] Int n]]]  ⇒ true
; [is-fn [quote [fun [n: Int] Int n]]] ⇒ false
```

| In a pattern skeleton | Means |
|---|---|
| a directly written atom | that atom must be present (H1) |
| `[unquote x]` | binds `x : Syntax` to one element (H3) |
| `[unquote _]` | any one element, binding nothing |
| `[splice x]` | binds `x : [List Syntax]` to the elements between the prefix and the suffix (H4) |
| `_` | **the Wild value**, not a wildcard |

The last row is a common trap:

```
[def p [fn [s: Syntax] Int
  [match s
    [case [quote [f _]] 1]             ; matches only a literal Wild
    [case [quote [f [unquote _]]] 2]   ; matches any one argument
    [case _ 3]]]]                      ; this _ is the pattern wildcard
; [p [quote [f _]]] ⇒ 1
; [p [quote [f 1]]] ⇒ 2
; [p [quote [g 1]]] ⇒ 3
```

### 10.2 Using splice

```
[def to-vec [fn [s: Syntax] Syntax
  [match s
    [case [quote [call [splice xs]]] [quote [vec [splice xs]]]]
    [case _ s]]]]
; [= [to-vec [quote [call 1 2 3]]] [quote [vec 1 2 3]]] ⇒ true

[def last-arg [fn [s: Syntax] Syntax
  [match s
    [case [quote [call [unquote hd] [splice mid] [unquote z]]] z]
    [case _ s]]]]
; [= [last-arg [quote [call 1 2 3]]] [quote 3]] ⇒ true
```

Each level of a Form may contain **at most one** splice (E-Q3), so that the split is unique. Splices at different levels are allowed.

```
[case [quote [f [splice a] [splice b]]] a]      ; (alone, in an exhaustive match) E-Q3
[case [quote [f [unquote x] [unquote x]]] x]    ; (alone, in an exhaustive match) E-P1
```

The pattern `[quote [[splice xs]]]` matches any Form and binds all of its elements. Chapter 20 relies on it.

### 10.3 A quote pattern asks only for what it states

A quote pattern's identifiers are Unbound. Matching an Unbound identifier requires only equal text, whether the target is Unbound or Bound (S4, row one). So a quote pattern matches Syntax from any origin (C3):

```
[def g 0]
[def r [fn [s: Syntax] Int
  [match s
    [case [quote [g [unquote _]]] 1]
    [case [quote g] 2]
    [case _ 0]]]]
; [r [quote [g 1]]]    ⇒ 1
; [r [template [g 1]]] ⇒ 1     ; Bound target: still matches
; [r [Sym "g"]]        ⇒ 2
```

A Keyword in the pattern matches only the same Keyword. By I4, no identifier spelled `fn` can be anything but a Keyword.

**Matching is not equality** (C11). Matching asks whether the pattern's information is contained in the value. Equality asks for containment in both directions. Chapter 11 gives an example where the two differ.

---

## Chapter 11: `template`: code that knows its names

### 11.1 The one difference

`template` is written exactly like `quote`. It differs in one respect only: **its skeleton is resolved as code**, at the place where the template is written (A5, Rs8).

```
[def double [fn [n: Int] Int [* 2 n]]]
[def k 10]
[def mk-call [fn [a: Syntax] Syntax [template [double [unquote a]]]]]
[def t1 [template [+ k 1]]]
```

In `t1`, the identifier `+` is Bound to the Prelude's `+`, and `k` to the module's `k`. The value records *which definition* each name refers to, not which text happens to be visible somewhere else.

### 11.2 What resolution brings with it

Since the skeleton is resolved, the rules of Chapter 4 apply inside it:

| Fragment | `quote` | `template` |
|---|---|---|
| `[doubel 1]`, a misspelling | legal data | E-N1 (C4) |
| `[a fn]` | legal | E-N3 |
| `[f _]` | legal | E-N6 |
| `[double true]` | legal | legal: resolved, **not yet type-checked** |

The last row is no oversight. When a template is *built*, its fragment is only resolved. It is type-checked and checked for initialisation only if it later becomes program structure through a top-level splice. At that point it is checked in full (Rs8, G7).

### 11.3 Binders in a fragment are fresh every time

```
[def mk [fn [] Syntax [template [fn [y: Int] Int y]]]]
; [= [mk] [mk]] ⇒ false
; [= [quote [fn [y: Int] Int y]] [quote [fn [y: Int] Int y]]] ⇒ true
```

Each evaluation of a template gives every binder it introduces (here `y`) a **fresh** binding (Q3). So the two results of `[mk]` introduce different `y`s and are unequal (C6, I7). The two quotes are equal, because quotes carry no bindings at all.

A name that refers to an **existing** binding, by contrast, is the same every time:

```
[def x 10]
; [= [template x] [template x]] ⇒ true       ; C13
; [= [quote x] [template x]]    ⇒ false      ; Unbound vs Bound
; [match [template x] [case [quote x] true] [case _ false]] ⇒ true   ; C11
```

The last two lines show that matching is not equality:
- the quote pattern `x` asks only for the text, and a Bound `x` has it;
- equality also asks the reverse, and an Unbound `x` lacks the binding.

### 11.4 The fragment scope and its holes

A template sets up a fragment scope F for the binders written in its skeleton. Any `fn` or `case` inside the skeleton nests its own scope inside F as usual (§6.1). Two rules follow.

**Holes cannot see the fragment's binders.** A hole is ordinary code from the outside:

```
[def bad [template [fn [y: Int] Int [unquote y]]]]   ; (alone) E-N1, unless an outer y exists
```

The `y` in the hole is looked up outside the template. If there is an outer `y`, the hole uses it.

**A hole in a binder position binds nothing:**

```
[def mk-fn [fn [l: Syntax] Syntax
  [template [fn [[unquote l] Int] Int k]]]]
```

Whatever label `l` supplies, the body `k` still refers to the module's `k`. A body written as `y` would not become linked to a `y` supplied through `l`. That is a stated limitation of this version (§21).

---

## Chapter 12: Matching with `template` patterns

### 12.1 Matching by binding

A template pattern's skeleton is resolved once, at compile time, where the pattern is written. Its identifiers are Bound. A Bound identifier in a pattern matches only a target with **the same text and the same β** (S4, row three).

```
[def f [fn [n: Int] Int n]]
[def is-f [fn [s: Syntax] Bool
  [match s
    [case [template [f [unquote _]]] true]
    [case _ false]]]]
[def h [fn [f: Int] Syntax [template [f 1]]]]
```

| Expression | Result | Reason |
|---|---|---|
| `[is-f [template [f 1]]]` | `true` | the same `f` |
| `[is-f [h 0]]` | `false` | the same text, but this `f` is `h`'s parameter |
| `[is-f [quote [f 1]]]` | `false` | the target is Unbound and lacks β (C2) |

This is why template patterns exist. They tell apart names that *look* alike but *are* different, which a quote pattern cannot do.

The third row also shows that **read source is never matched by a template pattern**, because the reader produces only Unbound identifiers. Chapter 15 shows how to bind such source first.

### 12.2 The skeleton cannot be captured

A pattern is processed outside its own case scope (Rs6). So a pattern variable never affects the skeleton, even when it has the same name (C14):

```
[def g1 [fn [s: Syntax] Syntax
  [match s
    [case [template [f [unquote f]]] f]
    [case _ s]]]]
[def g2 [fn [s: Syntax] Syntax
  [match s
    [case [quote [f [unquote f]]] f]
    [case _ s]]]]
```

| Expression | Result |
|---|---|
| `[g1 [template [f 1]]]` | the Syntax `1`: the skeleton's `f` is the top-level `f` |
| `[g1 [quote [f 1]]]` | `[f 1]` unchanged: Unbound target, no match |
| `[g2 [quote [f 1]]]` | the Syntax `1` |
| `[g2 [template [f 1]]]` | the Syntax `1` |

In the body of each case, `f` is the pattern variable, which shadows the top-level `f`.

### 12.3 No binders written directly (WF-P2)

Every evaluation of a template gives its binders fresh stamps. So a binder written directly in a template *pattern* could never equal anything, and the pattern could never match. Due rejects such patterns at compile time (E-P2):

```
[case [template [fn [y: Int] Int y]] 1]              ; (alone, in an exhaustive match) E-P2: fn parameter
[case [template [def y 1]] 1]                        ; (alone, in an exhaustive match) E-P2: def name
[case [template [match [unquote e] [case w w]]] 1]   ; (alone, in an exhaustive match) E-P2: pattern variable inside
```

**The fix is always the same: put the binder position into a hole.**

```
[def mk [fn [] Syntax [template [fn [y: Int] Int y]]]]
[def body-of [fn [s: Syntax] Syntax
  [match s
    [case [template [fn [unquote ps] Int [unquote b]]] b]
    [case _ s]]]]
; [body-of [mk]] is the identifier y in mk's function body
```

---

## Chapter 13: The three identities

Everything so far comes down to one table (§2.4):

| Identity | Question | Made into a value by | Compared by |
|---|---|---|---|
| Structural | What structure is this? | `quote` | `=` on Syntax |
| Binding | Which definition does this name refer to? | `template` | `=` on Syntax, including β |
| Activation | Which cell does that definition have in this run? | `ref` | `=` on Ref |

**Principle: each identity is made into a value by exactly one form.** None can be reduced to another:

- `quote` forgets bindings, so `[quote x]` is the same everywhere.
- `template` keeps bindings but cannot see activations. The same definition gives the same β in every call.
- `ref` keeps the cell, and a cell says nothing about structure.

The second and third identities side by side:

```
[def mk-tx  [fn [n: Int] Syntax    [def x n] [template x]]]
[def mk-ref [fn [n: Int] [Ref Int] [def x n] [ref x]]]
; [= [mk-tx 1] [mk-tx 2]]   ⇒ true    ; one definition, so one β
; [= [mk-ref 1] [mk-ref 1]] ⇒ false   ; two activations, so two cells
```

The two templates are equal even with *different* arguments, because Syntax carries no activation (C13, §21). The two Refs are unequal even with the *same* argument, because each call allocated a new cell (C16).

Staging (Chapters 18–20) adds no identity. It consumes Syntax and keeps the structural and binding identities that Syntax carries.

---

## Chapter 14: `ref` and `deref`

### 14.1 Taking a Ref

`[ref x]` resolves `x` and gives, as a value of type `[Ref T]`, the cell that `x` denotes in the current activation (A9, Ev9). It **does not read** the cell, and it **does not allow writing** to it.

```
[def same [fn [] Bool [def x 1] [= [ref x] [ref x]]]]
; [same] ⇒ true                     ; one activation, one cell (I15)
```

`deref` is a Prelude function, not a keyword. It reads the cell:

```
[def mk-ref [fn [n: Int] [Ref Int] [def x n] [ref x]]]
; [deref [mk-ref 7]] ⇒ 7
; [= [deref [mk-ref 1]] [deref [mk-ref 1]]] ⇒ true
```

### 14.2 `ref` may look ahead and `deref` may not

`ref` reads nothing, so it may point at a later definition (C15). `deref` reads, so the rules of Chapter 5 apply to it:

```
[def ra2 [ref rb2]]      ; fine: Direct([ref rb2]) = ∅
[def rb2 1]
[def rc2 [deref ra2]]    ; fine: rb2 is filled by now
; rc2 ⇒ 1
```

```
[def ra [ref rb]]
[def rc [deref ra]]      ; (alone) passes the check; at run time: uninitialized
[def rb 1]
```

```
[def c2 [deref b2]]      ; (alone) E-N4: deref b2 reads b2 directly, and b2 comes later
[def b2 1]
```

Compare the second and third listings. In the second, the read is hidden behind `ra`, so only the run finds it. In the third, `deref b2` names `b2` directly, so the compiler finds it.

Even when the read value is multiplied by zero or otherwise unused, the read still happens (§8, C30):

```
[def ra3 [ref rb3]]
[def z [* 0 [deref ra3]]]   ; (alone) passes the check; at run time: uninitialized
[def rb3 1]
```

### 14.3 The form of `ref`

```
[def x 5]
```

| Expression | Result | Reason |
|---|---|---|
| `[ref 42]` | E-R1 | a literal has no cell |
| `[ref [+ 1 2]]` | E-R1 | a result has no definition |
| `[ref fn]` | E-N3 | a keyword is not a name |
| `[quote [ref x]]` | legal | `ref` is Keyword data |
| `[template [ref x]]` | legal | `x` resolves to the module's `x` |

### 14.4 Refs and Syntax are kept apart

```
[def g [fn [n: Int] Int n]]
```

- A Ref can never be part of Syntax. `[template [g [unquote [ref x]]]]` is a type error, because an unquote hole accepts only Syntax, Int, Bool or String (I14).
- A Ref can be matched only by `_` or a variable. The pattern language has no form for Ref (P6):

```
; [match [mk-ref 3] [case r [deref r]]] ⇒ 3
```

### 14.5 Write-once

Every cell is written at most once, either when its scope is entered or by its own `def` (I16). Due has **no assignment**, and `ref` does not supply one by the back door (C21).

---

## Chapter 15: `resolve`: binding read source

### 15.1 The problem

Source that comes from `quote` or `Sym` is Unbound, so template patterns never match it (Chapter 12). `resolve` binds it:

```
[resolve s env]   ; resolve s in the environment env describes, and in no other
```

### 15.2 The environment is explicit

`env` must be one Bound identifier, or a Form of Bound identifiers (Dy1). These are the **only** names visible during resolution. The Prelude and the module are not visible unless their names are passed in (Dy3).

The simplest way to write an environment is a template that does nothing but name things:

```
[def x 10]
[def env1 [template f]]          ; one name
[def env2 [template [+ x]]]      ; two names: a Form of Bound identifiers
```

`env2` looks like a call of `+`, but it is never evaluated. It is only a list of bindings.

Bound identifiers come only from resolution, so **a program can pass to `resolve` only bindings it can already name** (C18). Nothing from the surrounding code enters the environment unless it is passed in.

### 15.3 Binding source for template patterns

```
[def f [fn [n: Int] Int n]]
[def is-f [fn [s: Syntax] Bool
  [match s
    [case [template [f [unquote _]]] true]
    [case _ false]]]]
[def h-env [fn [f: Int] Syntax [template f]]]
```

| Expression | Result | Reason |
|---|---|---|
| `[is-f [quote [f 1]]]` | `false` | unresolved |
| `[is-f [resolve [quote [f 1]] [template f]]]` | `true` | `f` is now the top-level `f` (C17) |
| `[is-f [resolve [quote [f 1]] [h-env 0]]]` | `false` | the environment supplied the *parameter* `f` |
| `[is-f [resolve [template [f 1]] [h-env 0]]]` | `true` | already Bound, so left unchanged (Dy6) |

The second and third rows resolve the same text in different environments and get different bindings. The environment decides the binding, not the text.

### 15.4 Strictness: all or nothing

`resolve` either succeeds completely or fails. It never returns a partial result (Dy7).

```
[def e1  [template f]]
[def e2  [h-env 0]]
[def dup [template [[unquote e1] [unquote e2]]]]
[def kq  [Sym "quote"]]
[def s-q [quote [f [[unquote kq] a]]]]
```

| Expression | Result | Reason |
|---|---|---|
| `[resolve [quote [zz 1]] [template f]]` | `unresolved` | `zz` is not in the environment |
| `[resolve [quote [+ 1 2]] [template f]]` | `unresolved` | `+` was not passed in |
| `[resolve [quote [+ 1 2]] [template +]]` | succeeds | |
| `[resolve [quote [f fn]] [template f]]` | `unresolved` | keyword misused |
| `[resolve s-q [template f]]` | `unresolved` | a quotation inside s (Dy8) |
| `[resolve [quote [f 1]] [quote f]]` | `bad-env` | the environment is not Bound |
| `[resolve [quote [f 1]] dup]` | `bad-env` | one text, two different β (Dy2) |

`s-q` uses `Sym` to put the keyword `quote` into the data without writing a nested quotation. `dup` is built with a template, because quote cannot produce Bound identifiers.

### 15.5 Binders in the input are fresh every call

If `s` introduces binders, each call of `resolve` gives them fresh bindings (Dy5, C19), just as each evaluation of a template does:

```
[def src [quote [fn [y: Int] Int y]]]
; [= [resolve src [template f]] [resolve src [template f]]] ⇒ false
```

`src` uses no outside names, so any harmless binding will do as `env`. The empty Form `[quote []]` also satisfies Dy1, since it has no element that fails to be Bound.

### 15.6 What `resolve` does not do

It does not type-check, check initialisation or evaluate (Dy9). Its result is Syntax. That Syntax becomes program only through a top-level splice, where it is checked in full (Chapter 19).

---

## Chapter 16: Looking inside: `Syntax.binding` and `Sym`

These belong to the experimental interface (§20). They are not part of the language proper.

- `[Sym "t"]` builds an identifier by the reader's rules (Rd1–Rd6). Reading `"t"` must yield **exactly one** `Id` whose text is `t`; otherwise evaluation stops with **`bad-sym`** (and becomes E-G1 during compile-time evaluation). So every identifier made by `Sym` could have been written in source with the same text (I21, C29):

  | Expression | Result | Reason |
  |---|---|---|
  | `[Sym "ref"]` | Keyword `ref` | reads as one Id |
  | `[Sym "a b"]` | `bad-sym` | two tokens |
  | `[Sym ""]` | `bad-sym` | no token |
  | `[Sym "_"]`, `[Sym "x:"]`, `[Sym "1"]` | `bad-sym` | Wild, Label, Int — not an Id |
  | `[Sym "a;"]` | `bad-sym` | reads as `a`, not `a;` |

- `[Syntax.binding s]` returns `[Option BindingId]` for an Id or a Label. The only operation on `BindingId` is `=`.

They can show that a label and a reference are linked by binding:

```
[def f 0]
[def src [quote [fn [y: Int] Int y]]]
[def mk  [fn [] Syntax [template [fn [y: Int] Int y]]]]
[def linked [fn [s: Syntax] Bool
  [match s
    [case [template [fn [[unquote l] Int] Int [unquote b]]]
      [= [Syntax.binding l] [Syntax.binding b]]]
    [case _ false]]]]
; [linked [resolve src [template f]]] ⇒ true
; [linked [mk]]                      ⇒ true
```

*Note.* `[linked src]` is also `true`, but only vacuously: both sides are `None`, because `src` is unresolved. Apply such tests only to resolved input.

---

## Chapter 17: A worked example: a hygienic simplifier

This chapter puts the parts together in one pipeline: **parse with `quote`, bind with `resolve`, analyse with `template` patterns, build with `template`.**

### 17.1 The listing

The line numbers are for reference only and are not part of the program.

```
01  [def x 10]
02  [def simp [fn [s: Syntax] Syntax
03    [match s
04      [case [template [+ [unquote a] 0]] [simp a]]
05      [case [template [+ 0 [unquote b]]] [simp b]]
06      [case [template [+ [unquote a] [unquote b]]]
07        [template [+ [unquote [simp a]] [unquote [simp b]]]]]
08      [case _ s]]]]
09  [def env [template [+ x]]]
10  [def clean [fn [s: Syntax] Syntax [simp [resolve s env]]]]
11  [def tricky [fn [+: Int] Syntax [template [+ 1 0]]]]
```

### 17.2 Commentary

**Line 2.** `simp` mentions itself in its own body. That is allowed: the name is collected before the body is resolved (Rs0), and an `fn` body reads nothing at initialisation (Rs11).

**Lines 4–5.** These are template patterns. Their `+` is resolved once, at compile time, to the Prelude's `+`. They match only a `+` that *is* the Prelude's `+`, not one that merely has that spelling. The literal `0` in the skeleton is matched as an atom (H1).

**Line 6.** This is the general case. The variables `a` and `b` are distinct, as WF-P1 requires. Line 4 also uses an `a`, but each case has its own scope.

**Line 7.** The result is built with a template, so the new `+` is again the Prelude's `+`. The holes call `simp` recursively. They are ordinary code, resolved outside the fragment.

**Line 8.** Anything else, such as atoms, other calls or Unbound source, is returned unchanged. This also makes the `match` exhaustive (EX1).

**Line 9.** The environment for `resolve` names exactly two bindings: `+` and the module's `x`. Nothing else can appear in source cleaned by line 10.

**Line 11.** `tricky` shadows `+` with an integer parameter. Its template `[+ 1 0]` refers to *that* `+`. The fragment has not been type-checked, so this is legal.

### 17.3 Results

| Expression | Result | Why |
|---|---|---|
| `[= [simp [template [+ 5 0]]] [quote 5]]` | `true` | line 4 |
| `[= [simp [template [+ [+ 0 x] 0]]] [template x]]` | `true` | lines 4, 5, and C13 |
| `[= [simp [template [+ [+ x 0] [+ 0 x]]]] [template [+ x x]]]` | `true` | line 6, then lines 4 and 5 |
| `[simp [quote [+ 5 0]]]` | unchanged | Unbound target (C2) |
| `[simp [tricky 0]]` | unchanged | its `+` is not the Prelude's |
| `[= [clean [quote [+ [+ x 0] 0]]] [template x]]` | `true` | resolved, then simplified |
| `[clean [quote [+ y 0]]]` | `unresolved` | `y` is not in `env` |

The fifth row is the point of the exercise. A simplifier written with quote patterns would rewrite `tricky`'s `[+ 1 0]` to `1` and change the meaning, because that `+` is not addition. A simplifier written with template patterns cannot make that mistake. This is what Due means by a *foundation* for hygiene.

---

## Chapter 18: Generating declarations

### 18.1 A first generator

```
[def make-const [fn [name: Syntax n: Int] [List Syntax]
  [list [template [def [unquote name] [unquote n]]]]]]
[splice [make-const [quote ten] 10]]
[def eleven [+ ten 1]]
; eleven ⇒ 11
```

There are three new things here:

- **`make-const` is an ordinary PURE function.** It returns `[List Syntax]`, and nothing else marks it as a generator (C22).
- **`[splice e]` written directly in a module is a top-level splice.** This is the one place outside a quotation where a hole may appear (§10.1).
- **The compiler evaluates `e` at compile time, puts the resulting declarations in place of the splice, and compiles the result as if you had written it** (A10).

After expansion, the module reads:

```
[def make-const …]
[def ten 10]
[def eleven [+ ten 1]]
```

The name `ten` came from `quote`, so it was Unbound. Being a new binder, it received a fresh binding when it was inserted (G6). `[unquote n]`, with `n : Int`, built the literal `10` (Chapter 9).

### 18.2 What a generator may return

The value of `e` must be a list, possibly empty, of **`def`s** (G5). One splice may produce several:

```
[def two-consts [fn [] [List Syntax]
  [list [quote [def lo 0]] [quote [def hi 9]]]]]
[splice [two-consts]]
; [+ lo hi] ⇒ 9
```

| Top-level splice | Result |
|---|---|
| `[splice [list]]` | legal; inserts nothing |
| `[splice [list [template 1]]]` | (alone) E-G2: not a `def` |
| `[splice [list [quote [ref x]]]]` | (alone) E-G2: not a `def` |
| `[splice [list 1 2]]` | (alone) type error ※: not `[List Syntax]` |

A splice may appear only directly in a module. Inside a function body it is still E-Q1:

```
[def xs0 [list [quote a]]]
[def t2 [fn [] Int [splice xs0]]]     ; (alone) E-Q1
```

Due generates declarations, never expressions (Chapter 22).

Since every output element is a `def`, and a splice inside a `def` is E-Q1, **generated code can never trigger more generation**. The number of expansion steps is exactly the number of top-level splices you wrote (C24, I18).

### 18.3 Strings stay strings

```
[def gen-str [fn [] [List Syntax]
  [list [template [def code-str [unquote "[+ 1 2]"]]]]]]
[splice [gen-str]]
; code-str ⇒ "[+ 1 2]"
```

`code-str` is the string, not `3`. Code is structure, not text (C25).

### 18.4 What happens at compile time

The compiler expands top-level splices one at a time, top to bottom (G1–G4). For each splice it does three things:

1. **Compile the prefix (G2).** The prefix is everything above the splice, including declarations generated by earlier splices. It is resolved, checked for initialisation, and type- and effect-checked (including EF3: every top-level `def` must be PURE). **If the prefix has any static error, compilation stops there, and the splice expression is not evaluated.**
2. **Check and run the splice expression (G3–G4).** `e` must have type `[List Syntax]` and must be PURE (an effectful `e` is **E-G5**). The compiler builds a fresh compile-time activation of the prefix, runs all its `def`s in order, and then evaluates `e`. When the value is obtained, the activation is thrown away.
3. **Insert the result (G5–G6).** The output takes the place of the splice.

When every splice has been expanded, the whole module is compiled once more, as ordinary source (G7). That expanded module is the program that runs.

This has four consequences you should know:

- **A generator can use everything above it,** including declarations generated by earlier splices:

  ```
  [def gen-twelve [fn [] [List Syntax]
    [list [template [def twelve [+ eleven 1]]]]]]
  [splice [gen-twelve]]
  ; twelve ⇒ 12
  ```

- **A run-time error during step 2 stops compilation with E-G1.** This applies to any `def` in the prefix as well as to the generator:

  ```
  [def bad-gen [fn [] [List Syntax]
    [list [template [def out [unquote [resolve [quote [zz 1]] [template +]]]]]]]]
  [splice [bad-gen]]     ; (alone) E-G1: unresolved at compile time
  ```

  So adding a splice to a module can turn a run-time error in the prefix into a compile-time error.

- **No effects happen at compile time (C32).** Both the prefix's top-level `def`s (EF3) and the splice expression (G3) are PURE. Compile-time evaluation can emit only `trace` records, which are compiler diagnostics and do not become part of the run-time program's observable result (§8).

- **The prefix runs at compile time and again in the real run.** There is no assignment and no effect, so no program can tell. Only the time taken differs.

### 18.5 The splice barrier

The top-level splices of a module divide it into **segments**. A declaration sees its own segment and the segments above it, and **nothing below the next splice** (Rs12, C27):

```
[def no-decls [fn [] [List Syntax] [list]]]
[def early [fn [] Int late]]   ; (alone) E-N1: late is beyond the barrier
[splice [no-decls]]
[def late 1]
```

Without the splice this would be legal (Chapter 4). The barrier exists because the splice expression runs after the code above it is compiled and before the code below it exists. So nothing above a splice can depend on anything below it.

Within one segment, everything you know still holds: forward references, mutual recursion, two-pass scopes.

**Layout rule of thumb.**
1. Put generators and everything they need at the top.
2. Then put the splices.
3. Then put the code that uses the generated names.

### 18.6 One module, one set of names

Segments nest, but **no name may be declared in two segments** of one module (E-N2). Segments cannot shadow each other:

```
[def make-const [fn [name: Syntax n: Int] [List Syntax]
  [list [template [def [unquote name] [unquote n]]]]]]
[splice [make-const [quote dupname] 1]]
[def dupname 2]                         ; (alone) E-N2
```

Generated names are visible, by text, to their own segment and to every segment below (C28).

---

## Chapter 19: Names across insertion

### 19.1 Two kinds of name in the output

A generated declaration may contain two kinds of identifier, and they behave differently when inserted (C23):

| Identifier in the output | Comes from | When inserted |
|---|---|---|
| Unbound | `quote`, `Sym` | resolved **where it lands**, as if written there |
| Bound | `template`, `resolve` | **keeps its binding**, wherever it lands |

This is the quote/template distinction of Chapters 10–12, carried through insertion:

```
[def base 100]
[def base-t [template base]]
[def base-q [quote base]]
[def gen-t [fn [] [List Syntax]
  [list [template [def shadow-t [fn [base: Int] Int [unquote base-t]]]]]]]
[def gen-q [fn [] [List Syntax]
  [list [template [def shadow-q [fn [base: Int] Int [unquote base-q]]]]]]]
[splice [gen-t]]
[splice [gen-q]]
; [shadow-t 1] ⇒ 100
; [shadow-q 1] ⇒ 1
```

In both generated functions, a parameter `base` shadows the module's `base`:

- In `shadow-t`, the body is the Bound `base` from `base-t`. It still means the module's `base`, even though the parameter shadows the text.
- In `shadow-q`, the body is an Unbound `base`. It is resolved where it lands, and there it finds the parameter.

**Rule of thumb.** Use `template` for names that must mean one specific definition. Use `quote` for names that should mean whatever they mean at the landing site.

### 19.2 A generator cannot leak its locals

```
[def leak [fn [k: Int] [List Syntax] [list [template [def leaked k]]]]]
[splice [leak 1]]      ; (alone) E-G3
```

Inside the template, `k` is resolved to `leak`'s parameter. That binding exists only inside calls of `leak`. At the module level where the declaration lands, there is no such binding, so the output is *open*, and Due rejects it (Rs13, C26).

The check asks only one question: **is the binding this identifier carries visible where it lands?**
- References to the Prelude or to earlier declarations pass.
- References to a generator's parameters or locals fail.
- Text plays no part in the check.

To use the *value* of a local, insert the value:

```
[def no-leak [fn [k: Int] [List Syntax] [list [template [def kept [unquote k]]]]]]
[splice [no-leak 1]]
; kept ⇒ 1
```

A generator never passes its own activation into the program, either as a Ref (Chapter 14) or as a binding to its locals (I17).

### 19.3 Fresh binders inside generated code

Binders written inside a template are fresh for each evaluation (Chapter 11). When the output is inserted, they keep their bindings, and the references to them in the same fragment are linked to them:

```
[def make-scaler [fn [name: Syntax factor: Int] [List Syntax]
  [list [template [def [unquote name] [fn [k: Int] Int [* k [unquote factor]]]]]]]]
[splice [make-scaler [quote triple] 3]]
; [triple 5] ⇒ 15
```

The `k` in the generated function is a fresh binder, and its body `k` refers to it. This output passes 19.2's check, because the generated function's own scope supplies that binding where it lands.

### 19.4 From read source to program

The result of `resolve` can be spliced in like any other Syntax:

```
[def src [quote [def r1 [+ 1 2]]]]
[splice [list [resolve src [template +]]]]
; r1 ⇒ 3
```

`[splice [list src]]` would also be legal: every name in `src` is Unbound and would be resolved where it lands. What `resolve` adds is **control**. The source may use only the names you passed. Anything else makes `resolve` fail with `unresolved`, and since this happens at compile time, compilation stops with E-G1.

### 19.5 Supplying new names and unique binders (E-G4)

Every binding β in a compiled program may have **at most one** binder occurrence (I20). At insertion, G6 enforces this by rejecting any Bound binder whose β already belongs to another binder in the Prelude, in the module so far, or elsewhere in the same splice output (**E-G4**):

- **Supply new declaration names with `quote` (or `Sym`), never `template`.** `[splice [make-const [template +] 1]]` **(alone)** is **E-G4**, because `[template +]` already carries the β of the Prelude's `+`.
- **Do not insert the same evaluated template fragment twice.** Each call to a function that evaluates a `template` allocates fresh binder stamps (Q3), whereas storing one fragment in a `def` and splicing it twice reuses the same stamp:

```
[def frag [template [fn [k: Int] Int k]]]
[def twice-frag [fn [] [List Syntax]
  [list [template [def id1 [unquote frag]]]
        [template [def id2 [unquote frag]]]]]]
[splice [twice-frag]]    ; (alone) E-G4: both copies carry the same k
```

To insert two copies, wrap the template in a function `[def mk-id [fn [] Syntax [template [fn [k: Int] Int k]]]]` and call `[mk-id]` twice so each copy gets a fresh `k`.

---

## Chapter 20: A worked example: tables and families

This chapter generates a table of constants from data, and then a family of functions from those constants.

### 20.1 The listing

```
01  [def elements [fn [s: Syntax] [List Syntax]
02    [match s
03      [case [quote [[splice xs]]] xs]
04      [case _ [list]]]]]
05  [def const-defs [fn [rows: Syntax] Syntax
06    [match rows
07      [case [quote []] [quote []]]
08      [case [quote [[[unquote name] [unquote v]] [splice rest]]]
09        [def done [const-defs [quote [[splice rest]]]]]
10        [match done
11          [case [quote [[splice ds]]]
12            [quote [[def [unquote name] [unquote v]] [splice ds]]]]
13          [case _ done]]]
14      [case _ [quote [bad-row]]]]]]
15  [def make-scaler [fn [name: Syntax factor: Int] Syntax
16    [template [def [unquote name] [fn [k: Int] Int [* k [unquote factor]]]]]]]
17  [def sizes [quote [[kib 1024] [mib [* 1024 kib]] [gib [* 1024 mib]]]]]
18  [splice [elements [const-defs sizes]]]
19  [splice [list [make-scaler [quote to-kib] kib]
20                [make-scaler [quote to-mib] mib]]]
21  [def total [+ [to-mib 3] [to-kib 5]]]
```

After expansion, lines 18–20 have become:

```
[def kib 1024]
[def mib [* 1024 kib]]
[def gib [* 1024 mib]]
[def to-kib [fn [k: Int] Int [* k 1024]]]
[def to-mib [fn [k: Int] Int [* k 1048576]]]
```

### 20.2 Commentary

**Lines 1–4.** `elements` converts a Syntax Form into the `[List Syntax]` that a top-level splice requires. The pattern `[quote [[splice xs]]]` matches any Form (Chapter 10), and `[case _ [list]]` makes the `match` exhaustive (EX1).

**Lines 5–14.** `const-defs` walks the rows:
- Line 7 handles the empty table.
- Line 8 takes the first row apart and binds the rest. Each level has one splice (WF-P3).
- Line 9 rebuilds the rest as a Form and recurses.
- Lines 10–13 put the new `def` in front of the declarations already made, with a fallback branch for EX1.
- Line 14 handles any malformed row by returning `[quote [bad-row]]`, which is not a `def` and will be caught by G5 (`E-G2`) when spliced.

Everything in `const-defs` is built with `quote`, so every name in the output is Unbound and will be resolved where it lands (Chapter 19).

**Line 17.** The table is data. The values need not be literals: `[* 1024 kib]` is Syntax that will become an initialiser.

**Line 18.** The first splice. Its output forms the start of segment 1. There `kib`, `mib` and `gib` are fresh names, and `*`, `kib` and `mib` inside the initialisers are resolved where they land. Initialisation order is the row order, so `mib` reads `kib` after `kib` is filled (Chapter 5).

**Lines 19–20.** The second splice. Its prefix includes segment 1, so the expression can use `kib` and `mib` **as values computed at compile time**. `[unquote factor]` turns each one into a literal. `make-scaler` uses `template`, so `*` is pinned to the Prelude's, and each `k` is a fresh binder (Chapter 19).

**Line 21.** It sits below both splices and sees every generated name.

### 20.3 Results

| Expression | Result |
|---|---|
| `kib` | `1024` |
| `gib` | `1073741824` |
| `[to-kib 5]` | `5120` |
| `total` | `3150848` |
| `[= mib [to-mib 1]]` | `true` |

| Change | Result | Why |
|---|---|---|
| a row `[tib]` with no value | E-G2 | `const-defs` returns `[quote [bad-row]]`, which is not a `def` (G5) |
| a row `[make-scaler 1]` | E-N2 | that name is already declared in segment 0 |
| a row `[big [* 2 nothing]]` | E-N1 | the initialiser lands where `nothing` is not defined |
| `[def early [to-kib 1]]` written above line 18 | E-N1 | the splice barrier |

---

## Chapter 21: Effects, `!`, higher-order functions and `trace`

Due 0.7 makes every effectful call visible in the source. Throughout this chapter, assume a Test-platform effect primitive `emit! : [=> Int Int]`, which records its argument and returns it.

### 21.1 Pure vs effectful functions and the `!` rule

Every function type carries its effect (FT1):
- `[-> T₁ … Tₙ R]` is **PURE**.
- `[=> T₁ … Tₙ R]` is **EFFECTFUL**.

An expression is **EFFECTFUL** when it contains, in a counted position, a call whose head has a `[=> …]` type (EF1). The body of any `fn` (including when the expression itself is an `fn`) is **not counted**, because evaluating an `fn` only builds a closure (Ev4); nor is the skeleton of any quotation. An `fn` has type `[=> …]` if its body is EFFECTFUL, and `[-> …]` otherwise.

Any **binder** (`def` name, parameter label, pattern variable, or constructor field ※) whose type is `[=> …]` **must end in `!`**, and no other binder may end in `!` (NM1, **E-TE1**):

```
[def bad [fn [n: Int] Int [emit! n]]]                 ; (alone) E-TE1: effectful fn needs !
[def ok! [fn [n: Int] Int [emit! n]]]                 ; legal
[def run! [fn [] Int [def v [emit! 1]] v]]            ; legal: v has type Int, not [=> …]
[def run2! [fn [] Int [def v! [emit! 1]] v!]]         ; (alone) E-TE1: v! is Int, not a function
```

Notice `run!`: data returned by an effectful call takes **no** `!`. Only binders of `[=> …]` type end in `!`.

### 21.2 Every effectful call is visible at its head (EF2)

The head of an application whose type is `[=> …]` must be an **identifier ending in `!`** (EF2, **E-TE2**). You cannot call an effectful function directly from an arbitrary expression:

```
[def get  [fn [] [=> Int Int] emit!]]                 ; legal and PURE: returns emit! without calling it
[def use! [fn [] Int [[get] 1]]]                      ; (alone) E-TE2: call head [get] is not an identifier ending in !
[def use2! [fn [] Int [def e! [get]] [e! 1]]]         ; legal: bind to e!, then call e!
```

Because of NM1 and EF2, in any program that compiles, an application is effectful **if and only if** its head is an identifier ending in `!`. You can tell at a glance where effects happen.

### 21.3 Module initialisation is PURE (EF3)

The expression of every `def` at the **top level of a module** (written or generated) must be PURE (**E-TE3**). Local `def`s inside an `fn` body or a `case` branch are unaffected (they count toward their enclosing `fn`'s effect):

```
[def x [emit! 1]]                                     ; (alone) E-TE3: top-level def is EFFECTFUL
[def main! [fn [] Int [emit! 1]]]                     ; legal: expression is an fn, so PURE (EF1)
```

Together with G2 (stop on prefix error) and G3 (top-level splice expression must be PURE, **E-G5**), EF3 ensures that compile-time evaluation never performs an effect (C32):

```
[splice [list [template [def z [unquote [emit! 1]]]]]] ; (alone) E-G5: splice expression is EFFECTFUL
[splice [list [quote [def y [emit! 1]]]]]              ; (alone) E-TE3 (at G7): inserted top-level def is EFFECTFUL
```

Effects enter a program only when the Platform calls an effectful function such as `main!`. The **Effect Requirements** of an expanded module are simply the set of effect primitives whose β appears anywhere in it, including unreachable code (ER1).

### 21.4 Passing a pure function where an effectful one is expected (CP1)

A PURE function `[-> T₁ … Tₙ R]` is accepted where a **slot** expects `[=> T₁ … Tₙ R]`, and the slot keeps the effectful type (CP1). The three slots are:
1. an argument for a parameter;
2. the return expression of an `fn` checked against `R`;
3. the value of a `def` whose name ends in `!` (if the value is pure, the compiler may emit hint **H-E1**, which is never an error; NM2).

```
[def apply! [fn [f!: [=> Int Int] n: Int] Int [f! n]]]
[def inc    [fn [n: Int] Int [+ n 1]]]
[def r!     [fn [] Int [apply! inc 1]]]               ; legal (CP1): calling r! yields 2
```

Three rules keep CP1 simple and prevent it from turning into general subtyping:

- **Tail positions (CP1′).** A slot's expected type passes into the tail of each branch of a `match`:
  ```
  [def pick [fn [b: Bool] [=> Int Int]
    [match b [case true emit!] [case false inc]]]]    ; legal (CP1 slot (b), CP1′); pick is PURE
  ```
  Outside a slot, the branches of a `match` must have the exact same type; no merging is done.
- **List elements (CP1″).** In `[list e…]`, if every element has type `[-> X]` or `[=> X]` and at least one is effectful, the element type is `[=> X]`. This is the only rule that merges types.
- **Never the reverse, and never inside type constructors (CP2).** You cannot pass `[=> Int Int]` where `[-> Int Int]` is expected, nor `[List [-> A B]]` where `[List [=> A B]]` is expected.

Calling through a `[=> …]` type is always treated as EFFECTFUL at the call site, even if it holds a pure function at run time (CP3).

### 21.5 Higher-order functions and `trace`

The v1 Prelude provides separate pure and effectful variants (HO1):

| Pure | Effectful |
|---|---|
| `map : [-> [-> A B] [List A] [List B]]` | `map! : [=> [=> A B] [List A] [List B]]` |
| `fold : [-> [-> S A S] S [List A] S]` | `fold! : [=> [=> S A S] S [List A] S]` |
| — | `for_each! : [=> [=> A Unit] [List A] Unit]` (`Unit` ※) |

All of them apply their function argument from left to right and keep the input order (HO2). `map!`, `fold!` and `for_each!` complete each call before starting the next. If you pass a pure function to `map!` or `fold!`, the compiler may emit hint **H-E2** suggesting the pure variant (HO4).

`trace : T → T` appends a diagnostic trace record carrying its argument to the observable result and returns the argument unchanged (§9.6).
- **`trace` is PURE**, not an effect, and does not appear in Effect Requirements (ER1).
- An implementation may evaluate `map` (or any PURE computation) in parallel, provided it preserves the observable result (§8, HO3): the same value, the same first error, and the same `trace` records in sequential order:

```
[def tr [map [fn [n: Int] Int [trace n]] [list 1 2 3]]]
; tr ⇒ [list 1 2 3], with trace records 1, 2, 3 in that order
```

---

## Chapter 22: What Due 0.7 cannot do

Writers, and LLMs in particular, should not assume any of the following:

| Absent | Consequence |
|---|---|
| run-time eval | Syntax becomes program only through a top-level splice, at compile time |
| generation in expression position | a splice outside a quotation is legal only directly in a module |
| compile-time effects | generators (G3) and top-level module `def`s (EF3) must be PURE |
| macros or user-defined syntax | there is no expansion at use sites; `template` is not a macro system (§21) |
| generators that generate generators | that would need nested quotation |
| generation across modules | one module only |
| assignment | cells are written once (I16) |
| nested quotation | E-Q2, and `unresolved` inside `resolve` (Dy8) |
| modules, imports, paths | `List.map` is one name |
| α-equivalence in matching | two functions that differ only in binder names never match each other's template patterns |
| linked binder holes | a binder supplied through a hole does not bind references in the fragment |
| effect polymorphism (v1) | pure and effectful higher-order functions are separate names (`map`/`map!`, `fold`/`fold!`) |
| list operations beyond v1 Prelude | only `list`, `map`/`map!`, `fold`/`fold!` and `for_each!` are specified; for Syntax lists, use the Syntax-Form method of Chapter 20 |
| a complete frozen type system | Part I of 0.7 is frozen; Part II is draft for merge, and remaining type rules are ※ |

---

## Appendix A: Rules for writers

1. Use brackets only. A non-keyword at the head of a Form makes an application.
2. Write `fn` as `[fn [name: Type …] ReturnType body…]`. Use `[]` for no parameters. Do not write an effect on `fn`.
3. End every body with an expression. Put `def` only directly inside a body or a module.
4. Never use the nine keywords as names.
5. Never bind a name twice in one scope. Parameters and local `def`s share one scope, and so do pattern variables and case-local `def`s.
6. Refer to definitions in any order, but read them only after they are initialised. Inside an `fn`, a later name is safe. As a direct read, it is E-N4.
7. Make every `match` exhaustive (E-TX1), and write no unreachable branch (E-TX2). Matching on `Int`, `String`, `Syntax`, `BindingId`, `Ref` or function types always needs an irrefutable branch (`_` or a variable).
8. In patterns, `_` is the wildcard. Inside a quotation skeleton, `_` is the Wild value, and `[unquote _]` matches any one element.
9. Use `quote` for structure from any origin. Use `template` when names must refer to specific definitions.
10. Never write binders directly in a template pattern. Use holes for them.
11. Expect read source to match a template pattern only after it has gone through `resolve`.
12. Pass `resolve` every name it needs, `+` included. Its results are all or nothing.
13. Use `ref` to tell activations apart and `deref` to read a Ref. `deref` counts as a read, and `ref` does not.
14. `unquote` accepts Syntax, Int, Bool or String, and nothing else. In particular, never put a Ref into Syntax. A string is inserted as a string, never as code.
15. Do not nest quotations. Name the inner one with `def` and pass the name.
16. Generate only with `[splice e]` directly in a module. `e` must be PURE (E-G5) and have type `[List Syntax]`, and every element must be a `def` (E-G2).
17. Put generators and what they need above the splice, and code that uses generated names below it. Nothing can see across a later splice.
18. Never declare one name in two segments of a module.
19. Supply the names of generated declarations with `quote` (or `Sym`), never `template`, and do not splice the same evaluated template fragment twice (E-G4).
20. Insert *values* of a generator's locals with `unquote`. A reference to the local itself is E-G3.
21. Remember that the prefix runs at compile time. Any run-time error there is E-G1.
22. End every binder of `[=> …]` type with `!`, and no other binder (E-TE1). Call effectful functions only through an identifier ending in `!` (E-TE2).
23. Keep every top-level module `def` PURE (E-TE3). Defining an effectful `fn` at top level is legal because `fn` only builds a closure.

---

## Appendix B: Errors and hints at a glance

| Code | Typical cause | Usual fix |
|---|---|---|
| E-L1 | unreadable token, bad escape, full-width bracket/colon | fix the token or escape (Rd6) |
| E-S1 | malformed form; a stray Label | check the form against Chapter 3 |
| E-B1 | body ends with a `def` | add a final expression |
| E-N1 | unknown name, also inside a template, in generated output, or beyond a splice barrier | define it, move it above the splice, or use `quote` if it is data |
| E-N2 | the same name twice in one scope or in two segments | rename |
| E-N3 | keyword used as a name, or as data inside a template | rename, or use `quote` / `Sym` |
| E-N4 | initialiser reads itself or a later def | reorder, or delay the read inside an `fn` |
| E-N5 | `def` nested in an expression | move it to the top level of a body or module |
| E-N6 | `_` outside patterns | use a name or a literal |
| E-R1 | `ref` of a non-identifier | `def` the value first, then take `ref` of its name |
| E-Q1 | hole outside a quotation, other than a top-level splice | move the splice to the module level, or into a quotation |
| E-Q2 | nested quotation | name the inner one first |
| E-Q3 | two splices on one level of a pattern | split the pattern |
| E-Q4 | a splice hole that is not an element of a Form | wrap it: `[quote [g [splice xs]]]` |
| E-P1 | the same pattern variable twice | use distinct names, then compare with `=` |
| E-P2 | binder written in a template pattern | put it in a hole |
| E-G1 | a run-time error during compile-time evaluation | fix the generator or the prefix; the message names the original error |
| E-G2 | generator output element is not a `def` | return only `def`s |
| E-G3 | generated code refers to a generator's local | insert the value with `unquote` |
| E-G4 | generated binder reuses an existing β (from `template`, or same fragment inserted twice) | supply new names with `quote`; wrap templates in a function to get fresh stamps |
| E-G5 | top-level splice expression is not PURE | remove effectful calls from the generator |
| E-TE1 | naming violation: `[=> …]` binder without `!`, or non-`[=> …]` binder with `!` | add or remove `!` |
| E-TE2 | effectful call whose head is not an identifier ending in `!` | bind the callee with `[def f! …]` first, then call `[f! …]` |
| E-TE3 | top-level module `def` whose expression is not PURE | move the effectful call inside an `fn` |
| E-TX1 | `match` is not exhaustive | cover all constructors or add `[case _ …]` |
| E-TX2 | unreachable `match` branch | remove the redundant branch |
| H-E1 (hint) | a `def` ending in `!` holds a PURE function | drop `!` unless an `[=> …]` type is intentional |
| H-E2 (hint) | `map!` or `fold!` given a PURE function | use `map` or `fold` |
| `uninitialized` | read of an unfilled cell at run time | reorder definitions |
| `no-match` | defensive stop only; unreachable in programs that pass EX1 | — |
| `bad-env` | env not made of Bound Ids, or a clash in it | build env with `template` |
| `unresolved` | `resolve` met an unknown name, a misused keyword or a quotation | pass the name; remove the quotation |
| `bad-sym` | `Sym` argument does not read as one Id with that exact text | pass a valid single identifier text |

---

## Appendix C: Exercises

1. What happens with `[def a b] [def b 1]`, and why?
2. Why is `[fn [n: Int] Int [def n 0] n]` rejected, while an inner `fn` may reuse `n`?
3. Write `is-sub`, which returns `true` exactly when its argument is a call of the Prelude's `-`.
4. `simp` in Chapter 17 does not fully simplify `[+ [+ 0 0] 5]`. Fix it.
5. Predict `[= [mk-tx 1] [mk-tx 1]]` and `[= [mk-ref 1] [mk-ref 1]]`, and name the identity each one compares.
6. Why is `[def early [fn [] Int late]] [splice [no-decls]] [def late 1]` rejected, when it becomes legal if the splice is removed?
7. Rewrite `leak` of Chapter 19 so that it compiles.
8. In Chapter 20, what happens if `sizes` is `[quote [[kib 1024] [mib]]]`?
9. Why is `[def x [emit! 1]]` rejected at module top level, while `[def main! [fn [] Int [emit! 1]]]` is legal?
10. What error does each of the following produce?
    - (a) `[def f [fn [b: Bool] Int [match b [case true 1]]]]`
    - (b) `[def get [fn [] [=> Int Int] emit!]] [def go! [fn [] Int [[get] 1]]]`
    - (c) `[splice [make-const [template +] 1]]`

**Answers.**

1. E-N4. `b` is read directly while `a` is being initialised, and `b` comes later.
2. Parameters and local `def`s share one scope (E-N2). An inner `fn` sets up a new scope, where shadowing is allowed.
3. Like this:

   ```
   [def is-sub [fn [s: Syntax] Bool
     [match s
       [case [template [- [splice args]]] true]
       [case _ false]]]]
   ```

4. In the general case, simplify again until nothing changes:

   ```
   [case [template [+ [unquote a] [unquote b]]]
     [def r [template [+ [unquote [simp a]] [unquote [simp b]]]]]
     [match [= r s] [case true r] [case false [simp r]]]]
   ```

   (`Bool` is closed, so covering `true` and `false` is exhaustive.) This terminates, because every change makes the Syntax smaller.
5. `true` and `false`. The first compares binding identity: one definition, so one β. The second compares activation identity: two calls, so two cells.
6. The splice divides the module into two segments. `early` is in the first segment and cannot see `late` in the second. The splice expression runs after the first segment is compiled, so the first segment cannot depend on the second. Without the splice there is one segment, and a forward reference inside an `fn` is fine.
7. `[def leak [fn [k: Int] [List Syntax] [list [template [def leaked [unquote k]]]]]]`.
8. E-G2. The malformed row `[mib]` falls into `const-defs`'s `[case _ [quote [bad-row]]]` branch, so the splice list contains `bad-row`, which is not a `def` (G5).
9. By EF3, every top-level module `def` must have a PURE expression, so `[def x [emit! 1]]` is E-TE3. In `main!`, the expression is an `fn`; by EF1 and Ev4, evaluating an `fn` only builds a closure and is PURE.
10. (a) **E-TX1** (`false` is not covered). (b) **E-TE2** (the call head `[get]` is not an identifier ending in `!`). (c) **E-G4** (`[template +]` already carries the β of the Prelude's `+`).
