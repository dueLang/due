# A Tutorial on Due

**For Version 1.0 of the Language**

## 0. Introduction

This tutorial teaches Due by means of small programs. It begins with a program that prints one line, and ends with programs that write other programs.

It is not a reference manual. Where a precise statement is wanted, consult the *Specification*, cited here as (Spec 8.3) and so on. Where the two disagree, the Specification is right.

A few conventions are used.

- Each listing is to be read together with the earlier definitions it mentions, and no others.
- A comment such as `; [5 square] is 25` gives the value of an expression.
- A listing marked *wrong* contains a static error, and will not compile.

The reader should have programmed before, in any language.

---

## 1. Getting Started

### 1.1 The First Program

```due
[def main!
 [fn [=> Unit]
  ["hello, world\n" print!]]]
```

It prints

```text
hello, world
```

Read it from the outside inwards.

`[def main! ...]` gives a name to something. A program must define `main!`, and its work begins there.

`[fn [=> Unit] ...]` is a function. It has no parameters. The arrow `=>` says that calling it may have effects, and `Unit` says that it returns nothing of interest.

`["hello, world\n" print!]` is a call. The argument comes first and the function last. `print!` adds no newline of its own, so the string supplies one.

Two habits of the language are already visible. A declaration says what something is, and begins with its word, as `def` and `fn` do. An action does something, and ends with its word, as `print!` does.

### 1.2 A Temperature Table

The next program prints Fahrenheit temperatures and their Celsius equivalents.

```due
[def print-row!
 [fn [fahr: Int => Unit]
  [def celsius [fahr 32 - 5 * 9 /]]
  [fahr int->string print!]
  ["\t" print!]
  [celsius int->string print!]
  ["\n" print!]]]

[def print-table!
 [fn [fahr: Int upper: Int step: Int => Unit]
  [[fahr upper >]
   [true ~> unit]
   [false ~>
    [fahr print-row!]
    [[fahr step +] upper step print-table!]]
   match]]]

[def main!
 [fn [=> Unit]
  [0 100 20 print-table!]]]
```

Its output is

```text
0	-17
20	-6
40	4
60	15
80	26
100	37
```

The arithmetic is done from left to right: take `fahr`, subtract 32, multiply by 5, divide by 9. Integer division discards the fraction.

`print-table!` prints one row and then calls itself for the rest. The `match` decides whether any rows remain. Such a call does not make the stack grow, for reasons given in Chapter 9.

The rest of the tutorial explains these parts one at a time.

---

## 2. Expressions

### 2.1 Operands First

An operator follows its operands.

```due
[2 3 +]            ; 5
[10 3 -]           ; 7
[2 3 + 4 *]        ; 20
[2 [3 4 *] +]      ; 14
```

There is no precedence to remember. In the third line, `+` consumes 2 and 3 and leaves 5; `*` then consumes 5 and 4. In the fourth, the inner list is evaluated separately and gives a single operand.

It helps to imagine a pile of values. Each operand is placed on the pile. Each function takes its arguments from the top and puts back its result. For `[2 3 + 4 *]`:

| Element | Pile afterwards |
|---|---|
| `2` | `2` |
| `3` | `2, 3` |
| `+` | `5` |
| `4` | `5, 4` |
| `*` | `20` |

Exactly one value must remain at the end. The pile is only a way of thinking; a program cannot see it.

### 2.2 When to Nest

A chain of steps reads well when written flat:

```due
[fahr 32 - 5 * 9 /]
```

Independent pieces read better when nested:

```due
[[a b *] [c d *] +]
```

The last line could be written `[a b * c d * +]`, with the same meaning. The nested form is easier to check.

### 2.3 What Brackets Mean

Brackets never merely group. `[5]` is not another way to write `5`; it is an error, because `5` is not a function. If `f` is a function of no arguments, `[f]` calls it.

| Expression | Trouble |
|---|---|
| `[2 +]` | too few operands |
| `[1 2 3 +]` | two values remain |
| `[1 2.0 +]` | `+` does not accept a `Float` |
| `[2 3]` | nothing is called |
| `[5]` | `5` is not a function |

All of these are found before the program runs.

### 2.4 Literals

| Type | Examples |
|---|---|
| `Int` | `42` `-5` |
| `Float` | `3.14` `-0.5` `1.0e9` |
| `String` | `"hi"` `"a\tb"` |
| `Bool` | `true` `false` |
| `Unit` | `unit` |

`-5` is a number, while `-` alone is subtraction. Thus `[3 -5 +]` is `-2`, and `[8 5 -]` is `3`.

Names may contain `-`, `>` and `=`, so spaces matter. `[n 1 -]` subtracts, but `n-1` is a single name.

Strings are joined by `str-concat`:

```due
["Hello, " "Ken" str-concat]     ; "Hello, Ken"
```

---

## 3. Definitions and Functions

### 3.1 Naming a Value

```due
[def width 6]
[def height 7]
[def size [width height *]]
; size is 42
```

A `def` is not an assignment. It evaluates its content and gives the result a name. Once a name has a value, it keeps it.

### 3.2 Writing a Function

```due
[def square
 [fn [n: Int -> Int]
  [n n *]]]

[def add
 [fn [a: Int b: Int -> Int]
  [a b +]]]

; [7 square] is 49
; [2 3 add] is 5
```

The list after `fn` is the signature: each parameter with its type, an arrow, and the type of the result. A parameter is written with a colon in the signature and without one in the body. A space must follow the colon.

`fn` makes a function; `def` names it. The two are separate, and a function need not have a name.

### 3.3 Bodies with Several Steps

A body may contain definitions, and ends with an expression.

```due
[def sum-of-squares
 [fn [a: Int b: Int -> Int]
  [def a2 [a a *]]
  [def b2 [b b *]]
  [a2 b2 +]]]

; [3 4 sum-of-squares] is 25
```

The value of the last expression is the value of the function.

When the last thing is simply a name, write it without brackets:

```due
[def next-square
 [fn [n: Int -> Int]
  [def m [n 1 +]]
  [def result [m m *]]
  result]]
```

`[result]` would be an attempt to call it.

---

## 4. Names

### 4.1 One Name, One Meaning

A name may not be reused where it is already visible.

```due
; wrong
[def n 1]
[def f
 [fn [n: Int -> Int]
  n]]
```

The parameter `n` would hide the outer `n`, so the program is rejected. The remedy is to choose another name.

The same rule protects built-in names. A parameter may not be called `map` or `ok`. Whenever `+` appears in a Due expression, it is integer addition.

Two functions side by side do not enclose one another, and may both have a parameter `n`. The branches of a `match` are likewise separate.

Field names are not variables. A type with a field `x:` does not prevent the use of `x` as a parameter.

### 4.2 Order

At the top level of a module, definitions may appear in any order. A function may call one that is written later.

Values also may refer to later values:

```due
[def a [b 1 +]]
[def b 1]
; a is 2
```

The compiler arranges for `b` to be initialized first, because `a` needs it. If each needed the other, the program would be rejected.

Inside a function body the rule is simpler: a name is visible only after its definition. A local function may, however, call itself.

### 4.3 Functions That Remember

A function may use names from the place where it was written.

```due
[def make-adder
 [fn [k: Int -> [Int -> Int]]
  [fn [x: Int -> Int]
   [x k +]]]]

[def add3 [3 make-adder]]
[def add10 [10 make-adder]]

; [5 add3] is 8
; [5 add10] is 15
```

Each call of `make-adder` yields a function with its own `k`.

---

## 5. Choosing

### 5.1 `match`

A `match` examines a value and chooses what to do next.

```due
[def describe
 [fn [n: Int -> String]
  [n
   [0 ~> "none"]
   [1 ~> "one"]
   [_ ~> "many"]
   match]]]

; [1 describe] is "one"
; [9 describe] is "many"
```

The value to be examined comes first, then the branches, then the word `match`. A branch uses `~>`; the arrows `->` and `=>` belong to function types. The branches are tried from top to bottom, and only the chosen one is evaluated. The pattern `_` matches anything.

### 5.2 Matching a `Bool`

A comparison yields a `Bool`, which is examined like any other value.

```due
[def larger
 [fn [a: Int b: Int -> Int]
  [[a b >]
   [true ~> a]
   [false ~> b]
   match]]]
```

The value examined must be a single expression, so the comparison has its own brackets. Forgetting them is a common mistake.

### 5.3 Covering Every Case

The branches together must cover every possible value. For `Bool`, `true` and `false` are enough. For `Int` and `String` no list of literals can be complete, so a final `_` or variable is required.

A branch that can never be reached is also an error:

```due
; wrong: the last branch is unreachable
[flag
 [true ~> 1]
 [false ~> 0]
 [_ ~> 2]
 match]
```

These checks are worth having. When a type gains a new alternative, the compiler points to each `match` that lists the alternatives and has not been brought up to date.

### 5.4 `and` and `or` Evaluate Both Sides

`and` and `or` are ordinary functions, so both arguments are evaluated before the call. The following stops the program when `b` is zero:

```due
[[b 0 !=] [a b / 1 >] and]
```

Where one test guards another, use `match`:

```due
[def quotient-exceeds-one?
 [fn [a: Int b: Int -> Bool]
  [b
   [0 ~> false]
   [_ ~> [a b / 1 >]]
   match]]]
```

---

## 6. Defining Types

### 6.1 Records

A record has named fields.

```due
[type Point [x: Float y: Float]]

[def corner [x: 3.0 y: 4.0 Point]]

; [corner :x] is 3.0
```

The type name comes last in a construction, since construction is an action. Each label is followed by exactly one expression. A field name preceded by a colon fetches the field.

A field access may be used within a longer expression:

```due
[def distance-sq
 [fn [p1: Point p2: Point -> Float]
  [def dx [p1 :x p2 :x -.]]
  [def dy [p1 :y p2 :y -.]]
  [[dx dx *.] [dy dy *.] +.]]]
```

### 6.2 Changed Copies

A record cannot be changed. `update` makes a new one that differs in the fields given.

```due
[def move-right
 [fn [p: Point -> Point]
  [p x: [p :x 1.0 +.] update]]]

; [corner move-right] is [x: 4.0 y: 4.0 Point]
; corner is unchanged
```

The record comes first, then the new fields, then the word `update`.

### 6.3 Alternatives

A type may instead list alternatives, each introduced by a constructor.

```due
[type Shape [[Float circle] [Float Float rect]]]

[def area
 [fn [s: Shape -> Float]
  [s
   [[r circle] ~> [r r *. 3.14159 *.]]
   [[w h rect] ~> [w h *.]]
   match]]]

; [[2.0 3.0 rect] area] is 6.0
```

Observe that `rect` appears in the same position three times:

| Use | Form |
|---|---|
| Definition | `[Float Float rect]` |
| Construction | `[2.0 3.0 rect]` |
| Pattern | `[w h rect]` |

A thing is taken apart in the shape in which it was put together. The same is true of records:

```due
[def coordinate-sum
 [fn [p: Point -> Float]
  [p
   [[x: a y: b Point] ~> [a b +.]]
   match]]]

; [corner coordinate-sum] is 7.0
```

One branch is enough, since every `Point` has this shape. A record pattern must mention every field; write `_` for one that is not wanted.

A constructor that carries nothing is written without brackets, as in `[type Color [red green blue]]`.

### 6.4 `Option`: Perhaps a Value

A value that may be missing has the type `Option`, which is built in. It is either `none` or a value marked `some`.

```due
[def safe-div
 [fn [a: Int b: Int -> [Int Option]]
  [b
   [0 ~> none]
   [_ ~> [a b / some]]
   match]]]
```

The caller must consider both cases:

```due
[def div-or-zero
 [fn [a: Int b: Int -> Int]
  [[a b safe-div]
   [none ~> 0]
   [[q some] ~> q]
   match]]]

; [7 2 div-or-zero] is 3
; [7 0 div-or-zero] is 0
```

### 6.5 `Result`: A Value or a Reason

`Result` is used when the caller should know what went wrong. It is also built in.

```due
[def check-positive
 [fn [n: Int -> [Int String Result]]
  [[n 0 >]
   [true ~> [n ok]]
   [false ~> ["not positive" err]]
   match]]]

[def halve
 [fn [n: Int -> [Int String Result]]
  [[n 2 %]
   [0 ~> [n 2 / ok]]
   [_ ~> ["not even" err]]
   match]]]
```

`[Int String Result]` is the type of an `Int` that may be replaced by a `String` explaining its absence. Section 8.5 shows how such steps are joined.

### 6.6 Types with Parameters

A type may depend on other types. A single capital letter stands for any type.

```due
[type [A Tree] [leaf [[A Tree] A [A Tree] node]]]

[def tree-sum
 [fn [t: [Int Tree] -> Int]
  [t
   [leaf ~> 0]
   [[l v r node] ~> [[l tree-sum] v + [r tree-sum] +]]
   match]]]

[def small-tree
 [[leaf 1 leaf node] 2 [leaf 3 leaf node] node]]

; [small-tree tree-sum] is 6
```

In types, as elsewhere, the name comes after what it applies to.

### 6.7 `Pair`

The built-in type `Pair` holds two values, in the fields `first` and `second`. `[first: 1 second: "one" Pair]` has type `[Int String Pair]`.

A pair is convenient for examining two values at once:

```due
[def add-options
 [fn [left: [Int Option] right: [Int Option] -> [Int Option]]
  [[first: left second: right Pair]
   [[first: [a some] second: [b some] Pair] ~> [a b + some]]
   [_ ~> none]
   match]]]

; [[2 some] [3 some] add-options] is [5 some]
; [[2 some] none add-options] is none
```

---

## 7. Lists and Dictionaries

### 7.1 Making Lists

```due
[def primes [2 3 5 7 list]]
```

All elements must have the same type. A computed element needs its own brackets:

```due
[[a b +] c list]     ; two elements
```

The empty list is `nil`. A list may also be built from the front with `cons`, so that `[1 [2 nil cons] cons]` is the same list as `[1 2 list]`.

### 7.2 Taking Lists Apart

A list is either `nil` or a first element joined to a remainder.

```due
[def first-or
 [fn [xs: [A List] other: A -> A]
  [xs
   [nil ~> other]
   [[h _ cons] ~> h]
   match]]]

; [[2 3 5 list] 0 first-or] is 2
; [nil 0 first-or] is 0
```

The type variable `A` makes the function serve for lists of any type. For the same reason, its body may assume nothing about `A`; it could not, for example, add 1 to `h`.

### 7.3 `map`, `filter` and `fold`

Most work on lists is done by three functions.

```due
[def double
 [fn [n: Int -> Int]
  [n 2 *]]]

[def big?
 [fn [n: Int -> Bool]
  [n 5 >]]]

; [[1 2 3 4 list] [fn double] map] is [2 4 6 8 list]
; [[2 4 6 8 list] [fn big?] filter] is [6 8 list]
; [[6 8 list] 0 [fn +] fold] is 14
```

`fold` takes a list, a starting value and a function that combines the value so far with the next element.

The steps may be joined into one:

```due
[def total-of-big
 [fn [xs: [Int List] -> Int]
  [xs
   [fn double] map
   [fn big?] filter
   0 [fn +] fold]]]

; [[1 2 3 4 list] total-of-big] is 14
```

This reads in the order in which things happen, and is the usual style for such work.

`[fn double]` means the function itself, not a call of it. Chapter 8 says more.

### 7.4 Dictionaries

```due
[def ages ["Ken" 32 "Dennis" 33 dict]]
[def more-ages [ages "Brian" 31 dict-put]]

; [ages "Ken" dict-get] is [32 some]
; [ages "Brian" dict-get] is none
; [more-ages "Brian" dict-get] is [31 some]
```

`dict-put` does not alter `ages`; it returns a new dictionary. So does `dict-remove`, which takes a key away. A lookup returns an `Option`, because the key may be absent.

Keys must be `Int`, `Bool` or `String`.

### 7.5 Visiting Every Entry

`dict->list` turns a dictionary into a list of pairs, in ascending order of keys. The list functions do the rest.

```due
[def total-age
 [fn [table: [String Int Dict] -> Int]
  [table dict->list [fn :second] map 0 [fn +] fold]]]

; [ages total-age] is 65
```

`[fn :second]` is the function that fetches the field `second`. `list->dict` goes the other way, from pairs to a dictionary.

### 7.6 Empty Dictionaries

The empty dictionary is `dict-empty`. The compiler must be able to tell the type of its keys. Used directly, it causes no difficulty:

```due
[dict-empty "Ken" 32 dict-put]
```

But a definition is judged by itself, not by its later uses:

```due
; wrong: what are the keys?
[def no-ages dict-empty]
```

When a name is wanted, let a function state the type:

```due
[def no-ages
 [fn [-> [String Int Dict]]
  dict-empty]]

; [[no-ages] "Ken" dict-get] is none
```

---

## 8. Functions as Values

### 8.1 Calling and Mentioning

A function name inside an application is a call. To speak of a function without calling it, write `[fn name]`.

| Written | Meaning |
|---|---|
| `[5 double]` | call `double` with 5 |
| `[fn double]` | the function `double` |
| `[def twofold [fn double]]` | another name for `double` |
| `[def twofold double]` | an error |

The rule covers operators, constructors and fields, so `[fn +]`, `[fn some]` and `[fn :x]` are values too.

The last of these needs to know which record is meant. In `[points [fn :x] map]` the list `points` has already settled the question. Standing alone, as in `[def get-x [fn :x]]`, it is an error; write the function in full instead.

### 8.2 Functions Without Names

A function used once may be written where it is needed.

```due
[[1 2 3 list]
 [fn [n: Int -> Int] [n 10 +]] map]
; [11 12 13 list]
```

### 8.3 Functions as Parameters

```due
[def compose
 [fn [f: [A -> B] g: [B -> C] -> [A -> C]]
  [fn [x: A -> C]
   [x f g]]]]

[def increment
 [fn [n: Int -> Int]
  [n 1 +]]]

[def increment-then-double
 [[fn increment] [fn double] compose]]

; [5 increment-then-double] is 12
```

Within `compose`, `f` and `g` are known to be functions from their types, so `[x f g]` calls first one and then the other.

### 8.4 Calling a Computed Function

Producing a function never calls it. A function that results from a computation must first be given a name:

```due
[def add3 [3 make-adder]]
[def eight [5 add3]]
```

`[5 [3 make-adder]]` is an error. The inner list produces an operand, and nothing calls it.

### 8.5 Joining Steps That May Fail

The module `std/result` contains functions for working with `Result`. The following line makes them available under the prefix `res:`.

```due
[import res "std/result"]
```

`res:and-then` takes a result and a function. If the result is `ok`, the function is applied to the value; if it is `err`, the error is passed along.

```due
[def quarter
 [fn [n: Int -> [Int String Result]]
  [n check-positive
   [fn halve] res:and-then
   [fn halve] res:and-then]]]

; [12 quarter] is [3 ok]
; [6 quarter] is ["not even" err]
; [-4 quarter] is ["not positive" err]
```

The steps are written one after another, and the first failure decides the answer.

The module `std/option` does the same for `Option`. Among its functions is `with-default`, which supplies a value in place of `none`:

```due
[import opt "std/option"]

; [[7 0 safe-div] 0 opt:with-default] is 0
```

There is nothing special about these modules. They are written in Due, in terms of `match`, and are printed in full in the Specification (Spec 9.7).

---

## 9. Repetition

### 9.1 Using the Library

If the task is to transform, select from or summarize a list, use `map`, `filter` or `fold`. Nothing more is needed.

### 9.2 Recursion

For other repetition, a function calls itself.

```due
[def sum-slow
 [fn [n: Int -> Int]
  [n
   [0 ~> 0]
   [_ ~> [n [n 1 - sum-slow] +]]
   match]]]
```

For non-negative `n` this describes the right answer, but each call must wait for the next in order to do its addition. The waiting calls may occupy the stack, and a large `n` may exhaust it.

### 9.3 Tail Calls

The remedy is to carry the partial answer along.

```due
[def sum-to
 [fn [n: Int -> Int]
  [def go
   [fn [i: Int acc: Int -> Int]
    [[i n >]
     [true ~> acc]
     [false ~> [[i 1 +] [acc i +] go]]
     match]]]
  [1 0 go]]]

; [10 sum-to] is 55
```

Here the call to `go` is the last thing done. Nothing waits for it. Such a call is a *tail call*, and every implementation must run any number of them in bounded stack space (Spec 8.3).

To decide whether a call is a tail call, ask what remains to be done when it returns.

| Expression at the end of a function | Tail call to `f`? |
|---|---|
| `[n 1 - f]` | yes |
| `[n [n 1 - f] *]` | no; a multiplication remains |
| `[[n 1 - f] some]` | no; `some` remains |
| the same as the first, ending a branch of a final `match` | yes |

Whatever changes from one round to the next becomes a parameter. A `match` decides whether to go on, and each new round is a call with new values.

### 9.4 Repetition with Effects

The same method serves for reading and printing. `read-line!` returns the next line as `[line some]`, or `none` when the input is exhausted.

```due
[def echo!
 [fn [=> Unit]
  [[read-line!]
   [none ~> unit]
   [["quit" some] ~> unit]
   [[line some] ~>
    [line print!]
    ["\n" print!]
    [echo!]]
   match]]]
```

This copies its input until it meets `quit` or the end. The line does not include its newline, so one is printed separately. An empty line is `["" some]`, and is not mistaken for the end.

Take care not to write `unit` after `[echo!]`; the call would no longer be the last thing done.

A value may be carried along as before:

```due
[def count-lines!
 [fn [n: Int => Int]
  [[read-line!]
   [none ~> n]
   [[_ some] ~> [[n 1 +] count-lines!]]
   match]]]
```

`[0 count-lines!]` returns the number of lines remaining.

### 9.5 Recursion That Is Not a Tail Call

`tree-sum` in Section 6.6 is not tail recursive, and need not be. Its depth is that of the tree. Ordinary recursion is suitable when the depth is known to be modest.

---

## 10. Effects

### 10.1 Two Kinds of Function

A function either computes a value and does nothing else, or it may also affect the outside world. The first kind is *pure*, and its type has `->`. The second is *effectful*, and its type has `=>`.

An effectful function has a name ending in `!`. Since only a name can be called, every effect in a program is marked where it occurs.

```due
[def greet!
 [fn [name: String => Unit]
  ["Hello, " name str-concat print!]
  ["\n" print!]]]
```

An effect cannot be hidden:

```due
; wrong: the body has an effect, but the signature says ->
[def greet
 [fn [name: String -> Unit]
  [name print!]]]
```

### 10.2 The Mark Belongs to Functions

Only effectful functions carry `!`. A value obtained by an effect is an ordinary value.

```due
[def ask!
 [fn [question: String => [String Option]]
  [question print!]
  [def answer [read-line!]]
  answer]]
```

`answer` is not a function, and to call it `answer!` would be an error.

With `std/option` imported as `opt`, a caller may supply a name when none is given:

```due
[["Name: " ask!] "stranger" opt:with-default greet!]
```

Similarly, `[fn greet!]` has no effect. It mentions the function without calling it. An effectful function may be stored, passed and returned, and nothing happens until it is called.

### 10.3 Passing Effectful Functions

`map` and `fold` accept only pure functions. `map!`, `fold!` and `each!` accept effectful ones.

```due
[["Ken" "Dennis" list] [fn greet!] each!]
```

`each!` is used for the effects alone, while `map!` also collects the results. `fold!` carries a value from one element to the next, and so can number the lines it prints:

```due
[def print-numbered!
 [fn [n: Int text: String => Int]
  [n int->string ": " str-concat text str-concat "\n" str-concat print!]
  [n 1 +]]]

[def print-all!
 [fn [texts: [String List] => Int]
  [texts 1 [fn print-numbered!] fold!]]]
```

A parameter that holds an effectful function has a name ending in `!`:

```due
[def twice!
 [fn [action!: [=> Unit] => Unit]
  [action!]
  [action!]]]
```

A pure function may be supplied where a parameter is declared with `=>`, since `=>` permits effects but does not require them. The reverse is not allowed.

### 10.4 Effectful Functions in Records

A field name has no `!`. A function taken from a field must therefore be named before it is called.

```due
[type Handler [run: [String => Unit]]]

[def handle!
 [fn [h: Handler text: String => Unit]
  [def run! [h :run]]
  [text run!]]]

; [[run: [fn print!] Handler] "hi\n" handle!] prints hi
```

### 10.5 Arrangement

Definitions at the top level must be pure. They are initialized first; then `main!` is called, and every effect of the program follows from that call.

A good program keeps most of its work in pure functions and leaves a thin layer of effectful ones around them. The pure part can be understood without asking when it is run.

### 10.6 A Complete Program

This program reads lines until the end of the input, and reports how often each occurred.

```due
[import opt "std/option"]

[def add-one
 [fn [counts: [String Int Dict] text: String -> [String Int Dict]]
  [def old [[counts text dict-get] 0 opt:with-default]]
  [counts text [old 1 +] dict-put]]]

[def read-counts!
 [fn [counts: [String Int Dict] => [String Int Dict]]
  [[read-line!]
   [none ~> counts]
   [[line some] ~> [[counts line add-one] read-counts!]]
   match]]]

[def print-entry!
 [fn [entry: [String Int Pair] => Unit]
  [entry :first ": " str-concat
   entry :second int->string str-concat
   "\n" str-concat print!]]]

[def main!
 [fn [=> Unit]
  [dict-empty read-counts! dict->list [fn print-entry!] each!]]]
```

Given the input

```text
pear
apple
pear
```

it prints

```text
apple: 1
pear: 2
```

The counting is done by `add-one`, which is pure. `read-counts!` supplies it with lines, and carries the dictionary from one round to the next. The last line of the program states the whole plan: begin with nothing, read, list, print.

---

## 11. Numbers and Traps

### 11.1 Integers

An `Int` has 64 bits on every machine. A result that does not fit stops the program. It never becomes a wrong number quietly.

```due
[7 2 /]        ; 3
[-7 2 /]       ; -3
[-7 2 %]       ; -1
```

Division discards the fraction, and the remainder has the sign of the number divided.

### 11.2 Floating Point

Floating-point operators end in a point: `+.`, `*.`, `<.`. The two families do not mix, and a number changes its type only when asked.

```due
[def average
 [fn [sum: Int count: Int -> Float]
  [[sum int->float] [count int->float] /.]]]

; [7 2 average] is 3.5
; [3.9 float->int] is 3
```

Floating-point division by zero does not stop the program; it gives an infinity or NaN. Decimal fractions are approximate:

```due
[0.1 0.2 +. float->string]     ; "0.30000000000000004"
```

For this reason a floating-point literal may not be used as an ordinary pattern. Compare with `<.` and its relatives.

### 11.3 Writing Numbers

| Expression | Result |
|---|---|
| `[42 int->string]` | `"42"` |
| `[100.0 float->string]` | `"100.0"` |
| `[0.000001 float->string]` | `"1.0e-6"` |
| `[1.0e16 float->string]` | `"1.0e+16"` |

The text of a floating-point number is the same on all machines, and identifies a finite number exactly.

### 11.4 Traps

When a program cannot properly continue, it *traps*: it stops, and a diagnostic names the cause. A trap cannot be caught. The common causes are

- integer overflow;
- integer division by zero;
- converting to `Int` a `Float` that is NaN or out of range;
- a failure of input or output;
- exhaustion of storage.

Two more belong to the construction of code, and are mentioned in Chapter 12. The full list is in (Spec 3.4).

A trap is for mistakes and disasters. A failure that can be foreseen should be represented by `Option` or `Result`.

---

## 12. Code as Data

### 12.1 Quoting

A Due program is a tree of lists and atoms. `quote` gives such a tree as a value, of type `Expr`, without evaluating it.

```due
[def sum-code [quote [1 2 +]]]

; [sum-code expr->string] is "[1 2 +]"
```

The value is not 3. It is a list of three nodes. Names within it are not looked up, so `[quote [a b mystery]]` is acceptable even if `mystery` is defined nowhere.

### 12.2 Filling in One Node

A hole is a part of the quotation that is computed.

```due
[def add-code
 [fn [left: Expr right: Expr -> Expr]
  [quote [[left unquote] [right unquote] +]]]]

; [[quote x] [quote [y 2 *]] add-code expr->string]
;   is "[x [y 2 *] +]"
```

Numbers, strings, booleans and `unit` may also be inserted, and become literals:

```due
[def scale-code
 [fn [e: Expr factor: Int -> Expr]
  [quote [[e unquote] [factor unquote] *]]]]

; [[quote x] 10 scale-code expr->string] is "[x 10 *]"
```

A string is inserted as a string. It is never read as code, whatever it contains. To insert an infinity or NaN causes a trap, since neither can be written as a literal.

### 12.3 Filling in Several Nodes

`splice` inserts all the elements of a list of `Expr`, side by side.

```due
[def call-code
 [fn [f: Expr args: [Expr List] -> Expr]
  [quote [[args splice] [f unquote]]]]]

[def three-args [[quote a] [quote b] [quote c] list]]

; [[quote f] three-args call-code expr->string] is "[a b c f]"
```

Remember the difference by the number of nodes: `unquote` inserts one; `splice` inserts any number. If a splice would leave a list with nothing in it, a trap occurs, since Due has no empty list of code.

### 12.4 Quotations Do Not Nest

A `quote` may not appear within another, even in a hole. Give the inner one a name:

```due
[def x-code [quote x]]
[def x-plus-one [quote [[x-code unquote] 1 +]]]
```

### 12.5 Comparing Code

There is no equality operator for `Expr`. Because the text of a tree is determined by the tree, the texts may be compared instead:

```due
[def same-code?
 [fn [a: Expr b: Expr -> Bool]
  [[a expr->string] [b expr->string] str=]]]
```

Spacing, comments and the spelling of numbers do not matter: `[quote 1.50]` and `[quote 1.5]` are the same tree.

---

## 13. Examining Code

### 13.1 Patterns

The notation that builds code also takes it apart.

```due
[def is-sum?
 [fn [e: Expr -> Bool]
  [e
   [[quote [[_ unquote] [_ unquote] +]] ~> true]
   [_ ~> false]
   match]]]

; [[quote [1 2 +]] is-sum?] is true
; [[quote [1 2 *]] is-sum?] is false
```

What is written directly must be present in the code examined. A hole matches whatever is there, and gives it a name if a name is supplied. A final `_` or variable is always needed, since code patterns are not counted when the compiler checks that every case is covered.

Within a quotation, a bare `_` matches only the symbol `_`. To match any node, write `[_ unquote]`.

### 13.2 A Simplifier

The following functions remove additions of zero and multiplications by one, at any depth.

```due
[def simplify-sum
 [fn [a: Expr b: Expr -> Expr]
  [def whole [quote [[a unquote] [b unquote] +]]]
  [whole
   [[quote [[e unquote] 0 +]] ~> e]
   [[quote [0 [e unquote] +]] ~> e]
   [_ ~> whole]
   match]]]

[def simplify-product
 [fn [a: Expr b: Expr -> Expr]
  [def whole [quote [[a unquote] [b unquote] *]]]
  [whole
   [[quote [[e unquote] 1 *]] ~> e]
   [[quote [1 [e unquote] *]] ~> e]
   [_ ~> whole]
   match]]]

[def simplify
 [fn [code: Expr -> Expr]
  [code
   [[quote [[a unquote] [b unquote] +]] ~>
    [[a simplify] [b simplify] simplify-sum]]
   [[quote [[a unquote] [b unquote] *]] ~>
    [[a simplify] [b simplify] simplify-product]]
   [_ ~> code]
   match]]]

[def main!
 [fn [=> Unit]
  [[quote [[y 0 +] [1 z *] +]] simplify expr->string print!]
  ["\n" print!]]]
```

It prints

```text
[y z +]
```

`simplify` works on the parts first, and then hands them to a function that looks for the special cases. The order matters: a part may become zero only after it has been simplified.

Three points deserve attention.

First, matching is by shape. `[[y 0 +] 1 *]` and `[y 0 + 1 *]` compute the same value, but they are different trees. The second is a single list of five nodes, and this simplifier leaves it alone. Code that is to be examined is best written nested.

Second, symbols are compared by spelling. For `+` and the other built-in names this is dependable, since a program may not redefine them.

Third, the simplifier does not replace a product with zero by zero. The other operand might trap, and the replacement would then change what the program does.

### 13.3 Reading Literals

A pattern can recognize a particular number, but not take an unknown number out of a tree. That is done by `int-literal`, which yields `[n some]` for an integer literal and `none` for anything else. There are also `float-literal` and `string-literal`.

With it, one can write a small evaluator for sums and products:

```due
[def combine
 [fn [left: [Int Option] right: [Int Option] op: [Int Int -> Int]
      -> [Int Option]]
  [[first: left second: right Pair]
   [[first: [a some] second: [b some] Pair] ~> [a b op some]]
   [_ ~> none]
   match]]]

[def evaluate
 [fn [code: Expr -> [Int Option]]
  [code
   [[quote [[a unquote] [b unquote] +]] ~>
    [[a evaluate] [b evaluate] [fn +] combine]]
   [[quote [[a unquote] [b unquote] *]] ~>
    [[a evaluate] [b evaluate] [fn *] combine]]
   [_ ~> [code int-literal]]
   match]]]

; [[quote [[2 3 +] 4 *]] evaluate] is [20 some]
; [[quote [x 1 +]] evaluate] is none
```

Nothing in the language executed that code. `evaluate` is an ordinary function that walks over a tree, and it understands only what it was written to understand.

### 13.4 Matching Several Nodes

`splice` in a pattern collects any number of adjacent nodes. This function changes the name of the function called:

```due
[def modernize
 [fn [code: Expr -> Expr]
  [code
   [[quote [[args splice] old-name]] ~>
    [quote [[args splice] new-name]]]
   [_ ~> code]
   match]]]

; [[quote [1 2 old-name]] modernize expr->string]
;   is "[1 2 new-name]"
```

Each list in a pattern may contain at most one `splice`, so that there is only one way to divide the nodes.

---

## 14. Programs That Write Programs

### 14.1 The Method

A running program cannot execute an `Expr`. It can write one out, and the result can be compiled like any other source. A code generator is therefore an ordinary program, run before the compiler.

### 14.2 A Generator

This program writes a module of size constants and one conversion function.

```due
[type Entry [name: Expr value: Int]]

[def entries
 [[name: [quote kib] value: 1024 Entry]
  [name: [quote mib] value: 1048576 Entry]
  list]]

[def constant-ast
 [fn [entry: Entry -> Expr]
  [quote [def [[entry :name] unquote] [[entry :value] unquote]]]]]

[def scaler-ast
 [fn [name: Expr factor: Int -> Expr]
  [quote
   [def [name unquote]
    [fn [k: Int -> Int]
     [k [factor unquote] *]]]]]]

[def print-code!
 [fn [code: Expr => Unit]
  [code expr->string print!]
  ["\n" print!]]]

[def main!
 [fn [=> Unit]
  [def names [entries [fn :name] map]]
  [[quote [export [[names splice] to-kib]]] print-code!]
  [entries [fn constant-ast] map [fn print-code!] each!]
  [[quote to-kib] 1024 scaler-ast print-code!]]]
```

Its output is

```text
[export [kib mib to-kib]]
[def kib 1024]
[def mib 1048576]
[def to-kib [fn [k: Int -> Int] [k 1024 *]]]
```

Save the output in a file, and it is a module.

### 14.3 Remarks

The table is ordinary data, and the functions that turn it into code are pure. Only `print-code!` and `main!` have effects.

The names `kib` and `mib` are quoted, because there they are data. A name cannot be made from a string.

`expr->string` does not check that the tree is a sensible program. If the table contained the same name twice, the generator would write both definitions, and the compiler would reject the second. Such mistakes in generated code are found, but found later.

The output is plain text that can be read, compared and kept. When a generator misbehaves, look first at what it wrote.

---

## 15. Modules

### 15.1 Offering Names

A module says what it offers by `export`. Suppose the following is the module `lib/geometry`:

```due
[export [Point origin distance-sq]]

[type Point [x: Float y: Float]]

[def origin [x: 0.0 y: 0.0 Point]]

[def distance-sq
 [fn [p1: Point p2: Point -> Float]
  [def dx [p1 :x p2 :x -.]]
  [def dy [p1 :y p2 :y -.]]
  [[dx dx *.] [dy dy *.] +.]]]
```

Names not exported are private. Exporting a type exports its constructors and fields as well. `Point` must be exported here, because it occurs in the types of the other two.

A module that is only used by others needs no `main!`.

### 15.2 Using Them

There are two ways to import. The first gives the whole module a prefix:

```due
[import geo "lib/geometry"]

[def start [x: 3.0 y: 4.0 geo:Point]]

[def main!
 [fn [=> Unit]
  [start geo:origin geo:distance-sq float->string print!]
  ["\n" print!]]]
```

It prints `25.0`.

The second takes particular names as they stand:

```due
[import [Point distance-sq] "lib/geometry"]
```

A prefix shows where a name comes from, and prevents collisions between modules. `std/option` and `std/result` both export `and-then`, and are therefore best imported with prefixes. Importing by name is convenient for a few names used often.

The colon has three uses, told apart by its position:

| Written | Meaning |
|---|---|
| `x:` | a label |
| `:x` | fetch a field |
| `geo:origin` | a name from a module |

A field never takes a prefix. Write `[geo:origin :x]`: first name the value, then fetch the field.

### 15.3 Arrangement

Modules may not import one another in a circle. If two seem to need each other, the part they share belongs in a third.

Each module is initialized once, after those it imports, however many others import it.

Paths beginning with `std/` belong to the language. How any other path leads to a file is decided by the implementation.

---

## Appendix A. Common Mistakes

| Written | Trouble | Write instead |
|---|---|---|
| `[+ 1 2]` | operator first | `[1 2 +]` |
| `[n-1 f]` | `n-1` is one name | `[n 1 - f]` |
| `[x:Int -> Int]` in a signature | no space after the label | `[x: Int -> Int]` |
| `[result]` for a value | attempts a call | `result` |
| `[none]` | `none` is a value, not a function | `none` |
| `[n 1 <= [true ~> ...] ... match]` | target is not one expression | `[[n 1 <=] [true ~> ...] ... match]` |
| `[a b + list]` | elements are not separate | `[[a b +] list]` |
| `[xs double map]` | calls `double` | `[xs [fn double] map]` |
| `[5 [3 make-adder]]` | nothing is called | name the function, then call it |
| `[1 2.0 +]` | mixed types | `[[1 int->float] 2.0 +.]` |
| `[[read-line!] print!]` | the line may be absent | examine the `Option` first |
| `[def line! [read-line!]]` | the result is not an effectful function | `[def line [read-line!]]` |
| `[xs [fn print!] map]` | effect in a pure position | `[xs [fn print!] each!]` |
| `[def d dict-empty]` | key type unknown | a function that states the type |
| `[p geo:x]` for a field | a field takes no prefix | `[p :x]` |
| `[]` | not permitted | `nil` or `dict-empty` |

---

## Appendix B. Choosing a Construct

| To do this | Use |
|---|---|
| examine a value and choose | `match` |
| examine two values together | `match` on a `Pair` |
| transform every element | `map`, or `map!` with effects |
| select elements | `filter` |
| combine elements | `fold`, or `fold!` with effects |
| act on every element | `each!` |
| visit every entry of a dictionary | `dict->list`, then the above |
| repeat until something holds | a tail call |
| represent an absent value | `Option` |
| represent an expected failure | `Result` |
| join steps that may fail | `and-then` |
| group values under names | a record |
| copy a record with changes | `update` |
| represent one of several kinds | a type with alternatives |
| insert one node in code | `unquote` |
| insert several nodes in code | `splice` |
| take a number out of code | `int-literal` or `float-literal` |
| write out code | `expr->string` and `print!` |

---

## Appendix C. Exercises

1. Write an expression for (a + b) × (c + d), first nested and then flat.
2. Why is `[def g double]` an error, and what should be written?
3. Write `maximum`, which returns the largest element of a list of integers, or `none` if the list is empty.
4. Write `count-down!`, which prints the integers from `n` down to 1, one to a line, in bounded stack space.
5. In which of these is the call to `f` a tail call, if each is the last expression of a function? (a) `[x 1 + f]` (b) `[[x f] 1 +]` (c) `[x f g]`
6. Write `double-values`, which takes a dictionary of type `[String Int Dict]` and returns one in which every value is doubled.
7. What does this print?

   ```due
   [[quote [1.50   "a" ; a remark
            x]] expr->string print!]
   ```

8. Extend `simplify` so that it also replaces `[e 0 -]` by `e`.
9. Does `simplify` change `[quote [y 0 + 1 *]]`? Explain.
10. Is this program valid? If so, what happens when it runs?

    ```due
    [def unused [1 0 /]]
    [def main! [fn [=> Unit] ["hi\n" print!]]]
    ```

### Answers

1. `[[a b +] [c d +] *]` and `[a b + c d + *]`.

2. A bare function name is not a value. Write `[def g [fn double]]`.

3. Using `larger` from Section 5.2:

   ```due
   [def maximum
    [fn [xs: [Int List] -> [Int Option]]
     [xs
      [nil ~> none]
      [[h t cons] ~> [t h [fn larger] fold some]]
      match]]]
   ```

4. The recursive call comes last.

   ```due
   [def count-down!
    [fn [n: Int => Unit]
     [[n 1 <]
      [true ~> unit]
      [false ~>
       [n int->string print!]
       ["\n" print!]
       [n 1 - count-down!]]
      match]]]
   ```

5. Only (a). In (b) an addition remains to be done. In (c) the tail call is to `g`.

6. Turn the dictionary into pairs, change each pair, and turn them back.

   ```due
   [def double-values
    [fn [table: [String Int Dict] -> [String Int Dict]]
     [table dict->list
      [fn [entry: [String Int Pair] -> [String Int Pair]]
       [entry second: [entry :second double] update]] map
      list->dict]]]
   ```

7. `[1.5 "a" x]`. The tree contains neither spacing nor comments, and the number is written in its shortest form.

8. Add a branch to `simplify` before the last, and a function to serve it:

   ```due
   [[quote [[a unquote] [b unquote] -]] ~>
    [[a simplify] [b simplify] simplify-difference]]
   ```

   ```due
   [def simplify-difference
    [fn [a: Expr b: Expr -> Expr]
     [b
      [[quote 0] ~> a]
      [_ ~> [quote [[a unquote] [b unquote] -]]]
      match]]]
   ```

9. No. It is one list of five nodes, and every code pattern in `simplify` describes a list of three.

10. It is valid. Top-level definitions are initialized before `main!` is called, so the program traps with a division by zero and prints nothing. The compiler may warn of this, but may not reject the program.

---

## Appendix D. Contracts

A function may be accompanied by others that state what it expects and what it promises. They are ordinary pure functions, recognized by their names.

```due
[def quotient
 [fn [a: Int b: Int -> Int]
  [a b /]]]

[def quotient-requires
 [fn [a: Int b: Int -> Bool]
  [a 0 >= b 0 > and]]]

[def quotient-ensures
 [fn [a: Int b: Int result: Int -> Bool]
  [a [result b *] - [a b %] =]]]
```

`quotient-requires` says what the caller must see to. `quotient-ensures` receives the arguments and the result, and says what must be true of them. A third function, whose name ends in `-decreases`, may give a measure by which recursion is shown to end.

A separate tool, the verifier, may attempt to prove that the promises are kept and that no trap can occur (Spec B). A compiler need not provide it, and the program means the same without it. Even then the contracts are useful: they can be read, and they can be called in tests.

