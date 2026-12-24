# The Due Programming Language -- Version 1.0

## 0. Introduction

Due is a small, statically typed language with explicit effects. Its programs are trees, and the same notation serves for programs and for data describing programs. It is intended to be read and written by people and machines alike.

The language rests on five ideas.

**The syntax is the tree.** A program consists of atoms and bracketed lists. The structure written is the structure read. There are no abbreviations, and nothing is expanded by the reader.

**Declarations come first; actions come last.** A declaration says what something is, and begins with a declaration word. An action computes something now, and ends with the word that does the work.

```due
[def area [3 4 *]]
```

Here `def` declares, and `*` acts. The value of `area` is 12.

**One shape serves throughout.** A thing is defined, constructed and matched in the same shape. If `[T some]` defines an alternative, `[42 some]` constructs it and `[v some]` matches it. The same holds for records, and for code treated as data.

**Computation proceeds from value to value.** An operation takes the values before it and leaves a value for what follows. A `match` chooses a computation by examining a value. Repetition is the continuation of a computation by a function call.

**Purity is the default.** A function with effects has `=>` in its type and `!` at the end of its name. To obtain a function is not to call it.

Each form has one meaning. There are no implicit conversions of data, no overloaded operators and no shadowed names.

### 0.1 Notation and Status

Blocks marked `due` contain source text. Blocks marked `text` contain grammar or other descriptive notation. Some examples are fragments and use names defined elsewhere.

A *static error* must be reported before the program runs. The static errors are those stated in this specification, and no others. A *trap* stops a running program (Section 3.4).

Sections 1 to 12 and Appendix A define the language. Sections 13 to 15 and Appendices B to E are informative.

In the defining sections, *must* and *may not* state requirements, *may* grants permission, and *should* gives advice. In the informative parts, *must* repeats a requirement of the defining sections or states a condition without which a tool would be incorrect.

---

## 1. Lexical Conventions

### 1.1 Source Text

Source text is encoded in UTF-8; invalid UTF-8 is a static error. A byte order mark at the very beginning of a file is ignored.

*White space* consists of space (U+0020), tab (U+0009), line feed (U+000A) and carriage return (U+000D). A *newline* is a line feed. Line endings are not otherwise converted.

Outside strings and comments, any other control character and any non-ASCII character is a static error. For full-width brackets, semicolons, colons, quotes and spaces, the diagnostic should suggest the ASCII equivalent. A compiler should warn of bidirectional control characters within strings and comments, since they can make source text appear other than it is.

The only structural delimiters are `[` and `]`. The empty list `[]` is not permitted.

A semicolon begins a comment, which extends to the end of the line. A semicolon inside a string is an ordinary character.

A *word* is a maximal run of characters containing no white space, bracket, double quote or semicolon. White space is needed only to separate adjacent words. Each word must belong, as a whole, to one of the classes below.

| Word | Reading |
|---|---|
| `1abc` | static error, not a number followed by a name |
| `n-1` | one name, not a subtraction |
| `-5` | an integer literal |
| `--5` | static error |
| `2.0+.` | static error; a space is missing |

When an unknown name contains `-`, `>` or `=`, the diagnostic should mention the possibility of a missing space.

### 1.2 Reserved Words

| Class | Words | Position |
|---|---|---|
| Declaration | `import` `export` `type` `def` `fn` `quote` | first in a list |
| Action | `match` `list` `dict` `update` `unquote` `splice` | last in a list |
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
| QualifiedSym | module alias, `:`, and a symbol | `math:sin` `geo:Point` `log:write!` |
| ParamLabel | function parameter label | `x:` `action!:` |
| FieldLabel | record field label | `x:` |
| FieldSym | name preceded by `:` | `:x` |

```text
lower        ::= "a" ... "z"
upper        ::= "A" ... "Z"
letter       ::= lower | upper
digit        ::= "0" ... "9"
name         ::= lower (letter | digit | "-" | ">" | "=" | "?")*
operator     ::= ("+" | "-" | "*" | "/" | "%" | "=" | "<" | ">" | "!" | ".")+
ValueSym     ::= name | operator
EffectSym    ::= name "!"
TypeSym      ::= upper (letter | digit)+
TypeVar      ::= upper
QualifiedSym ::= name ":" (ValueSym | EffectSym | TypeSym)
ParamLabel   ::= name "!"? ":"
FieldLabel   ::= name ":"
FieldSym     ::= ":" name
Int          ::= "-"? digit+
Float        ::= "-"? digit+ "." digit+ (("e" | "E") ("+" | "-")? digit+)?
```

A reserved word, `true`, `false` or `unit` may not stand for *name* anywhere in this grammar. An operator may not end in `!`. The markers `->`, `=>` and `~>` are not operators. A `-` standing alone is subtraction.

The position of the colon decides the class of a word:

| Colon | Class | Example |
|---|---|---|
| at the end | label | `x:` |
| at the beginning | field access | `:x` |
| in the middle | qualified name | `math:sin` |

A word contains at most one colon. White space is therefore required between a label and a word that follows it: `x: y` is a label and a name, while `x:y` is a qualified name. When the alias in a qualified name is unknown, the diagnostic should mention the possibility of a missing space.

A word such as `x:` is a ParamLabel in a function signature and a FieldLabel in a record. A parameter label ends in `!` only when it names an effectful function; a field label never contains `!`.

### 1.4 Strings

A string is a sequence of Unicode scalar values enclosed in double quotes. The escapes are `\"`, `\\`, `\n` and `\t`; any other escape is a static error. A string literal may not contain an unescaped newline. All other characters, including control characters, stand for themselves.

---

## 2. Structure

### 2.1 Trees

```text
Node ::= Atom | [ Node+ ]
```

Every program is a sequence of Nodes. Not every sequence of Nodes is a program; the remaining rules are given in Appendix A.

### 2.2 Recognizing a Form

Structure is recognized before meaning is determined. Look first at the beginning of the list. If there is no declaration word there, look at the end.

| Test | Form |
|---|---|
| first element is a declaration word | that declaration |
| last element is `match`, `list`, `dict` or `update` | that action |
| last element is a type name | record construction |
| last element is a value name, effect name or FieldSym | application |
| otherwise | static error |

The names may be qualified. No knowledge of types is needed to recognize a form. Whether an application is valid is decided afterwards, by the types of its elements.

This table applies to definitions and expressions. Types, signatures, patterns and branches occur only where the grammar calls for them. `unquote` and `splice` occur only within `quote`.

### 2.3 Application

An operator follows its operands.

```due
[a b +]            ; a + b
[a b + c *]        ; (a + b) * c
[a [b c *] +]      ; a + (b * c)
[a b c f]          ; f(a, b, c)
```

Operators such as `+` are names like any others and have no precedence. Each consumes completed operands, not a fixed number of preceding words.

### 2.4 Calls and Function Values

| Form | Meaning |
|---|---|
| `f` within an application | call `f` |
| `[f]` | call `f` with no arguments |
| `[fn f]` | the function `f` as a value |
| `[fn :x]` | access to field `x` as a function value |
| bare function name elsewhere | static error |
| `x`, not a function | the value of `x` |
| `[x]`, where `x` is not a function | static error |

```due
[xs [fn double] map]
[xs 0 [fn +] fold]
[points [fn :x] map]
```

These rules depend on the type of a name, not on how it was introduced. A parameter or local name of function type is also called when it appears in an application, and must be written `[fn f]` or `[fn action!]` to be passed as a value.

A constructor without payload is a value, not a function of no arguments. It is written `none`; `[none]` is a static error.

Brackets are never used merely for grouping.

Only a name of function type, standing in an application, causes a call. A function value produced by a computation is a value like any other. It is not called merely because it is a function, whether it comes from a nested list, a field, a `match` or another call. To call it, first give it a name.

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

Rule 2 applies alike to built-in, defined and imported functions, constructors with a payload, parameters and pattern variables.

For `[a b + c *]`:

| Element | Stack afterwards |
|---|---|
| `a` | `a` |
| `b` | `a, b` |
| `+` | `a+b` |
| `c` | `a+b, c` |
| `*` | `(a+b)*c` |

Checking follows the same course with types in place of values. A function of type `[T1 ... Tn -> R]` takes a stack of types `S T1 ... Tn` to `S R`. One of type `[T1 ... Tn => R]` does the same and contributes an effect.

Too few operands, too many results, or an operand of the wrong type is a static error. Thus `[1 2 3 +]` has the form of an application but is an error, since both `1` and `5` would remain.

Whether a name denotes a function is decided by the static type of its binding. A name whose type is a type variable is treated as an ordinary value. The type of a pattern variable is that known once the target of the `match` has been checked.

### 3.3 Order

Arguments are taken in the order of the signature, so `[a b -]` means `a - b`.

Subexpressions are evaluated from left to right. Each nested list has its own stack. All function arguments are evaluated before the call, including those of `and` and `or`. Only `match` evaluates some of its parts and not others.

### 3.4 Traps

A trap terminates the program. It is not an effect and cannot be caught. The causes are these.

| Cause | Occasion | Section |
|---|---|---|
| `integer-overflow` | result of `+`, `-`, `*` or `/` out of range | 9.1 |
| `division-by-zero` | `/` or `%` with a zero divisor | 9.1 |
| `float-conversion` | `float->int` of NaN or a value out of range | 9.4 |
| `non-finite-literal` | infinity or NaN inserted into code | 12.2 |
| `empty-splice` | a splice that leaves an empty list | 12.2 |
| `io-failure` | failure of input or output | 9.6 |
| `resource-exhaustion` | no storage or stack remains | 11 |

There are no others.

Failures that a program is expected to handle should be represented by `Option` or `Result`.

---

## 4. Declarations

### 4.1 `def`

```text
[def name expression]
```

```due
[def x 10]
[def y [x 2 *]]
[def show! [fn print!]]
```

A `def` evaluates its content once each time it is reached, and binds the result to the name. This holds whatever the content may be. The `def` produces no value itself, and may appear only at the top level of a module or within a sequence (Section 6).

A name may not be redefined in the same scope or in an enclosed one. Built-in names belong to the outermost scope. Scopes that do not enclose one another may use the same names. A qualified name may not be defined.

A name spelled as an operator may be defined like any other. Constructors, parameters, pattern variables and module aliases must be ordinary names.

### 4.2 `type`

```text
[type TypeHead definition]
```

A product type has named fields.

```due
[type Point [x: Float y: Float]]
[type [T Tagged] [tag: String value: T]]
```

A sum type has alternatives, each introduced by a constructor.

```due
[type Color [red green blue]]
[type Shape [[Float circle] [Float Float rect]]]
```

Definition, construction and pattern have one shape:

| Use | With payload | Without payload | Record |
|---|---|---|---|
| Definition | `[T some]` | `none` | `[type Point [x: Float y: Float]]` |
| Construction | `[42 some]` | `none` | `[x: 3.0 y: 4.0 Point]` |
| Pattern | `[v some]` | `none` | `[x: a y: b Point]` |

The following types are built in and may not be redefined.

```due
[type [T Option] [none [T some]]]
[type [T E Result] [[T ok] [E err]]]
[type [A List] [nil [A [A List] cons]]]
[type [A B Pair] [first: A second: B]]
```

They have no privileges beyond being present: their construction and matching follow from these definitions. The basic types and `Dict` (Section 7.1) are also built in and may not be redefined.

Types are defined only at the top level of a module, and are visible throughout it. They may be recursive, and several types may refer to one another.

The parameters of a type must be distinct, and every type variable in the definition must be among them. A type must be given exactly as many arguments as it has parameters; `[Int Int List]` is a static error.

### 4.3 `fn`

An `fn` expression produces a function value. It does not call the function. It has three forms.

| Form | Produces |
|---|---|
| `[fn signature body]` | a new function |
| `[fn f]` | an existing function |
| `[fn :x]` | the function that selects a field |

**A new function** is given by a signature and a body:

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

**An existing function** is obtained by name:

```due
[fn double]
[fn math:sin]
```

The name may be any visible name, qualified or not, whose static type is a function type.

**A field selector** is a function of one record:

```due
[points [fn :x] map]
```

Its type is `[R -> F]`, where `R` is a record type and `F` is the type of the field. `R` must be determined by the context, as described in Section 7.3.

### 4.4 `import` and `export`

```due
[import [sin cos] "lib/math"]
[import math "lib/math"]
[export [distance Point]]
```

These appear only at the top level of a module. Modules may not depend on one another in a cycle.

**Paths.** The mapping from an import path to a module is defined by the implementation. Paths that lead to the same source file denote one module, with one set of types and one initialization. Paths beginning with `std/` are reserved for modules defined by this specification (Section 9.7). The paths beginning with `lib/` in the examples are illustrative.

**Import by name.** The first form makes the listed names visible as they stand. Importing a type in this way also imports its constructors. A constructor may not be listed by itself, in an import or an export. It is a static error if a name so introduced is already visible.

**Import by alias.** The second form makes every exported name of the module available with the alias as a prefix, and introduces no unqualified name.

```due
[import math "lib/math"]
[import geo "lib/geometry"]

[def height [0.5 math:sin]]
[def start [x: 3.0 y: 4.0 geo:Point]]
```

- An alias is not a value. It has meaning only before the colon of a qualified name.
- Aliases have a namespace of their own. An alias may be spelled like a value, but two aliases in one module must differ.
- An alias is visible only in the module that declares it, and is not exported.
- A module may be imported in both ways. Both names then denote the same thing.
- A qualified name may be used wherever a reference to a value, function, constructor or type is allowed. It may not be used where a name is introduced, nor in an `export`.

**Export.** Only names defined in the module may be exported. There may be several `export` declarations, but a name may be listed only once. Exporting a type also exports its constructors and fields. A type defined in the module must be exported if it occurs in the type of an exported value or in the definition of an exported type.

**Fields.** A field name is never qualified, because it is resolved from the type of the record. This holds even if the name of that type has not been imported.

```due
[start :x]                 ; a field of a local value
[geo:unit-point :x]        ; a field of an imported value
[order :customer :name]    ; nested fields
```

Selecting a module member is part of naming; selecting a field is a computation.

A type is identified by its definition, not by the name through which it is reached. Types defined separately are different even if they are spelled alike.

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

A `match` examines a value and evaluates the body of the first branch whose pattern agrees with it. The same rules serve every type.

```due
[[n 0 >]
 [true ~> "positive"]
 [false ~> "not positive"]
 match]

[opt
 [none ~> 0]
 [[v some] ~> v]
 match]

[p
 [[x: a y: b Point] ~> [a b +.]]
 match]
```

The target is a single expression. A computed target therefore has its own brackets.

| Pattern | Examples |
|---|---|
| Literal | `0` `true` `"yes"` |
| Wildcard | `_` |
| Variable | `n` |
| Variant | `none` `[v some]` `[h t cons]` `[r geo:circle]` |
| Record | `[x: px y: _ Point]` `[x: px y: _ geo:Point]` |
| Code | `[quote [[a unquote] 0 +]]` |

The rules are these.

- Patterns may be nested. A record pattern must mention every field exactly once, in any order.
- The name of a visible constructor is a constructor pattern. A qualified name in a pattern must denote a constructor or, at the end of a record pattern, a record type. Any other name binds a new variable, and may not shadow an existing one.
- A variable may be bound only once in a pattern.
- A floating-point literal may not be used as a pattern, except within a code pattern.
- Branches are tried from top to bottom, and only the selected branch is evaluated.
- All branches must have the same type.
- A branch is always written with `~>`. Its effects belong to the enclosing function.

**Coverage.** The branches together must cover every value of the target's type. No branch may be redundant, that is, already covered by those before it. Coverage follows from the structure of the type:

| Type | Forms to be covered |
|---|---|
| `Unit` | `unit` |
| `Bool` | `true` and `false` |
| sum type | one form for each constructor, with its payload |
| product type | one form, with its fields |
| `Int`, `String` | each literal, and the remaining values |
| any other type | no separate forms |

A variable or `_` covers every value of its type. The remaining values of `Int` and `String`, and the values of types without separate forms, can be covered in no other way. The components of a payload or record are covered by the same rules, and several branches may cover a form between them:

```due
[type Flags [a: Bool b: Bool]]

[flags
 [[a: true b: _ Flags] ~> 1]
 [[a: false b: true Flags] ~> 2]
 [[a: false b: false Flags] ~> 3]
 match]
```

Coverage is judged from the patterns and type definitions alone. It does not consider whether a value of some form could ever be constructed.

A code pattern is tested in the ordinary way when the program runs, but contributes nothing to coverage. A `match` that uses code patterns therefore needs a variable or `_` as well. A branch containing a code pattern is redundant only if the branches before it cover every value that the pattern would admit if each code pattern in it were replaced by `_`.

### 5.2 `list` and `dict`

```due
[1 2 3 list]
["a" 1 "b" 2 dict]
```

These words collect every element before them in the list. Each element is a separate expression, so a computed element has its own brackets: `[[a b +] c list]`.

Elements are evaluated from left to right. The elements of a list must have one type, as must the keys of a dictionary, and likewise its values. If a key is repeated, the last value is kept; a compiler should warn if the repeated keys are literals.

Neither form may be empty. The empty list is `nil`; the empty dictionary is `dict-empty`.

### 5.3 Records

```due
[x: 3.0 y: 4.0 Point]   ; construction
[pt :x]                 ; access
[p1 :x p2 :x -.]        ; access within an application
[pt x: 10.0 update]     ; a changed copy
```

In a construction, each field must be given exactly once. Fields may appear in any order and are evaluated in the order written. Each label is followed by one expression, as in `[x: [a b +.] y: 0.0 Point]`.

`update` yields a new record that agrees with its target except in the fields given. The target is not altered.

```due
[pt x: [pt :x 1.0 +.] update]
[order customer: [[order :customer] name: "Ken" update] update]
```

- The target is a single expression whose record type must be known. It is evaluated first, and then the fields in the order written.
- At least one field must be given, and none more than once. Each must belong to the record type.
- The result has the same type as the target. In particular, an update may not change the type arguments of a polymorphic record.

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

The value of any other expression in the sequence is discarded, whatever its type. A compiler should warn when the discarded expression is pure.

### 6.1 Standard Layout

- A declaration word shares a line with its name or signature.
- Each item of a sequence begins a new line, and closing brackets follow the last item.
- The target of a `match`, each branch, and the closing `match]` begin separate lines.
- A function or branch whose body is one short expression may be written on a single line.

Layout has no effect on meaning.

---

## 7. Types

### 7.1 Type Expressions

The basic types are `Int`, `Float`, `Bool`, `String`, `Unit` and `Expr`. `Dict` is a built-in type with two parameters, whose representation is not visible.

```due
[Int List]
[String Int Dict]
[Int String Result]
[[Int List] Option]
[geo:Point List]
[Int Int -> Int]
[String => Unit]
[-> Int]
[=> String]
```

Nested types must be bracketed.

The key type of a dictionary must be `Int`, `Bool` or `String`. A program may not abstract over it: a type variable may not be written as a key type, and a key type may not be identified with a variable of a signature. Only the signatures of the built-in dictionary operations do so.

### 7.2 Typing and Effects

Every expression has a type and an effect. The effect is either *pure* or *effectful*.

Effects arise from calls. A value has no effect by being constructed, stored, passed or returned, even if it is an effectful function:

```due
[fn print!]              ; pure
[[fn print!] list]       ; pure
["hello" print!]         ; effectful
```

A call is effectful if the type of the function called has `=>`. An expression is effectful if evaluating it may execute an effectful call. Effects therefore propagate from every subexpression that may be evaluated:

- the arguments of an application, and the calls it makes;
- the items of a sequence;
- the elements of a list or dictionary, and the fields of a record;
- the target and the fields of an `update`;
- the target of a `match` and the bodies of all its branches, although only one branch is evaluated;
- the expressions in the `unquote` and `splice` holes of a `quote`, but not its other contents.

An `fn` expression is itself pure; the effect of its body is recorded in the function's type.

Purity concerns effects only. A pure expression may still trap or fail to terminate.

### 7.3 Checking

Each name has one type, and each operation one signature. The number and types of arguments must agree with the signature, and the result of a function body must agree with the declared return type.

Where this specification requires types to agree or to be the same, they must be identical once type variables have been instantiated. The only exception is given in Section 7.6.

The type arguments of a polymorphic name are determined from the whole of the expression in which it is used, and may be fixed by what comes later:

```due
[dict-empty "apple" 3 dict-put]
[nil [1 2 list] list]
```

A field, by contrast, is resolved in the direction of reading. For `:x`, the record type must be known from the operand before it. For `[fn :x]`, it is taken from the type expected where the form stands:

- for an argument, the type of the parameter, after the arguments before it in the signature have been considered;
- for the result of a function or the value of a field, the declared type.

```due
[points [fn :x] map]       ; the type of points determines the record
[def get-x [fn :x]]        ; static error: the record type is unknown
```

Where the context is insufficient, write the function in full:

```due
[def get-x
 [fn [p: Point -> Float]
  [p :x]]]
```

The type of a definition does not depend on its later uses. All type errors are static errors.

### 7.4 Polymorphism

Due has rank-one parametric polymorphism. Type variables in a signature are implicitly universally quantified.

```due
[def identity
 [fn [x: A -> A]
  x]]
```

**Within the function**, a type variable of the signature stands for an arbitrary type and is fixed. The body may not assume anything about it:

```due
[def bad
 [fn [x: A -> A]
  [x 1 +]]]                ; static error
```

A type variable in an inner function refers to the variable of the same name in an enclosing function, if there is one. Parameters and pattern variables are not polymorphic within their scope.

**At each use**, a polymorphic name is instantiated afresh. This includes recursive calls, since the signature is already complete.

**Instantiation does not change the computation.** It determines the types of values, not what is done with them. In `identity`, `x` is a value and is returned. It remains so in `[[fn print!] identity]`, whose result is the function `print!`. Nothing is called but `identity`, and the expression is pure.

**In a definition**, a type variable is *undetermined* if checking the content neither fixes it nor identifies it with a variable of an enclosing signature. For any `def`, top-level or local:

- If the content is pure, the undetermined variables in its type are generalized. After `[def empty nil]`, the name `empty` may be used as a list of any type.
- If the content is effectful, an undetermined variable in its type is a static error.

A variable that remains undetermined within an expression but does not occur in its type is harmless, since no result can depend on it. It is not an error.

The key type of a dictionary is an exception to all of the above. It is never generalized, and must be determined. Thus `[def d dict-empty]` is a static error. An empty dictionary may be used directly where its type is known, or given a type by a function:

```due
[def no-stock
 [fn [-> [String Int Dict]]
  dict-empty]]
```

### 7.5 Effects and Names

```due
[def greet!
 [fn [name: String => Unit]
  ["Hello, " print!]
  [name print!]
  ["\n" print!]]]
```

If the body of a function is effectful, its signature must use `=>`. A function whose body is pure may also be declared with `=>`; its type is then effectful, and calls to it are treated as such.

A binding whose type is a `=>` function must have a name ending in `!`. No other binding may have such a name. The rule applies to definitions, parameters and pattern variables, and is decided by the type of the binding where it is introduced. A parameter whose type is a type variable is therefore not marked, whatever it is later given. A qualified name keeps the mark, as in `log:write!`.

Record field names do not carry `!`. An effectful function taken from a record must be bound to a name ending in `!` before it can be called.

As a result, every effectful call is marked where it occurs.

### 7.6 Pure Functions in Effectful Positions

The type `[T => R]` permits effects; it does not require them. A function of type `[T -> R]`, with any number of parameters, may therefore be supplied where a type written with `=>` is declared for:

- a parameter of the function being called;
- the result of a function;
- a record field, in construction or `update`, or the payload of a constructor.

Neither the function nor its behaviour is changed. The reverse is not permitted.

Only the outermost arrow may differ. The parameter and result types must be identical, and the relation does not extend into function types, lists or any other type.

What matters is the type as declared. If the declaration has only a type variable, the relation does not apply, even when that variable has already been fixed. Suppose `opt` has type `[[Int => Unit] Option]` and `ignore` has type `[Int -> Unit]`:

```due
[xs [fn ignore] each!]              ; valid: declared as [A => Unit]
[opt [fn ignore] opt:with-default]  ; static error: declared as T
```

For the same reason, the branches of a `match` and the elements of a list may not mix the two kinds of function. A pure function is made effectful by writing it so:

```due
[[fn [n: Int => Unit] [n ignore]] [fn show!] list]
```

### 7.7 Higher-order Effects

```due
[def twice!
 [fn [action!: [=> Unit] => Unit]
  [action!]
  [action!]]]
```

A function is either pure or effectful; its effect does not vary with its arguments. Where both forms of an operation are provided, they have separate names, such as `map` and `map!`.

---

## 8. Modules and Recursion

### 8.1 Modules

A module consists of `import`, `export`, `type` and `def` declarations. Its top-level names are visible throughout the module.

Top-level definitions must be pure. They are initialized when the program starts, before `main!` is called.

**Between modules.** Each module is initialized once, after the modules it imports. Those are initialized in the order in which its `import` declarations appear, each preceded by its own imports in the same way.

**Within a module.** A *function definition* is one whose content is directly a new function, given by a signature and a body. It needs no initialization. Every other definition is a *computed definition*, even if its value is a function. In particular, `[def g [fn f]]` is a computed definition: it obtains a function but does not introduce one.

A computed definition depends on every other computed definition to which its content refers, either directly or through the bodies of function definitions to which it refers, and so on. A reference counts whether or not it would be evaluated. No computed definition may depend on itself, directly or indirectly.

At each step, the definition initialized next is the first in the text whose dependencies have all been initialized.

```due
[def a [b f]]
[def f [fn [x: Int -> Int] [x c +]]]
[def b 1]
[def c 2]
```

Here `a` depends on `b` and, through `f`, on `c`. The order is `b`, `c`, `a`.

Function definitions that refer to one another do not in themselves form a cycle. Names within quoted data are not references, but those within its holes are:

```due
[def p [quote q]]              ; valid
[def q [quote p]]

[def r [fn s]]                 ; static error: no function is introduced
[def s [fn r]]
```

A trap during initialization terminates the program before `main!` is called.

### 8.2 Recursion

In a function definition, the name being defined is visible in the function's body.

Top-level functions may be mutually recursive. The compiler collects their signatures before checking their bodies. Local functions may call themselves but may not be mutually recursive.

### 8.3 Tail Calls

Repetition in Due is the continuation of a computation by a function call. The model is complete only if such a call may be repeated without limit, and this section guarantees that it may.

*Tail position* is defined as follows.

1. The last expression of a function body is in tail position.
2. If a `match` is in tail position, the last expression of each branch is in tail position.
3. If an application is in tail position, a function call made by its last operator is a *tail call*.

The target of a `match`, the arguments of a function, the elements of a list, dictionary or record, the target and fields of an `update`, and all but the last expression of a sequence are not in tail position.

A tail call continues the computation in place of the current call. **Every conforming implementation must guarantee the following.**

- Any number of successive tail calls uses a bounded amount of call stack. The bound does not depend on the number of calls, and no growing chain of call records may be kept elsewhere.
- The guarantee covers self-recursion, mutual recursion, calls between modules and calls through function values. It covers pure and effectful functions alike.
- The guarantee does not depend on the level of optimization. Debugging builds are not exempt.
- Tail calls preserve the order of evaluation and of effects.

The guarantee concerns calls, not data. A function that builds a list by tail calls uses storage for the list, but not for the calls.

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

An effectful repetition, which ends at `quit` or at the end of the input:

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

In `[n [n 1 - f] *]` the call to `f` is not a tail call, since a multiplication remains to be done. Such recursion is legal, but its use of the stack may grow with depth.

### 8.4 Program Entry and Exit

A program is formed from a main module, named to the compiler, and the modules it imports. The main module must define `main!` with type `[=> Unit]`; otherwise there is a static error. `main!` need not be exported. A module compiled for use by others needs no `main!`.

```due
[def main!
 [fn [=> Unit]
  ["Name: " print!]
  [[read-line!]
   [none ~> unit]
   [[name some] ~> [name greet!]]
   match]]]
```

Execution consists of initialization followed by a call of `main!`. When `main!` has returned and all output has been delivered, the program ends with a status that indicates success. When a trap occurs, it ends with a status that indicates failure, and a diagnostic naming the cause is written to the standard error, never to the standard output. The numerical values of the statuses and the wording of the diagnostic are defined by the implementation.

---

## 9. Built-in Operations

### 9.1 Numbers

| Type | Representation | Range and precision |
|---|---|---|
| `Int` | 64-bit two's complement | -9223372036854775808 to 9223372036854775807 |
| `Float` | IEEE 754 binary64 | about 1.797693e308 in magnitude; 15 to 17 significant digits |

Representations and results are the same on all machines.

The two types have the same size, but neither contains the other:

| Quantity | Value |
|---|---|
| Every integer is exact in `Float` up to | 2^53 = 9007199254740992 in magnitude |
| Largest `Int` | 2^63 - 1, which is not a `Float` |
| Largest `Float` below 2^63 | 2^63 - 1024 = 9223372036854774784 |
| Least positive normal `Float` | about 2.225074e-308 |
| Least positive `Float` | about 4.940656e-324 |

For `Int`:

- A literal out of range is a static error. Leading zeros have no significance, and `-0` is `0`.
- Overflow in `+`, `-`, `*` or `/` causes a trap. Values do not wrap around.
- `/` truncates towards zero. The result of `%` has the sign of the dividend.
- `/` and `%` trap when the divisor is zero.
- Dividing the least integer by `-1` traps; the corresponding remainder is `0`.

For `Float`:

- A literal denotes the binary64 value nearest to the decimal number written, with ties to even. It is rounded once. `-0.0` denotes negative zero. A literal that rounds to infinity is a static error.
- Operations round to nearest, with ties to even.
- Every operation is rounded to binary64. Extended precision and fused multiply-add may not be substituted.
- Subnormal numbers are preserved and may not be replaced by zero.
- Division by zero and overflow yield infinities or NaN according to IEEE 754. They do not trap.
- Zeros of opposite sign are equal under `=.`. If either operand is NaN, `!=.` yields `true` and all other comparisons yield `false`.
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

Two strings are equal if they consist of the same Unicode scalar values in the same order. No normalization is applied. String patterns and dictionary keys use the same equality.

### 9.4 Conversions

| Name | Type | Remarks |
|---|---|---|
| `int->float` | `[Int -> Float]` | nearest `Float`, ties to even; never traps |
| `float->int` | `[Float -> Int]` | truncates towards zero; may trap |
| `int->string` | `[Int -> String]` | decimal, without leading zeros; `-` before a negative number |
| `float->string` | `[Float -> String]` | see below |
| `expr->string` | `[Expr -> String]` | see Section 12.4 |

`int->float` may round when the magnitude exceeds 2^53. The largest `Int` becomes 2^63, so converting it to `Float` and back causes a trap.

`float->int` succeeds exactly when its argument `x` satisfies -2^63 <= x < 2^63. The upper bound is strict. NaN, infinities and all other values cause a trap. Both zeros yield `0`.

`float->string` uses the fewest significant decimal digits that identify the value uniquely among binary64 numbers. If several such decimals exist, it uses the one nearest the value; if two are equally near, the one whose last digit is even.

Let the result be `d.ddd` times ten to the power `e`, with a non-zero leading digit. If `e` is at least -5 and less than 16, positional notation is used. Otherwise the form is `d.ddde+N` or `d.ddde-N`, with no leading zeros in `N`. At least one digit always follows the point. Zero is written `0.0` or `-0.0`. The text of a finite value, read as a literal, denotes the same value.

The remaining values are written `inf`, `-inf` and `nan`. These are not literals.

| Value | Text |
|---|---|
| 25 | `25.0` |
| 0.1 | `0.1` |
| 10^15 | `1000000000000000.0` |
| 10^16 | `1.0e+16` |
| 10^-5 | `0.00001` |
| 10^-6 | `1.0e-6` |
| largest finite | `1.7976931348623157e+308` |
| least positive | `5.0e-324` |
| negative zero | `-0.0` |

### 9.5 Collections

| Name | Type |
|---|---|
| `map` | `[[A List] [A -> B] -> [B List]]` |
| `filter` | `[[A List] [A -> Bool] -> [A List]]` |
| `fold` | `[[A List] B [B A -> B] -> B]` |
| `map!` | `[[A List] [A => B] => [B List]]` |
| `each!` | `[[A List] [A => Unit] => Unit]` |
| `fold!` | `[[A List] B [B A => B] => B]` |
| `dict-empty` | `[K V Dict]` |
| `dict-get` | `[[K V Dict] K -> [V Option]]` |
| `dict-put` | `[[K V Dict] K V -> [K V Dict]]` |
| `dict-remove` | `[[K V Dict] K -> [K V Dict]]` |
| `dict->list` | `[[K V Dict] -> [[K V Pair] List]]` |
| `list->dict` | `[[[K V Pair] List] -> [K V Dict]]` |

`dict-empty` is a value; the others are functions. Collections are immutable.

**Lists.** The results of the list operations, and the order of their calls, are those of the following definitions.

```due
[def map-meaning
 [fn [xs: [A List] f: [A -> B] -> [B List]]
  [xs
   [nil ~> nil]
   [[h t cons] ~> [[h f] [t [fn f] map-meaning] cons]]
   match]]]

[def filter-meaning
 [fn [xs: [A List] keep: [A -> Bool] -> [A List]]
  [xs
   [nil ~> nil]
   [[h t cons] ~>
    [[h keep]
     [true ~> [h [t [fn keep] filter-meaning] cons]]
     [false ~> [t [fn keep] filter-meaning]]
     match]]
   match]]]

[def fold-meaning
 [fn [xs: [A List] acc: B step: [B A -> B] -> B]
  [xs
   [nil ~> acc]
   [[h t cons] ~> [t [acc h step] [fn step] fold-meaning]]
   match]]]

[def each-meaning!
 [fn [xs: [A List] action!: [A => Unit] => Unit]
  [xs
   [nil ~> unit]
   [[h t cons] ~>
    [h action!]
    [t [fn action!] each-meaning!]]
   match]]]
```

`map!` and `fold!` correspond to `map` and `fold`, with `=>` in place of `->`. The definitions give meaning, not method: the call stack used by the built-in operations themselves may not grow with the length of the list.

**Dictionaries.** `dict-get` yields `none` if the key is absent. `dict-put` adds a key or replaces its value. `dict-remove` yields an equivalent dictionary if the key is absent.

`dict->list` yields one pair for each key, in ascending order of keys. Integers are ordered by value; `false` precedes `true`; strings are ordered lexicographically by Unicode scalar value. The order does not depend on how the dictionary was built.

`list->dict` keeps the last value given for a repeated key. An empty list yields an empty dictionary.

A dictionary is traversed by means of the list operations:

```due
[def total-stock
 [fn [stock: [String Int Dict] -> Int]
  [stock dict->list [fn :second] map 0 [fn +] fold]]]
```

An effectful traversal may carry a value from one element to the next:

```due
[def print-numbered!
 [fn [n: Int text: String => Int]
  [n int->string ": " str-concat text str-concat "\n" str-concat print!]
  [n 1 +]]]

[def print-all!
 [fn [texts: [String List] => Int]
  [texts 1 [fn print-numbered!] fold!]]]
```

### 9.6 Input and Output

| Name | Type |
|---|---|
| `print!` | `[String => Unit]` |
| `read-line!` | `[=> [String Option]]` |

`print!` writes its argument to the standard output, encoded in UTF-8, and adds nothing.

An implementation may hold output in a buffer. It must deliver all output of earlier `print!` calls:

- before the program waits for further input;
- before the program ends normally;
- before a trap terminates the program. After `resource-exhaustion` or `io-failure`, this is required only so far as it is possible.

`read-line!` reads the next line of the standard input.

- A line is ended by a newline, which is not included in the result. A carriage return is an ordinary character.
- If characters remain but no newline follows them, they form the last line.
- An empty line yields `["" some]`.
- If no characters remain, the result is `none`, and so is that of every later call.

A failure of input or output causes a trap. Input that is not valid UTF-8 is such a failure, and so is a failure to deliver buffered output after `main!` returns. If output cannot be delivered while another trap is being reported, the cause remains that of the first trap.

```due
[def count-lines!
 [fn [n: Int => Int]
  [[read-line!]
   [none ~> n]
   [[_ some] ~> [[n 1 +] count-lines!]]
   match]]]
```

### 9.7 Standard Modules for `Option` and `Result`

Every implementation must provide the following two modules. They are ordinary Due and require no support from the compiler. Each exports the names it defines. Since some names occur in both, the modules are normally imported by alias.

`std/option`:

```due
[def and-then
 [fn [o: [T Option] next: [T -> [U Option]] -> [U Option]]
  [o
   [none ~> none]
   [[v some] ~> [v next]]
   match]]]

[def and-then!
 [fn [o: [T Option] next!: [T => [U Option]] => [U Option]]
  [o
   [none ~> none]
   [[v some] ~> [v next!]]
   match]]]

[def map-some
 [fn [o: [T Option] f: [T -> U] -> [U Option]]
  [o
   [none ~> none]
   [[v some] ~> [v f some]]
   match]]]

[def with-default
 [fn [o: [T Option] default: T -> T]
  [o
   [none ~> default]
   [[v some] ~> v]
   match]]]

[def to-result
 [fn [o: [T Option] error: E -> [T E Result]]
  [o
   [none ~> [error err]]
   [[v some] ~> [v ok]]
   match]]]
```

`std/result`:

```due
[def and-then
 [fn [r: [T E Result] next: [T -> [U E Result]] -> [U E Result]]
  [r
   [[v ok] ~> [v next]]
   [[e err] ~> [e err]]
   match]]]

[def and-then!
 [fn [r: [T E Result] next!: [T => [U E Result]] => [U E Result]]
  [r
   [[v ok] ~> [v next!]]
   [[e err] ~> [e err]]
   match]]]

[def map-ok
 [fn [r: [T E Result] f: [T -> U] -> [U E Result]]
  [r
   [[v ok] ~> [v f ok]]
   [[e err] ~> [e err]]
   match]]]

[def map-err
 [fn [r: [T E Result] f: [E -> F] -> [T F Result]]
  [r
   [[v ok] ~> [v ok]]
   [[e err] ~> [e f err]]
   match]]]
```

Since an operator follows its operands, successive steps are written one after another without nesting:

```due
[import res "std/result"]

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

[def quarter
 [fn [n: Int -> [Int String Result]]
  [n check-positive
   [fn halve] res:and-then
   [fn halve] res:and-then]]]
```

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

The environment is immutable. The result of `[3 make-adder]` is a function value and is not called. `add3` is a computed definition, and is initialized before `eight`.

Storage is managed by the implementation, not by the programmer. This specification prescribes neither the method nor the time at which storage is reclaimed. It does not assume a garbage collector.

Whatever method is used, it may not weaken the guarantee of Section 8.3. Storage that the continuing computation cannot reach may not be kept merely because a tail call has been made.

An implementation may perform an `update` in place if the target cannot be used again. The difference is not observable.

---

## 11. Execution

The observable behaviour of a program consists of:

- its effects and their order, including the delivery of output required by Section 9.6;
- whether it terminates;
- whether it ends normally or by a trap and, if by a trap, the cause.

Initialization is part of the execution of the program.

A compiler may reorder computations or perform them in parallel, provided that the observable behaviour is that of the sequential evaluation described in Sections 3, 5, 6 and 8. If several computations would trap, the cause is that of the first in sequential order.

A computation whose result is not used may be omitted only if it is effect-free and has been established neither to trap nor to run forever. Purity alone is not sufficient.

A compiler may omit a check for a trap if it has established that the trap cannot occur. It may warn that a trap is certain, but may not reject the program on that ground. Thus `[def unused [1 0 /]]` is a valid definition, and causes a trap when the program is initialized.

`resource-exhaustion` stands apart from the other causes. The point at which it occurs, if at all, may vary between implementations and machines, and an optimization may change it. The preceding rules on omission and order do not take it into account. This does not relax the stack guarantees of Sections 8.3 and 9.5.

---

## 12. Code as Data

### 12.1 `quote`

```due
[3 4 +]            ; a computation
[quote [3 4 +]]    ; a tree
```

The value of a `quote` is a tree of type `Expr`. The parts written directly are data: they are not evaluated or type-checked, their names are not resolved, and the effects written in them do not occur. A qualified name is a single symbol. Reserved words other than `quote`, `unquote` and `splice` may appear as data.

An `Expr` consists of lists, symbols and literals. A literal is known by its type and value, not its spelling, so `[quote 001]` and `[quote 1]` are the same tree. Comments and layout are not part of a tree.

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
- An `Expr` is inserted as it is. Its contents are not examined or evaluated.
- A value of any other permitted type becomes a literal node. A string becomes a string literal; it is not parsed as code.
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

Since no tree contains an empty list, the pattern `[quote [[xs splice]]]` matches every list and no atom, and `xs` is then never `nil`. In `[quote [f [xs splice]]]`, by contrast, `xs` may be `nil`.

### 12.4 Writing Code as Text

`expr->string` converts an `Expr` to source text. The text is determined completely by the tree:

- The elements of a list are separated by one space, with no space inside the brackets.
- Symbols are written as spelled.
- Integers are written as by `int->string`, and floating-point numbers as by `float->string`.
- Strings are enclosed in double quotes. The double quote, backslash, newline and tab are written as escapes; other characters stand for themselves.
- `true`, `false` and `unit` are written as such.
- No newline is added.

Reading the text again yields the same tree.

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

### 12.5 Reading Literals

| Name | Type |
|---|---|
| `int-literal` | `[Expr -> [Int Option]]` |
| `float-literal` | `[Expr -> [Float Option]]` |
| `string-literal` | `[Expr -> [String Option]]` |

Each yields the value of a literal node of its own type, and `none` for any other node. Nothing is evaluated or converted: `[[quote 1] float-literal]` is `none`, and so is `[[quote [1 2 +]] int-literal]`. `string-literal` yields the contents of the string, without quotes or escapes.

Booleans and `unit` need no such operation, since the code patterns `[quote true]`, `[quote false]` and `[quote unit]` suffice.

The following function folds the addition of two integer literals. It leaves large operands alone, so that the program performing the folding cannot itself trap.

```due
[def small?
 [fn [n: Int -> Bool]
  [n -4611686018427387904 >= n 4611686018427387903 <= and]]]

[def fold-add
 [fn [e: Expr -> Expr]
  [e
   [[quote [[a unquote] [b unquote] +]] ~>
    [[first: [a int-literal] second: [b int-literal] Pair]
     [[first: [x some] second: [y some] Pair] ~>
      [[x small? y small? and]
       [true ~> [quote [[x y +] unquote]]]
       [false ~> e]
       match]]
     [_ ~> e]
     match]]
   [_ ~> e]
   match]]]
```

### 12.6 Limits

An `Expr` is pure data. It carries no environment and no binding identity; only a function value does so.

An `Expr` cannot be executed by the program that holds it, and a program has no control over the compiler.

An `Expr` cannot contain `quote`, `unquote` or `splice`. A generated program therefore cannot itself use quotation.

A compiler may fold constants and perform similar optimizations, but may not change observable behaviour or perform effects during compilation.

---

## 13. A Complete Program

```due
[import res "std/result"]

[type Point [x: Float y: Float]]

[def distance-sq
 [fn [p1: Point p2: Point -> Float]
  [def dx [p1 :x p2 :x -.]]
  [def dy [p1 :y p2 :y -.]]
  [[dx dx *.] [dy dy *.] +.]]]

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

[def quarter
 [fn [n: Int -> [Int String Result]]
  [n check-positive
   [fn halve] res:and-then
   [fn halve] res:and-then]]]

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

[def show-quarter!
 [fn [n: Int => Unit]
  [[n quarter]
   [[q ok] ~> [q int->string print-line!]]
   [[why err] ~> [why print-line!]]
   match]]]

[def show-entry!
 [fn [entry: [String Int Pair] => Unit]
  [entry :first ": " str-concat
   entry :second int->string str-concat
   print-line!]]]

[def origin [x: 0.0 y: 0.0 Point]]
[def corner [x: 3.0 y: 4.0 Point]]
[def raised [corner y: 5.0 update]]
[def total [[1 2 3 4 list] process-numbers]]
[def stock ["pear" 3 "apple" 5 dict]]
[def my-code [[quote [10 20 *]] double-ast]]

[def main!
 [fn [=> Unit]
  [["Ken" "Dennis" list] [fn greet!] each!]
  [origin corner distance-sq float->string print-line!]
  [origin raised distance-sq float->string print-line!]
  [total int->string print-line!]
  [12 show-quarter!]
  [6 show-quarter!]
  [stock dict->list [fn show-entry!] each!]
  [stock dict->list [fn :second] map 0 [fn +] fold int->string print-line!]
  [my-code expr->string print-line!]]]
```

Its output is:

```text
Hello, Ken
Hello, Dennis
25.0
34.0
14
3
not even
apple: 5
pear: 3
8
[[10 20 *] [10 20 *] +]
```

---

## 14. Design Rules

### 14.1 The Language

1. The bracketed list is the only compound structure. It is recognized without knowledge of types.
2. A declaration begins with its word; an action ends with its word or operator.
3. A named definition consists of a declaration word, a name and a content, in that order.
4. Types are defined, constructed and matched in one shape. Code is constructed and matched in one shape.
5. All values are examined by `match`, under rules that follow from the structure of their types.
6. All calls follow one rule, whatever the origin or spelling of the function.
7. In an application, a function name is a call. `[fn f]` is a value. Producing a function never calls it.
8. The operand stack is not visible to the program.
9. Function bodies and branches are sequences.
10. Effects are declared by `=>` and marked by `!` at the call.
11. Instantiating a type variable never changes what a program does.
12. `Int` and `Float` occupy 64 bits and mean the same thing everywhere.
13. All tail calls run in bounded stack space.
14. Code may be built, examined and written out as data, but not executed.
15. A module prefix is part of a name; a field access is an action. The two are never combined in one word.
16. The methods of an implementation introduce no distinctions into the language. Verification, optimization and storage management do not change the meaning of a program.

### 14.2 Evolution

1. No new form may duplicate what an existing form expresses.
2. What ordinary types and functions can express belongs in a module, not in the language.
3. A rule should follow from the structure of a type, not from its name.
4. A new feature must be justified by a complete program that cannot reasonably be written without it.
5. Because names may not be shadowed, a new built-in name can invalidate an existing program. New operations are therefore added to modules under `std/`, and not to the built-in names, until the next major version.
6. A new export does not affect programs that import by name or by alias, and may be added at any time.
7. An incompatible change should cause a static error in the programs it affects, not a silent change of meaning.

---

## 15. Scope of Version 1.0

### 15.1 Deliberate Limits

These follow from the design and are not expected to change.

- Data is converted only by a named operation.
- A name has one meaning throughout its scope.
- The reader expands nothing, and a program cannot extend the syntax.
- A program cannot execute an `Expr` or act during compilation.
- There is one distinction of effect: pure or effectful.
- Storage and scheduling are not under the control of the program.

### 15.2 Outside This Version

These are not provided. Whether they should be is a question for the rules of Section 14.2.

| Area | Not provided |
|---|---|
| Text | names outside ASCII; further string escapes |
| Strings | length, division, searching or examination of characters; conversion to numbers |
| Types | type aliases; constraints on type variables; updates that change a type argument |
| Input and output | files; command arguments; writing to the standard error; choice of exit status; recovery from failure |
| Code | reading strings into `Expr`; making symbols from strings; code that itself contains `quote` |
| Modules | renaming of individual names; export of imported names; types exported without their constructors and fields |

---

## Appendix A. Syntax Summary

In this summary `[` and `]` stand for themselves. The symbols `+`, `*`, `?`, `|` and parentheses belong to the notation, and comments begin with a semicolon. The classes of atoms are defined in Section 1.3. The nonterminal `Expression` should not be confused with the type `Expr`.

```text
Module     ::= Top+
Top        ::= Import | Export | TypeDef | Def

; Atoms
Atom       ::= Literal | ValueSym | EffectSym | TypeSym | TypeVar
             | QualifiedSym | ParamLabel | FieldLabel | FieldSym
             | ReservedWord
Literal    ::= Int | Float | StringLiteral | true | false | unit

; Declarations
Import     ::= [ import [ Name+ ] StringLiteral ]
             | [ import Alias StringLiteral ]
Export     ::= [ export [ Name+ ] ]
TypeDef    ::= [ type TypeHead TypeBody ]
Def        ::= [ def DefName Expression ]
Fn         ::= [ fn Signature Sequence ]
             | [ fn (ValueRef | EffectRef) ]
             | [ fn FieldSym ]
Quote      ::= [ quote Code ]

; Actions
Match      ::= [ Expression Branch+ match ]
List       ::= [ Expression+ list ]
Dict       ::= [ (Expression Expression)+ dict ]
Record     ::= [ (FieldLabel Expression)+ TypeRef ]
Update     ::= [ Expression (FieldLabel Expression)+ update ]
Apply      ::= [ (Expression | Operator)* Operator ]
Operator   ::= ValueRef | EffectRef | FieldSym

; Expressions
Expression ::= Literal | ValueRef
             | Fn | Quote
             | Match | List | Dict | Record | Update | Apply
Sequence   ::= (Def | Expression)* Expression
Branch     ::= [ Pattern BranchArrow Sequence ]

; Names introduced
Alias      ::= name
Name       ::= ValueSym | EffectSym | TypeSym
DefName    ::= ValueSym | EffectSym
Variable   ::= name | EffectSym
ConsName   ::= name

; Names referred to
ValueRef   ::= ValueSym  | Alias:ValueSym
EffectRef  ::= EffectSym | Alias:EffectSym
TypeRef    ::= TypeSym   | Alias:TypeSym
ConsRef    ::= ConsName  | Alias:ConsName

; Types
TypeHead   ::= TypeSym | [ TypeVar+ TypeSym ]
TypeBody   ::= [ (FieldLabel Type)+ ] | [ Variant+ ]
Variant    ::= ConsName | [ Type+ ConsName ]
Type       ::= TypeRef | TypeVar
             | [ Type+ TypeRef ]
             | [ Type* FunctionArrow Type ]
Signature  ::= [ (ParamLabel Type)* FunctionArrow Type ]

; Arrows
FunctionArrow ::= -> | =>
BranchArrow   ::= ~>

; Code and patterns
Code       ::= Atom
             | [ Expression unquote ]
             | [ (Code | [ Expression splice ])+ ]
Pattern    ::= Literal | _ | Variable
             | ConsRef
             | [ Pattern+ ConsRef ]
             | [ (FieldLabel Pattern)+ TypeRef ]
             | [ quote CodePat ]
CodePat    ::= Atom
             | [ Hole unquote ]
             | [ (CodePat | [ Hole splice ])+ ]
Hole       ::= name | _
```

A qualified name is one word, with no space around the colon.

In `Code` and `CodePat`, an Atom may not be `quote`, `unquote` or `splice`. The latter two appear only as the last element of a hole. A list ending in one of them is always read as a hole.

Some distinctions depend on more than the grammar:

- In an application, whether a ValueRef is an operand or an operator is decided by its static type.
- A ValueRef of function type is not an Expression by itself (Section 2.4).
- In a pattern, a name standing alone is a ConsRef if it denotes a visible constructor, and otherwise a Variable.

---

## Appendix B. Verification

This appendix describes an optional tool. A compiler need not provide it, and a program has the same meaning whether or not it is used.

### B.1 Contracts

A contract is written as ordinary pure functions, associated with a top-level function `f` by name:

| Name | Parameters | Result | Meaning |
|---|---|---|---|
| `f-requires` | those of `f` | `Bool` | what the caller must ensure |
| `f-ensures` | those of `f`, then its result | `Bool` | what `f` ensures on return |
| `f-decreases` | those of `f` | `Int` | a measure that proves termination |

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

No syntax is added. Contracts are parsed, resolved and type-checked like any other code, and may be called in tests.

- Each part is optional. An absent `f-requires` or `f-ensures` is taken to be true.
- Parameters correspond by position. Their types must agree with those of `f`, apart from the names of type variables. The verifier reports a mismatch as an error.
- The names have special meaning only to the verifier. If a name has one of these endings but no corresponding function exists in the module, the verifier gives a warning and treats the definition as an ordinary function.
- Only pure functions whose names are not operators can have contracts. A contract function does not itself have a contract, though the functions it calls may.
- `and` and `or` evaluate both operands. A condition that is meaningful only when another holds must be written with `match`.

### B.2 Obligations

For each function the verifier assumes `f-requires` and attempts to prove that:

1. no operation in the body traps, `resource-exhaustion` excepted;
2. the precondition of every function called is satisfied;
3. `f-ensures` holds of the result.

The contract functions must not trap either. This is to be proved of `f-requires` for all arguments, of `f-decreases` for arguments satisfying `f-requires`, and of `f-ensures` for such arguments and the actual result.

After a call, the verifier may use the callee's `ensures`, provided its `requires` has been proved. This applies to recursive calls as well, where the contract serves as the induction hypothesis.

Without a proof of termination, the result is *partial* correctness: if the function returns, its result satisfies the contract. Such a contract may be used only on a path that has passed the call. It may not be stated as a general truth about the function, since a function that never returns satisfies any contract, even a contradictory one.

To prove termination, `f-decreases` must be non-negative on entry. At each call from `f` to `g` within a group of mutually recursive functions, including the case where `g` is `f`, the value of `g-decreases` for the arguments of the call must be strictly less than that of `f-decreases` on entry to `f`. The verifier may also accept recursion on a component of a matched value.

Contract functions, and the functions they call, must be proved to terminate.

### B.3 Translation to SMT-LIB

| Due | SMT-LIB |
|---|---|
| `Int` | `Int`, with explicit range conditions; or 64-bit vectors with overflow conditions |
| `Float` | `(_ FloatingPoint 11 53)`, rounding mode `RNE` |
| `Bool` | `Bool` |
| sum and product types | `declare-datatypes` |
| `match` | conditional terms |
| non-recursive function | definition, or expansion at the call |
| recursive function | uninterpreted function, constrained by its contract as Section B.2 allows |

Four points need care.

- SMT-LIB integers are unbounded. The range of every arithmetic result must be stated as an obligation, or overflow will be missed.
- SMT-LIB `div` and `mod` do not truncate towards zero. For `b` other than zero, `[a b /]` is translated as

  ```text
  (ite (>= a 0) (div a b) (- (div (- a) b)))
  ```

  and `[a b %]` as `a` minus `b` times that quotient.
- In the translation of `%`, the quotient is a mathematical integer and carries no range obligation. The remainder of the least integer by `-1` is `0` and does not trap.
- `Float` may not be translated to `Real`, which has neither rounding nor NaN.

Higher-order functions, `Expr` and non-linear arithmetic may lie beyond the solver. A tool may treat an unknown function as uninterpreted, but may not assume that it satisfies an unstated property.

### B.4 Results

The verifier negates each obligation and asks the solver for a solution.

| Solver | Report |
|---|---|
| `unsat` | proved |
| `sat` | possibly false, with a candidate counterexample |
| `unknown` or time limit | not proved |

*Not proved* must never be reported as *proved*. Because calls are represented by their contracts, a candidate counterexample may be spurious. The tool should confirm it by running the function where possible.

If the condition `[a 0 >=]` were removed from `quotient-requires` and `[b 0 >]` weakened to `[b 0 !=]`, a counterexample to the absence of overflow would be `a = -9223372036854775808`, `b = -1`.

### B.5 Use by the Compiler

A compiler may omit a run-time check that has been proved unnecessary. A proof that relies on `f-requires` holds only for callers that establish it. The check may therefore be omitted only if:

- every call is known and has been verified, including calls through function values and from other modules; or
- a separate, checked version is used for all other callers.

A proof of partial correctness does not permit an unused call to be removed, since the call might not terminate (Section 11).

The solver, the translation and the compiler are all trusted. A proof is valid only for the source, contracts and tool versions from which it was made, and a stored result should record them.

---

## Appendix C. Notes on Compiling to C11

This appendix is advice to implementers. Other methods are equally acceptable if they give the behaviour defined in Sections 1 to 12. Several operations defined in Due are undefined or implementation-defined in C11.

The language version should be given to the C compiler explicitly, since the default varies. GCC 15, for example, compiles as C23 with GNU extensions unless told otherwise.

### C.1 Types

`Int` is represented by `int64_t` and `Float` by a `double` in binary64 format.

Unsigned types should not be used to represent `Int`. If `int64_t` and `uint64_t` are mixed on common machines, the signed operand is converted to unsigned, so that `(int64_t)-1 < (uint64_t)1` is false.

A polymorphic function may call itself at a new type each time, so the number of instances is not always finite. Producing a separate C function for each instance is therefore not sufficient by itself; a uniform representation is needed for the remaining cases.

### C.2 Conversions

| Conversion | Behaviour in C11 | Required treatment |
|---|---|---|
| `double` to `int64_t`, out of range or NaN | undefined | test first |
| `double` to `uint64_t`, truncated value negative or too large | undefined | test first; do not use as a shortcut |
| `int64_t` to `double` | exact, or rounded | ensure rounding to nearest, ties to even |
| `uint64_t` to `double` | exact, or rounded | `UINT64_MAX` becomes 2^64 |
| `uint64_t` to `int64_t`, too large | implementation-defined | test against `INT64_MAX` first |
| `int64_t` to `uint64_t` | modulo 2^64 | not an `Int` conversion |

The test for `float->int` is:

```c
static int64_t due_float_to_int(double x) {
    if (!(x >= -0x1p63 && x < 0x1p63))
        due_trap("float-conversion");
    return (int64_t)x;
}
```

NaN fails both comparisons and so traps. The test `x <= (double)INT64_MAX` is wrong: `INT64_MAX` rounds up to 2^63, and the test admits a value that is out of range.

An unsigned value received from a C library, such as a `size_t`, must be compared with `INT64_MAX` before it is converted.

### C.3 Integer Arithmetic

Signed overflow is undefined in C. It must be detected before the operation, not from its result. In these functions `due_trap` does not return.

```c
static int64_t due_add(int64_t a, int64_t b) {
    if ((b > 0 && a > INT64_MAX - b) ||
        (b < 0 && a < INT64_MIN - b))
        due_trap("integer-overflow");
    return a + b;
}

static int64_t due_sub(int64_t a, int64_t b) {
    if ((b > 0 && a < INT64_MIN + b) ||
        (b < 0 && a > INT64_MAX + b))
        due_trap("integer-overflow");
    return a - b;
}

static int64_t due_mul(int64_t a, int64_t b) {
    int overflow = 0;
    if (a > 0) {
        if (b > 0) overflow = a > INT64_MAX / b;
        else       overflow = b < INT64_MIN / a;
    } else if (a < 0) {
        if (b > 0) overflow = a < INT64_MIN / b;
        else       overflow = b < INT64_MAX / a;
    }
    if (overflow) due_trap("integer-overflow");
    return a * b;
}

static int64_t due_div(int64_t a, int64_t b) {
    if (b == 0) due_trap("division-by-zero");
    if (a == INT64_MIN && b == -1) due_trap("integer-overflow");
    return a / b;
}

static int64_t due_rem(int64_t a, int64_t b) {
    if (b == 0) due_trap("division-by-zero");
    if (b == -1) return 0;
    return a % b;
}
```

In `due_mul`, the divisor is chosen so that `INT64_MIN` is never divided by `-1`. Where available, `ckd_mul` of C23 or `__builtin_mul_overflow` of GCC and Clang is usually faster, and there are corresponding operations for addition and subtraction.

The case of `-1` in `due_rem` is necessary because `INT64_MIN % -1` is undefined in C. The least integer should be written `INT64_MIN`, since `-9223372036854775808` is the negation of a constant that does not fit in `int64_t`.

### C.4 Floating-point Arithmetic

- The C implementation must follow IEEE 754 for infinities, NaN and division by zero.
- `FLT_EVAL_METHOD` must be 0. Other values permit extra precision.
- Contraction into fused multiply-add must be disabled. Some compilers ignore `#pragma STDC FP_CONTRACT OFF` and need an option such as `-ffp-contract=off`.
- Options such as `-ffast-math`, and modes that flush subnormals to zero, may not be used.
- Constants should be written in hexadecimal notation, or with 17 significant digits.
- `printf` with `%.17g` does not implement `float->string`: it does not give the shortest form, and its decimal point depends on the locale.

### C.5 Order and Calls

C does not specify the order in which function arguments are evaluated. Operands that may trap or have effects must first be stored in temporaries, in Due order.

C11 does not guarantee tail calls. Self-recursion may become a loop; the general case requires a trampoline or an equivalent method, at every level of optimization.

GCC 15 and Clang offer an extension that asserts a tail call. It is applied to a `return` statement:

```c
__attribute__((musttail)) return f(a, b);
```

- The compiler reports an error if it cannot make the tail call. Some targets may not support tail calls at all, and success may depend on the level of optimization or on the types of caller and callee. Another method is needed wherever the attribute fails.
- The lifetime of the caller's local variables may end before the call. Arguments and environments may not be passed as pointers to them.

A C compiler may assume that certain loops without side effects terminate. A pure Due function that runs forever must not be removed on that ground. In C11 the assumption does not apply to a loop whose controlling expression is a constant, such as `for (;;)`.

For the same reason, generated functions should not be given the attributes `pure` or `const` of GCC and Clang unless they have been proved to terminate without a trap. The purity of Section 7.2 is a weaker property.

### C.6 Strings and Output

- A Due string may contain U+0000. Its length must be stored, not found by `strlen`.
- For valid UTF-8, comparing strings as unsigned bytes gives the order required by `dict->list`.
- If standard output is buffered by `stdio`, call `fflush(stdout)` before a read that may wait for input, before exit and in `due_trap`, and check for failure. It is unnecessary when the next line is already in the program's own input buffer.
- Standard streams should be in binary mode on systems that would otherwise convert line endings.

### C.7 Storage

- A local recursive function refers to itself. If that reference is stored in its own environment, a cycle results, and reference counting alone will not release it. The cycle can be avoided by obtaining the reference from the closure being called instead of storing it.
- Under reference counting, references held by the current call must be released or transferred before a tail call, since nothing remains afterwards to release them.
- Releasing a long list by a recursive C function may exhaust the stack. Release should be iterative.

---

## Appendix D. The Typed Tree

A compiler should be able to write out the program after type checking, for use by editors, verifiers and other tools. This output is called the *typed tree*. It describes the program and is not another source language.

Each expression node carries:

| Item | Contents |
|---|---|
| `form` | the form, such as `apply`, `match` or `update` |
| `span` | file, and starting and ending positions in the source |
| `type` | the type, with every type variable instantiated or named |
| `effect` | `pure` or `effectful` |
| `tail-call` | whether the node is a tail call, not merely in tail position |

**Types** are written as Due source text, spaced as in Section 12.4, such as `"[Int List]"`.

**Positions** give the line and then the column. Both are counted from 1, and columns are counted in Unicode scalar values. The ending position is that of the first character after the node. File names are relative to a root directory chosen when the compiler is run.

**Applications.** An application with several operators is written as nested `apply` nodes, one for each. The outermost has the span of the whole list. Each of the others extends from its first operand, if any, to its operator. The operator carries a span of its own.

**References**, including operators, identify their definitions. The item `binding` is `builtin`, `module` or `local`. A built-in or module reference carries the module, with aliases resolved, and the name. A local reference carries the name and the span at which it was introduced.

In addition:

- each use of a polymorphic name carries its type arguments, with a fresh variable name for any that is undetermined;
- each field access, including `[fn :x]`, carries its record type;
- each operation that may trap carries the possible causes, named as in Section 3.4, and any proof that they cannot occur;
- each function carries its signature and the names of its contract functions.

An implementation may add the points at which storage is released. These depend on its method of storage management and are not portable.

The recommended encoding is JSON. An `Int` value should be written as a string, since many JSON readers convert numbers to binary64 and lose precision above 2^53. The `type` of a literal distinguishes it from a string literal. For `[x 2 *]`, beginning at line 3, column 2, where `x` was introduced at line 2, column 6:

```json
{
  "form": "apply",
  "span": {"file": "demo.due", "start": [3, 2], "end": [3, 9]},
  "type": "Int",
  "effect": "pure",
  "tail-call": true,
  "operator": {
    "span": {"file": "demo.due", "start": [3, 7], "end": [3, 8]},
    "binding": "builtin",
    "module": "builtin",
    "name": "*"
  },
  "traps": [{"cause": "integer-overflow", "proved-absent": false}],
  "operands": [
    {
      "form": "reference",
      "span": {"file": "demo.due", "start": [3, 3], "end": [3, 4]},
      "type": "Int",
      "effect": "pure",
      "tail-call": false,
      "binding": "local",
      "name": "x",
      "introduced": {"file": "demo.due", "start": [2, 6], "end": [2, 8]}
    },
    {
      "form": "literal",
      "span": {"file": "demo.due", "start": [3, 5], "end": [3, 6]},
      "type": "Int",
      "effect": "pure",
      "tail-call": false,
      "value": "2"
    }
  ]
}
```

The output should state the version of its format. The same source, compiler version and options must produce the same output.

---

## Appendix E. Conformance Examples

These examples test the rules in combination. They are not a complete test suite. Definitions shown together belong to one module, and expressions stand where an expression is allowed.

### E.1 Definitions

A function passes through a polymorphic function unchanged and uncalled. This is valid; `output!` has type `[String => Unit]`, nothing is printed during initialization, and `result` is `42`.

```due
[def identity [fn [x: A -> A] x]]
[def double [fn [n: Int -> Int] [n 2 *]]]
[def output! [[fn print!] identity]]
[def same [[fn double] identity]]
[def result [21 same]]
```

A function obtained by reference is initialized in order. This is valid, and `h` is `4`.

```due
[def h [1 g]]
[def g [fn add3]]
[def add3 [3 make-adder]]
[def make-adder
 [fn [k: Int -> [Int -> Int]]
  [fn [x: Int -> Int] [x k +]]]]
```

| Definitions | Result |
|---|---|
| `[def a [quote b]]` `[def b [quote a]]` | valid |
| `[def a [quote [b unquote]]]` `[def b [quote [a unquote]]]` | static error: cycle |
| `[def f [fn g]]` `[def g [fn f]]` | static error: cycle |
| `[def d dict-empty]` | static error: key type undetermined |
| `[def e nil]` | valid; polymorphic |
| `[def unused [1 0 /]]` | valid; traps with `division-by-zero` before `main!` |

### E.2 Expressions

| Expression | Result |
|---|---|
| `[1 2 3 +]` | static error: two results |
| `[none]` | static error: not a function |
| `[dict-empty "apple" 3 dict-put]` | valid; `[String Int Dict]` |
| `[true [true ~> 1] [false ~> [1 0 /]] match]` | `1` |
| `[false [1 0 / 0 =] and]` | traps with `division-by-zero` |
| `[-7 2 /]` | `-3` |
| `[-7 2 %]` | `-1` |
| `[-9223372036854775808 -1 %]` | `0` |
| `[-9223372036854775808 -1 /]` | traps with `integer-overflow` |
| `[0.0 -0.0 =.]` | `true` |
| `[9223372036854775807 int->float float->int]` | traps with `float-conversion` |
| `[[quote 001] expr->string]` | `"1"` |
| `[[quote [f  1.00]] expr->string]` | `"[f 1.0]"` |

### E.3 Matching

| Target type | Patterns | Result |
|---|---|---|
| `Point` | `[x: a y: b Point]` | exhaustive |
| `Bool` | `true` | static error: `false` not covered |
| `[Bool Option]` | `none`, `[true some]`, `[false some]` | exhaustive |
| `[Int Option]` | `none`, `[0 some]` | static error: remaining integers not covered |
| `[Int Option]` | `_`, `none` | static error: second branch redundant |
| `Expr` | `[quote [a unquote]]` | static error: no coverage |

### E.4 Tail Calls

This must return `0` for every non-negative `n`, however large, without exhausting the stack, at every level of optimization:

```due
[def count-down
 [fn [n: Int -> Int]
  [n
   [0 ~> 0]
   [_ ~> [n 1 - count-down]]
   match]]]
```
