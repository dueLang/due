# A Tutorial on Due

## eXReNewVer 0.5

> **How to read this tutorial**
>
> - The chapters run from the simplest programs to the most delicate parts of the language. Each chapter assumes the ones before it.
> - Each chapter is a separate module. Within a chapter, the listings build on each other and their names do not clash.
> - A line of the form `; [f 5] ⇒ 5` is a comment. It shows the value of the expression `[f 5]` when it is evaluated after the module's definitions, in the same way the acceptance experiments of the Specification do. Because these lines are comments, every listing remains a valid program.
> - A listing marked **(alone)** is meant to be compiled or run by itself, because it ends in an error.
> - References such as (Rs8) or (C13) point to the *Due Language Specification 0.5*. The tutorial adds no rules. Where the two disagree, the Specification is right.
> - **※** marks something that belongs to the type and effect rules. These are not yet frozen. The tutorial uses only the type names the Specification itself uses: `Int`, `Bool`, `Syntax`, `[List Syntax]`, `[Ref T]`, `[-> A B]`.

---

## Chapter 1: Reading Due text

All program text in Due is made of brackets, atoms and comments.

```
; A comment runs from a semicolon to the end of the line.
[def answer 42]          ; an integer
[def yes true]           ; a boolean: true or false
[def greeting "hello"]   ; a string
```

The reader turns text into Syntax values (Rd1–Rd5):

| Text | Reads as |
|---|---|
| `[` … `]` | a Form, whose elements are read in order |
| `42`, `true`, `"hi"` | an integer, boolean or string atom |
| `_` | the Wild atom |
| `n:` | a Label holding the identifier `n` |
| any other word | an identifier |

The reader applies two rules to identifiers:

1. **Keywords are fixed.** The texts `def fn match case quote template unquote splice ref` always read as keywords, whatever the program around them defines. Nothing else is a keyword.
2. **A word is one identifier.** `List.map`, `is-even` and `+` are each one identifier. The dot in `List.map` does not mean a path.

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

A Form whose head is not a keyword is an **application**. `[+ a 2]` applies the function `+` to `a` and `2`. The head is evaluated first, then the arguments from left to right, and then the call is made (Ev5).

The functions `+`, `-`, `*` and `=` come from the **Prelude**, which is the outermost scope. They are ordinary names, not part of the syntax.

`=` compares integers, booleans and strings by value:

```
; [= 1 1]      ⇒ true
; [= "a" "b"]  ⇒ false
```

Chapters 8, 13 and 16 show what `=` does on Syntax, on Refs and on BindingIds.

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

A function with no parameters has the empty list `[]`, and it is called as `[seven]`.

### 3.2 Bodies

A body is a sequence of `def`s and expressions in any order, and **its last element must be an expression**. The value of the body is the value of that last expression (Ev8).

```
[def sum-sq [fn [a: Int b: Int] Int
  [def a2 [* a a]]
  [def b2 [* b b]]
  [+ a2 b2]]]
; [sum-sq 3 4] ⇒ 25
```

Breaking either of these rules is a static error:

```
[def bad1 [fn [] Int [def x 1]]]           ; (alone) E-B1: last element is not an expression
[def bad2 [fn [n: Int] Int [+ [def m n] 1]]] ; (alone) E-N5: def not at the top level of a body
```

A `def` may appear only as a direct element of a body. It cannot appear inside an argument or any other expression.

### 3.3 Closures

The value of an `fn` is a closure. It captures the environment in which it was evaluated, and a call always starts from that environment, never from the caller's (Ev4).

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

Only five structures set up a scope (§6.1):

| Structure | Names it binds |
|---|---|
| Prelude | the standard library names |
| Module | the names of its top-level `def`s |
| `fn` | its parameters, and the names of its body's top-level `def`s, in **one** scope |
| `case` | its pattern variables, and the names of its body's top-level `def`s, in **one** scope |
| `template` | the fragment scope (Chapter 11) |

Nothing else sets up a scope. Note in particular that an `fn`'s parameters and its local `def`s share one scope. They are not two scopes, one inside the other.

### 4.2 All names of a scope are visible at once

Resolution makes two passes over each scope (Rs0). The first pass collects every binder. The second resolves everything else. So **the order of definitions does not matter for reference**:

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

Order does matter for *reading* values. That is the subject of Chapter 5.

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
[def a 1] [def a 2]                    ; (alone) E-N2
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

Once a Prelude name has been shadowed, there is no way to reach the original inside that scope (C9). Due 0.5 has no paths or qualified names.

```
[def weird [fn [+: Int] Int +]]    ; inside weird, + is the parameter
; [weird 3] ⇒ 3
```

---

## Chapter 5: Order of evaluation and initialisation

### 5.1 The rule

The elements of a body are evaluated in the order they are written. When a scope is entered, a cell is made for each `def`, and each cell starts out `uninit`. The `def` fills its cell when it is evaluated (Ev1, Ev2). Reading a cell that is still `uninit` is an error. It never gives a valid value (Ev3).

### 5.2 What the compiler checks

The compiler computes which references an initialiser **reads directly** (Rs11). Mentioning a name inside an `fn` body is not a direct read, because the body has not run yet. Then:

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

Some reads are hidden behind a call, and the compiler cannot see them. The run catches them instead:

```
[def get [fn [] Int c]]
[def d [get]]      ; (alone) passes the check; at run time stops with uninitialized
[def c 1]
```

`Direct([get])` is `{get}`, and `get` is defined before `d`, so the static check passes. But the call reads `c` before `c` has been filled, so the run stops.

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

The branches are tried in order, and the first that matches is taken (Ev6). If no branch matches, evaluation stops with `no-match`:

```
[def partial [match 3 [case 0 1]]]   ; (alone) run time: no-match
```

### 6.2 The pattern language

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

### 6.3 Rules for patterns

- **`_` belongs to patterns only.** A bare `_` anywhere else is E-N6: `[def w _]` **(alone)** is E-N6.
- **No duplicate pattern variables.** A pattern may not use the same variable twice (E-P1).
- **The case scope.** Each `case` sets up one scope, holding its pattern variables and the names of its body's top-level `def`s. So `[case k [def k 0] k]` is E-N2.
- **Patterns cannot see their own variables.** The pattern is processed in the environment *outside* the case (Rs6). Chapter 12 shows why this matters.

---

## Chapter 7: Recursion and activations

Every time a scope is entered (a function call, a case branch, the module), **fresh cells** are allocated for all of its binders (Ev1). This is what keeps recursive calls apart:

```
[def fact [fn [n: Int] Int
  [def m n]
  [match m
    [case 0 1]
    [case _ [* [fact [- m 1]] m]]]]]
; [fact 5] ⇒ 120
```

The reader should look closely at `[* [fact [- m 1]] m]`. The recursive call runs *before* the final `m` is read. If all calls shared one cell for `m`, the innermost call would leave `0` in it, and the result would be `0`. Each call has its own `m`, so the result is `120` (C12, I12).

Two terms will be used from here on:

- a **definition** is a binder in the source. Its identity is called β.
- an **activation** is one entry into a scope at run time. It gives each definition of that scope one cell.

One definition, many activations. Chapter 13 builds on this distinction.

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

`=` on Syntax compares structure and identifier state. Spans and node IDs are ignored (A8).

```
; [= [quote [f 1]] [quote [f 1]]]  ⇒ true
; [= [quote f] [quote g]]          ⇒ false
; [= [quote [f _]] [quote [f _]]]  ⇒ true
; [= [quote fn] [Sym "fn"]]        ⇒ true
; [= [quote g] [Sym "g"]]          ⇒ true
```

`[Sym "t"]` builds an identifier by the reader's rule. So `[Sym "fn"]` is a Keyword, and `[Sym "g"]` is Unbound (§19).

### 8.4 Syntax is not run

Due 0.5 never evaluates Syntax. A quoted program is data and remains data (§0). This rule holds throughout the tutorial.

---

## Chapter 9: Holes: `unquote` and `splice`

### 9.1 `unquote`

The parts of a quotation that vary are written as holes. `[unquote e]` evaluates `e`, which must give Syntax, and inserts the result as is (Q4):

```
[def call-of [fn [h: Syntax a: Syntax] Syntax
  [quote [[unquote h] [unquote a]]]]]
; [= [call-of [quote g] [quote 1]] [quote [g 1]]] ⇒ true
```

The hole's expression is ordinary code. It is resolved in the surrounding environment, and in this example it refers to the parameters `h` and `a`.

### 9.2 `splice`

`[splice e]` evaluates `e`, which must give a `[List Syntax]`, and inserts the elements in order (Q5). In this tutorial such lists always come from splice patterns (Chapter 10), because list construction belongs to the Prelude ※.

### 9.3 Rules for holes

| Rule | Example | Result |
|---|---|---|
| An unquote hole needs Syntax | `[quote [f [unquote 1]]]` | type error ※; write `[quote [f 1]]` |
| Holes are evaluated left to right | — | Q6 |
| A hole outside a quotation | `[unquote x]` alone | E-Q1 |
| No quotation inside a quotation | — | E-Q2 (Q7) |

*Note.* To keep well clear of Q7, this tutorial never writes a quotation inside a hole of another quotation. If one is needed, give the inner one a name with `def` first and put the name in the hole.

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
[def to-list [fn [s: Syntax] Syntax
  [match s
    [case [quote [call [splice args]]] [quote [list [splice args]]]]
    [case _ s]]]]
; [= [to-list [quote [call 1 2 3]]] [quote [list 1 2 3]]] ⇒ true

[def last-arg [fn [s: Syntax] Syntax
  [match s
    [case [quote [call [unquote h] [splice mid] [unquote z]]] z]
    [case _ s]]]]
; [= [last-arg [quote [call 1 2 3]]] [quote 3]] ⇒ true
```

Each level of a Form may contain **at most one** splice (E-Q3). Otherwise the split would not be unique. Splices at different levels are allowed.

```
[case [quote [f [splice a] [splice b]]] a]      ; (alone) E-Q3
[case [quote [f [unquote x] [unquote x]]] x]    ; (alone) E-P1
```

### 10.3 A quote pattern asks only for what it states

A quote pattern's identifiers are Unbound. Matching an Unbound identifier requires only that the text be equal. The target may be Unbound, or it may be Bound (S4, row one). So a quote pattern matches Syntax from any origin (C3):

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

A Keyword in the pattern matches only the same Keyword. `[quote fn]` does not match an identifier spelled `fn` that is somehow not a keyword, and by I4 no such identifier exists.

**Matching is not equality** (C11). Matching asks whether the pattern's information is contained in the value. Equality asks for containment in both directions. Chapter 11 gives an example in which the two differ.

---

## Chapter 11: `template`: code that knows its names

### 11.1 The one difference

`template` is written exactly like `quote`. It differs in one respect only: **its skeleton is resolved as code**, in the place where the template is written (A5, Rs8).

```
[def double [fn [n: Int] Int [* 2 n]]]
[def k 10]
[def mk-call [fn [a: Syntax] Syntax [template [double [unquote a]]]]]
[def t1 [template [+ k 1]]]
```

In `t1`, the identifier `+` is Bound to the Prelude's `+`, and `k` is Bound to the module's `k`. The value records *which definition* each name refers to. It does not record what text happens to be visible somewhere else.

### 11.2 What resolution brings with it

Since the skeleton is resolved, the rules of Chapter 4 apply inside it:

| Fragment | `quote` | `template` |
|---|---|---|
| `[doubel 1]`, a misspelling | legal data | E-N1 (C4) |
| `[a fn]` | legal | E-N3 |
| `[f _]` | legal | E-N6 |
| `[double true]` | legal | legal: fragments are resolved but **not type-checked** |

The last row is no oversight. A template fragment is resolved only. It is never type-checked and never checked for initialisation, because Due 0.5 never runs it (Rs8).

### 11.3 Binders in a fragment are fresh every time

```
[def mk [fn [] Syntax [template [fn [y: Int] Int y]]]]
; [= [mk] [mk]] ⇒ false
; [= [quote [fn [y: Int] Int y]] [quote [fn [y: Int] Int y]]] ⇒ true
```

Each evaluation of a template gives each binder it introduces (here `y`) a **fresh** binding (Q3). The two results of `[mk]` therefore introduce different `y`s and are unequal (C6, I7). The two quotes are equal, because quotes carry no bindings at all.

By contrast, a name that refers to an **existing** binding is the same every time:

```
[def x 10]
; [= [template x] [template x]] ⇒ true       ; C13
; [= [quote x] [template x]]    ⇒ false      ; Unbound vs Bound
; [match [template x] [case [quote x] true] [case _ false]] ⇒ true   ; C11
```

The last two lines together show that matching is not equality. The quote pattern `x` asks only for the text, and a Bound `x` has that text. Equality also asks the reverse, and an Unbound `x` lacks the binding.

### 11.4 The fragment scope and its holes

A template sets up a fragment scope F for the binders written in its skeleton. Any `fn` or `case` inside the skeleton nests its own scope inside F as usual (§6.1). Two rules follow:

**Holes cannot see the fragment's binders.** A hole is ordinary code from the outside:

```
[def bad [template [fn [y: Int] Int [unquote y]]]]   ; (alone) E-N1, unless an outer y exists
```

The `y` inside the hole is looked up outside the template. If there is an outer `y`, the hole uses that one.

**A hole in a binder position binds nothing:**

```
[def mk-fn [fn [l: Syntax] Syntax
  [template [fn [[unquote l] Int] Int k]]]]
```

Whatever label `l` supplies, the body `k` still refers to the module's `k`. Had the body been written as `y`, it would not have become linked to a `y` supplied through `l`. That is a stated limitation of this version (§20).

---

## Chapter 12: Matching with `template` patterns

### 12.1 Matching by binding

A template pattern's skeleton is resolved once, at compile time, in the environment where the pattern is written. Its identifiers are Bound, and a Bound identifier in a pattern matches only a target with **the same text and the same β** (S4, row three).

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

This is the reason `template` patterns exist. They tell apart names that *look* alike but *are* different. A quote pattern cannot do that.

The third row also shows that **read source is never matched by a template pattern**, since the reader produces only Unbound identifiers. Chapter 15 shows how to bind such source first.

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

In the body of each case, `f` is the pattern variable, and it shadows the top-level `f`.

### 12.3 No binders written directly (WF-P2)

Every evaluation of a template gives its binders fresh stamps. So a binder written directly in a template *pattern* could never equal anything, and the pattern could never match. Due rejects such patterns at compile time (E-P2):

```
[case [template [fn [y: Int] Int y]] 1]              ; (alone) E-P2: fn parameter
[case [template [def y 1]] 1]                        ; (alone) E-P2: def name
[case [template [match [unquote e] [case w w]]] 1]   ; (alone) E-P2: pattern variable inside
```

**The fix is always the same: put the binder position into a hole.**

```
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

**Principle: each identity is made into a value by exactly one form.** No one of them can be reduced to another:

- `quote` forgets bindings, so `[quote x]` is the same everywhere.
- `template` keeps bindings but cannot see activations. The same definition gives the same β in every call.
- `ref` keeps the cell, and a cell says nothing about structure.

The next listing shows the second and third identities side by side:

```
[def mk-tx  [fn [n: Int] Syntax    [def x n] [template x]]]
[def mk-ref [fn [n: Int] [Ref Int] [def x n] [ref x]]]
; [= [mk-tx 1] [mk-tx 2]]   ⇒ true    ; one definition, so one β
; [= [mk-ref 1] [mk-ref 1]] ⇒ false   ; two activations, so two cells
```

Even with *different* arguments, the two templates are equal, because Syntax carries no activation (C13, §20). Even with the *same* argument, the two Refs are unequal, because each call allocated a new cell (C16).

---

## Chapter 14: `ref` and `deref`

### 14.1 Taking a Ref

`[ref x]` resolves `x` and gives the cell that `x` denotes in the current activation, as a value of type `[Ref T]` (A9, Ev9). It **does not read** the cell, and it **does not allow writing** to it.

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

Since `ref` reads nothing, it may point at a later definition (C15). `deref` reads, so the rules of Chapter 5 apply to it:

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

Compare the second and third listings. In the second, the read is hidden behind `ra`, so only the run can find it. In the third, `deref b2` names `b2` directly, so the compiler finds it.

### 14.3 The form of `ref`

| Expression | Result | Reason |
|---|---|---|
| `[ref 42]` | E-R1 | a literal has no cell |
| `[ref [+ 1 2]]` | E-R1 | a result has no definition |
| `[ref fn]` | E-N3 | a keyword is not a name |
| `[quote [ref x]]` | legal | `ref` is Keyword data |
| `[template [ref x]]` | legal | `x` is resolved, as in any fragment |

### 14.4 Refs and Syntax are kept apart

- A Ref can never be part of Syntax. `[template [g [unquote [ref x]]]]` is a type error, because an unquote hole needs Syntax (I14).
- A Ref can be matched only by `_` or a variable. The pattern language has no form for Ref (P6):

```
; [match [mk-ref 3] [case r [deref r]]] ⇒ 3
```

### 14.5 Write-once

Every cell is written at most once, by its own `def` or when its scope is entered (I16). Due 0.5 has **no assignment**, and `ref` does not supply one by the back door (C21).

---

## Chapter 15: `resolve`: binding read source

### 15.1 The problem

Source that comes from `quote` or `Sym` is Unbound, so template patterns never match it (Chapter 12). `resolve` binds it:

```
[resolve s env]   ; resolve s in the environment env describes, and in no other
```

### 15.2 The environment is explicit

`env` must be one Bound identifier, or a Form of Bound identifiers (Dy1). These are the **only** names visible during resolution. The Prelude and the module are not visible unless their names are passed in (Dy3).

The simplest way to write an environment is a template that does nothing except name things:

```
[def x 10]
[def env1 [template f]]          ; one name
[def env2 [template [+ x]]]      ; two names: a Form of Bound identifiers
```

`env2` looks like a call of `+`, but it is never evaluated. It is only a list of bindings.

Since Bound identifiers come only from resolution, **a program can pass to `resolve` only bindings it can already name** (C18). The environment is never taken from the surrounding code without being asked for.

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

The second and third rows resolve the same text in different environments and get different bindings. The binding is decided by the environment, not by the text.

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

`s-q` uses `Sym` to put the keyword `quote` inside the data without writing a nested quotation. `dup` is built with a template, because quote cannot produce Bound identifiers.

### 15.5 Binders in the input are fresh every call

If `s` introduces binders, each call of `resolve` gives them fresh bindings (Dy5, C19), just as each evaluation of a template does:

```
[def src [quote [fn [y: Int] Int y]]]
; [= [resolve src [template f]] [resolve src [template f]]] ⇒ false
```

`src` uses no outside names, but `env` may not be empty, so any harmless binding is passed.

### 15.6 What `resolve` does not do

It does not type-check, it does not check initialisation, and it does not evaluate (Dy9). Its result is Syntax, and Due 0.5 never runs Syntax.

---

## Chapter 16: Looking inside: `Syntax.binding` and `Sym`

These belong to the experimental interface (§19). They are not part of the language proper.

- `[Sym "t"]` builds an identifier by the reader's rule.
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

**Line 8.** Anything else, such as atoms, other calls, or Unbound source, is returned unchanged.

**Line 9.** The environment for `resolve` names exactly two bindings: `+` and the module's `x`. Nothing else can appear in source cleaned by line 10.

**Line 11.** The function `tricky` shadows `+` with an integer parameter. Its template `[+ 1 0]` refers to *that* `+`. The fragment is not type-checked, so this is legal.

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

The fifth row is the point of the whole exercise. A simplifier written with quote patterns would have rewritten `tricky`'s `[+ 1 0]` to `1`, which changes the meaning, because that `+` is not addition. A simplifier written with template patterns cannot make that mistake. This is what Due means by a *foundation* for hygiene.

---

## Chapter 18: What Due 0.5 cannot do

Writers, and LLMs in particular, should not assume any of the following:

| Absent | Consequence |
|---|---|
| eval or compilation of Syntax | Syntax is data only. Nothing you build will run. |
| an expansion phase or macros | `template` is not a macro system (§20). |
| assignment | cells are written once (I16). |
| nested quotation | E-Q2, and `unresolved` inside `resolve` (Dy8). |
| modules, imports, paths | one module only, and `List.map` is one name. |
| α-equivalence in matching | two functions that differ only in binder names never match each other's template patterns. |
| linked binder holes | a binder supplied through a hole does not bind references in the fragment. |
| a frozen type system | all type rules are ※. |

---

## Appendix A: Rules for writers

These are the rules that most often matter when writing Due, whether you are a person or a program.

1. Use brackets only. A non-keyword at the head of a Form makes an application.
2. Write `fn` as `[fn [name: Type …] ReturnType body…]`, and use `[]` for no parameters.
3. End every body with an expression. Put `def` only directly inside a body.
4. Never use the nine keywords as names.
5. Within one scope, never bind a name twice. Parameters and local `def`s share one scope, and so do pattern variables and case-local `def`s.
6. Refer to definitions in any order, but read them only after they are initialised. Inside an `fn`, a later name is safe. As a direct read, it is E-N4.
7. In patterns, `_` is the wildcard. Inside a quotation skeleton, `_` is the Wild value. To match any one element there, write `[unquote _]`.
8. Use `quote` for structure from any origin. Use `template` when names must refer to specific definitions.
9. In a template pattern, never write binders directly. Use holes for them.
10. Expect read source to match a template pattern only after it has been passed through `resolve`.
11. Pass every name `resolve` needs, `+` included. Expect all-or-nothing results.
12. Use `ref` to tell activations apart, and `deref` to read a Ref. `deref` counts as a read, `ref` does not.
13. Never put a Ref into Syntax.
14. Do not nest quotations. Name the inner one with `def` and pass the name instead.

## Appendix B: Errors at a glance

| Code | Typical cause | Usual fix |
|---|---|---|
| E-S1 | malformed form; a stray Label | check the form against Chapter 3 |
| E-B1 | body ends with a `def` | add a final expression |
| E-N1 | unknown name, also inside a template | define it, or use `quote` if it is data |
| E-N2 | the same name twice in one scope | rename |
| E-N3 | keyword used as a name or as data inside a template | rename, or use `quote` / `Sym` |
| E-N4 | initialiser reads itself or a later def | reorder, or delay the read inside an `fn` |
| E-N5 | `def` nested in an expression | move it to the body's top level |
| E-N6 | `_` outside patterns | use a name or a literal |
| E-R1 | `ref` of a non-identifier | `def` the value first, then `ref` its name |
| E-Q1 | hole outside a quotation | — |
| E-Q2 | nested quotation | name the inner one first |
| E-Q3 | two splices on one level | split the pattern |
| E-P1 | the same pattern variable twice | use distinct names, then compare with `=` |
| E-P2 | binder written in a template pattern | put it in a hole |
| `uninitialized` | read of an unfilled cell at run time | reorder definitions |
| `no-match` | no case matched | add `[case _ …]` |
| `bad-env` | env not Bound Ids, or a clash in it | build env with `template` |
| `unresolved` | `resolve` met an unknown name, a misused keyword or a quotation | pass the name; remove the quotation |

## Appendix C: Exercises

1. What happens with `[def a b] [def b 1]`, and why?
2. Why is `[fn [n: Int] Int [def n 0] n]` rejected, while an inner `fn` may reuse `n`?
3. Write `is-sub`, which returns `true` exactly when its argument is a call of the Prelude's `-`.
4. `simp` of Chapter 17 does not simplify `[+ [+ 0 0] 5]` completely. Fix it.
5. Predict `[= [mk-tx 1] [mk-tx 1]]` and `[= [mk-ref 1] [mk-ref 1]]`, and name the identity each one compares.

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
     [match [= r s] [case true r] [case _ [simp r]]]]
   ```

   This terminates, because every change makes the Syntax smaller.
5. `true` and `false`. The first compares binding identity: one definition, so one β. The second compares activation identity: two calls, so two cells.
