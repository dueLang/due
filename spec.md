# Due Language Specification — Version 0.7

# Part I — Core

## §0 Scope

- This version covers a single module.
- It covers **declaration-level staging**: ordinary functions, run at compile time, produce declarations. Those declarations are then compiled as if they had been written in the source.
- Effects, function types and the Prelude effect primitives are given in the Type and Effect Specification ※ (Part II). Part I fixes only where they enter the observable result (§8) and how they are restricted at compile time (G3).
- It does not cover any of the following:
  - a macro system (user-defined syntax, expansion at use sites);
  - an AST transformation API;
  - compile-time reflection of the environment;
  - run-time `eval`;
  - generation in expression position;
  - nested quotation;
  - module import and export;
  - assignment.
- The aims of this version:
  - give name resolution a reliable foundation;
  - make each of the three identities of §2.4 observable by exactly one means;
  - give generated code exactly one checked route into the program;
  - make every effectful call visible in the source.

---

## §1 Axioms

**A1 Uniform structure.** Program structure and Syntax share one underlying representation. Program structure may be read, stored, matched and constructed as Syntax data. The existence of a piece of Syntax does not imply that it will be evaluated. Syntax values and run-time values are distinct semantic objects.

**A2 Context-free reading.** Reading depends only on the text. It depends on no environment.

**A3 Lexical scope.**
- The name's position in the source determines which definition it refers to.
- Only binder structures establish scopes.
- All binders of one scope are visible at once, and no two of them may share a name.
- An inner scope may shadow an outer one.

**A4 Attached binding.** Binding information is recorded on the identifier, and only resolution may attach it. Resolution is either static (§6) or dynamic, through `resolve` (§9.3). Both follow A3.

**A5 Quotation.**
- `quote` and `template` are one construction.
- Everything written directly inside a quotation is literal structure. The variable parts may only be written as holes.
- There are two holes, and the syntax shows how many nodes each inserts:
  - `unquote` puts one node in one position;
  - `splice` puts zero or more sibling nodes in one position.

  A reader never needs a type to know how many nodes an insertion produces.
- The two constructions differ in one respect only: the literal structure of a template is resolved according to A3, and that of a quote is not.
- Each evaluation of a template yields a new instance, and the bindings it introduces are new each time.

**A6 Information order.**
- Syntax values are ordered by ⊑. s ⊑ s′ holds exactly when s′ has every item of information that s carries.
- Two Syntax values are equal exactly when s ⊑ s′ and s′ ⊑ s.
- The literal structure of a quotation pattern is matched by ⊑. Variables, wildcards, holes and constructors belong to the pattern language and are not governed by this axiom.

**A7 Evaluation and activation.**
- Evaluation proceeds in written order.
- Each entry into a scope creates a separate dynamic activation.
- Reading an uninitialised cell must produce an error, never a valid value.
- An error that can be decided from the syntax is reported at compile time. All other errors are reported at run time.

A7 states principles only. §8 says how activations are built and how cells are allocated and read.

**A8 Metadata irrelevance.** Span and Node ID affect no judgement.

**A9 Observable activation.** The cell denoted by a resolved reference may be obtained as a value. Obtaining the cell does not read it, and gives no power to write it.

**A10 Staging.** Syntax becomes program structure in exactly one way:
1. A top-level splice evaluates an ordinary expression at compile time.
2. The result is inserted into the module's declaration sequence.
3. The inserted result is compiled exactly as written source would be.

Nothing evaluates Syntax at run time, and no compile-time activation survives into the run.

*Note.* A9 lets a program see activation identity without touching it, and the words "no power to write" are what keep assignment out. A10 does for generation what A9 did for activation. It opens one door and puts a checkpoint on it. There is no generator kind and no expansion phase that runs code at use sites. The only thing a generator can produce is declarations, which are then checked like any other source.

---

## §2 Definitions

### 2.1 Syntax values

```
Syntax ::= Form(Syntax*) | Id(Ident) | Label(Ident)
         | Int(n) | Bool(b) | Str(s) | Wild
Ident  ::= ⟨text, state⟩
state  ::= Unbound | Keyword | Bound(β)
β      ::= ⟨site, stamp⟩       ; binding identity: which definition, never which activation
site   ::= a binder occurrence in the source
         | dyn                 ; a binder introduced by resolve (§9.3) or by expansion (G6)
stamp  ::= ⊥                   ; ordinary binding
         | ◇                   ; binder in a template fragment, before evaluation
         | k                   ; freshly allocated
```

- The keyword set is K = { `def` `fn` `match` `case` `quote` `template` `unquote` `splice` `ref` }.
- In `Int(n)`, n is an integer of unbounded range (Rd6, §9.5).
- `x:` stands for `Label(⟨"x", …⟩)`. In an `fn` parameter list, the identifier inside a label is a binder (Rs4).
- **Wild is an ordinary Syntax value. It has no wildcard meaning of its own.**
- ◇ appears only in resolved, unevaluated template fragments. It never appears in a Syntax value produced by evaluation (I13).
- A β of the form ⟨dyn, k⟩ always carries a k, never ⊥ or ◇. Each binder introduced by `resolve` or by G6 gets its own k.
- Every β has exactly one *origin* (guaranteed by I20):
  - for ⟨site, _⟩ it is the binder at that site;
  - for ⟨dyn, k⟩ it is the binder to which k was assigned.

  **text(β)** is the text of the origin.
- **Fresh.** A fresh k has not been the stamp of any binder or reference earlier in the same compilation, counting every compile-time activation (G4), or in any run of its result. Q3, Dy5 and G6 allocate fresh k. Compile-time and run-time allocations never collide. One counter per compilation that is never reset meets this requirement. Comparison of β is not promised to be stable across compilations.

### 2.2 Information (the domain of A6)

| Node | Information carried |
|---|---|
| `Id⟨t, Unbound⟩` | is an identifier; text t |
| `Id⟨t, Keyword⟩` | is an identifier; text t; keyword identity |
| `Id⟨t, Bound β⟩` | is an identifier; text t; binding β |
| `Label(i)` | is a label; the information of i |
| `Int/Bool/Str` | kind and value |
| `Wild` | is Wild |
| `Form(s₁…sₙ)` | is a Form; length n; the information of each element |

### 2.3 Run-time values

```
v ::= integer | boolean | string | Syntax value | list ※
    | closure⟨fn, ρ⟩ | Ref(c) | constructor value ※
ρ ::= a finite map from β to cells
c ::= a cell, whose content is uninit or a value
```

- Integers have unbounded range (§9.5).
- **ρ is a value, not a global table.** Every activation extends it (Ev1), and every closure captures it (Ev4).
- Cells are created only by Ev1. A cell's content changes at most once, from `uninit` to a value (I16).
- `Ref(c)` is not Syntax and can never be part of a Syntax value (I14).
- An implementation may represent ρ as a chain of scope frames. The two representations are equivalent.
- Compile-time evaluation (G4) uses the same values and the same rules.

### 2.4 The three identities

| Identity | Question answered | Carrier | Fixed when | Observed by | Compared by |
|---|---|---|---|---|---|
| Structural | What structure is this? | Syntax value | reading or construction | `quote` | ≡ |
| Binding | Which static definition does this identifier refer to? | β | resolution | `template` | ≡ (including β) |
| Activation | Which cell does that definition denote in this run? | ρ(β) | scope entry (Ev1) | `ref` | same cell |

None of these can be reduced to another:
- β cannot tell apart two activations of the same definition.
- ρ takes no part in ≡.
- A Ref denotes a cell and says nothing about structure.

**Principle.** Each identity is made into a value by exactly one form. A change that adds a second form for one identity, or makes one form carry two identities, must amend this table and answer question 4 of §18.

*Note.* Staging adds no identity. A top-level splice consumes Syntax and keeps the structural and binding identities it carries (Rs13). It never touches activation identity (I17).

### 2.5 Bodies, modules and pattern variables

- **Body**: a sequence of `def`s and expressions in any order. Its last element must be an expression. The **top level** of a body means its direct elements.
- **Module**: a sequence of declarations. A declaration is a `def` or a top-level splice `[splice e]`.
- **PV(p)**: the pattern variables introduced by pattern p. These are:
  - every x in a variable position of p;
  - every x in `[unquote x]` or `[splice x]` inside a quotation pattern.

  `_` and `[unquote _]` introduce no variable.

---

## §3 Judgements

| Judgement | Meaning |
|---|---|
| `Read(text) = s` | reading |
| `Γ ⊢ s ⇒ r` | static name resolution; Γ is a chain of scopes |
| `Resolve(s, E) = s′` | dynamic name resolution (§9.3) |
| `Expand(M) = M′` | staging: expanding the top-level splices of module M (§10) |
| `Direct(e)` | the references read directly during initialisation |
| `Γ ⊢ r : T ! E` | type and effect ※ |
| `ρ ⊢ r ⇓ v` | evaluation |
| `s ⊑ s′` | information order on Syntax; produces no bindings |
| `p ⊨ v ⇒ σ` | pattern matching; produces a substitution σ |
| `s ≡ s′` | Syntax equality, derived from ⊑ |

---

## §4 Reading (A2)

| Rule | Content |
|---|---|
| Rd1 | `[` s… `]` reads as `Form(s…)` |
| Rd2 | An identifier text t (Rd6) reads as `⟨t, Keyword⟩` if t ∈ K, and as `⟨t, Unbound⟩` otherwise |
| Rd3 | A label token `t:` (Rd6) reads as `Label(i)`, where i is read from t by Rd2 |
| Rd4 | Integer tokens, `true`/`false` and strings (Rd6) read as the corresponding atoms. `_` reads as `Wild` |
| Rd5 | Outside a string, `;` begins a comment that runs to the end of the line |

**Rd6 Tokens.**

- Whitespace is space (U+0020), tab, LF and CR. Any other control character outside a string is E-L1.
- Outside strings and comments, the text divides into whitespace, the delimiters `[`, `]`, `"` and `;`, and tokens. A token is a maximal run of characters that are neither whitespace nor delimiters.
- An **identifier text** is a token that contains no `:` and is not classified by rules 1–4 below.
- Each token is classified by the first rule that applies:
  1. If it contains any of `［` `］` `：` `；` `＂` or U+3000, it is E-L1. The diagnostic names the half-width form.
  2. If it matches `-?[0-9]+`, it is an `Int`. The range is unbounded. Leading zeros do not change the value.
  3. If it begins with a digit, or with `-` followed by a digit, it is E-L1.
  4. `true` and `false` are `Bool`. `_` is `Wild`.
  5. If its last character is `:` and the text before that colon is an identifier text, it is a label (Rd3).
  6. If it is an identifier text, it is read by Rd2.
  7. Anything else is E-L1. This covers `:`, `a:b`, `x::`, `1:` and `_:`.
- **Strings** begin and end with `"`. Inside a string every character stands for itself, except `\`, which must begin one of the escapes `\"` `\\` `\n` `\t` `\u{H}`. Here H is 1 to 6 hexadecimal digits naming a Unicode scalar value. Each of the following is E-L1:
  - any other escape;
  - a raw control character, including LF, CR and tab;
  - a missing closing `"`.

  Inside a string, `;`, `[`, `]` and full-width characters have no special meaning.
- Text is never Unicode-normalised. Identifier texts are compared code point by code point.

`List.map` is one complete identifier text. It is not a path. `-` and `->` are identifier texts. `-1` is an integer. `emit!` and `map!` are identifier texts, and `f!:` is a label.

*Note.* 0.7 adds no keyword and does not change reading. `!` is an ordinary character in identifier texts. Whether a text ends in `!` matters only to the naming and call-head rules NM1 and EF2 ※ (Part II).

*Note on Rd6.* A2 and I1 require reading to be deterministic, and that needs exact token boundaries.
- Rule 1 exists because a full-width bracket would otherwise read as part of an identifier and surface far away as an obscure E-N1.
- Rule 3 keeps texts that look like numbers out of the identifier space, so numeric syntax can be extended later without changing the meaning of any identifier.
- There is no normalisation, so reading needs no Unicode tables. Two texts that look alike but differ in code points are different names.

---

## §5 Kernel forms and the pattern language

| Form | Written |
|---|---|
| `def` | `[def x e]` |
| `fn` | `[fn [ℓ₁ T₁ …] R body…]` (parameter list may be empty `[]`) |
| application | `[e₀ e₁ …]`, where e₀ is not a keyword |
| `match` | `[match e [case p body…]…]` |
| `quote` / `template` | `[quote q]` / `[template q]` |
| hole | `[unquote e]` anywhere inside q; `[splice e]` only as an element of a Form inside q |
| top-level splice | `[splice e]` as a direct element of a module |
| `ref` | `[ref x]`, where x is an identifier |

Every `fn` writes all its parameter types and its result type. It writes no effect. Its effect is given by EF1 ※. A binder of function type shows that effect in its text (NM1 ※).

**Pattern language**:

```
p ::= _                          ; wildcard (this meaning exists only in the pattern language)
    | x                          ; pattern variable
    | literal
    | [quote q] | [template q]   ; quotation patterns
    | constructor pattern ※
```

Inside the q of a quotation pattern:
- The directly written parts form the **skeleton**. The skeleton is a Syntax value, and an `_` in it is the Wild value.
- `[unquote x]` binds a Syntax.
- `[splice x]` binds a `[List Syntax]`.
- `[unquote _]` is a wildcard hole.

The kernel has no `rec` (C1) and no `deref` (C20). `deref`, `resolve`, `list`, `trace`, the integer operations (§9), and the higher-order functions of HO1 ※ are Prelude functions.

---

## §6 Name resolution (A3, A4)

### 6.1 Scope table

| Structure | Establishes a scope? | Binders |
|---|---|---|
| Prelude | yes (outermost) | standard library names, including `=`, `+`, `-`, `*`, `deref`, `resolve`, `list`, `trace`, and the higher-order functions of HO1 ※ (`map`, `map!`, `fold`, `fold!`, `for_each!`) |
| Module segment (Rs12) | yes, one per segment | names of the segment's `def`s |
| `fn` | yes, exactly one | identifiers in parameter labels, and names of the body's top-level `def`s |
| `case` | yes, exactly one, written S_c | PV(p), and names of the branch body's top-level `def`s |
| `template` | yes; called the **fragment scope F** | the binders q would contribute if it stood as an element of the enclosing body: its name if q is a `def`, otherwise none |
| `quote` | no (not resolved) | — |
| `ref` | no | — |
| all others | no | — |

**Fragment scope.** F is only the outermost layer of q. Any `fn` or `case` inside q sets up its own scope in the usual way, nested inside F. They are not flattened into one layer. Binders at every depth of q are stamped ◇.

### 6.2 Rules

**Rs0 Scope (two passes).**
1. Collect all binders of scope S and check for duplicates (E-N2). Assign each binder an identity:
   - ⟨site, ⊥⟩ normally;
   - ⟨site, ◇⟩ if S lies inside the q of a template;
   - its existing β if the binder is already Bound (Rs13, Dy6). In a module, such binders arise only from insertion, where G6 guarantees that β has no other binder occurrence.
2. Resolve all contents of S in Γ, S.

**Rs1 Reference.** Look up `⟨t, Unbound⟩` in Γ, innermost scope first. If a β is found, the result is `⟨t, Bound β⟩`. If none is found, report E-N1.

**Rs2 Keywords.** In any structure being resolved, template fragments included, a keyword may appear only at the head of a core form. A keyword anywhere else in a reference position, or a keyword used as a binder, is E-N3.

**Rs3 def.**
- Allowed only at the top level of a body or as a declaration of a module (E-N5).
- x has already been collected by Rs0.
- e is resolved in the current Γ.

**Rs4 fn.**
- Sets up its scope as given in 6.1.
- Identifiers in type positions are left as they are ※.

**Rs5 Application.** Each element is resolved in turn.

**Rs6 match/case.**
- The scrutinee is resolved in Γ.
- Each case sets up its own scope S_c.
- The pattern p is processed in Γ, **without S_c**:
  - A bare `_`, pattern variables and literals are handled by the pattern language.
  - The skeleton of a quotation pattern is handled by Rs7 (quote) or Rs8 (template).
- Pattern variables inside the holes of a quotation pattern are binders of S_c.
- The branch body is resolved in Γ, S_c.

**Rs7 quote.**
- The skeleton is not resolved. It keeps the result of Rd1–Rd6. Rs2 does not apply to it, so keywords may appear anywhere in it as data.
- In an expression, the expressions inside holes are resolved in Γ.
- In a pattern, holes contain pattern variables that belong to S_c. No binder of S_c affects any identifier of the skeleton.

**Rs8 template.**
- The skeleton is treated as a code fragment. A fragment scope F is created inside the lexical environment Γ of the quotation, and the fragment is resolved by Rs0–Rs6 and Rs10. In a pattern, Γ does not include S_c.
- An identifier of the skeleton that cannot be resolved is E-N1. Keywords are handled by Rs2.
- In an expression, the expressions inside holes are resolved in Γ. They cannot see F or any binder inside it.
- In a pattern, holes contain pattern variables that belong to S_c.
- A hole in a binder position supplies no binder.
- Labels in non-binder positions and identifiers in type positions are left as they are.
- When the fragment is constructed, it is only resolved: it is neither type-checked nor checked for initialisation. If its value later becomes program structure through §10, it is then checked in full (G7).

**Rs9 Atoms and Labels.**
- Literals are not resolved.
- A bare `_` may appear only in the pattern language. Anywhere else it is E-N6.
- An `_` in a quote skeleton is Wild data and is allowed in any position.
- A template fragment follows the fragment's own rules: `_` may appear only in the fragment's pattern positions.
- A `Label` outside an `fn` parameter list or a quotation skeleton is E-S1.

**Rs10 ref.**
- `[ref x]` must have exactly one operand, and that operand must be an identifier. Anything else is E-R1.
- x is resolved by Rs1. If x is a keyword, the error is E-N3 (Rs2).
- In a quote skeleton, `ref` is keyword data like any other (Rs7). In a template fragment, Rs10 applies as it does to any core form (Rs8).

**Rs11 Initialisation check.** See 6.3.

**Rs12 Module segments.**
- The top-level splices of a module divide it into segments. After expansion, segment i consists of the output Oᵢ of the i-th splice followed by the declarations written after that splice. Segment 0 has no output.
- Each segment is a scope nested inside the previous one. A declaration in segment i therefore sees the Prelude and segments 0…i, and nothing after them.
- No text may be declared in two segments of the same module (E-N2). There is no shadowing between segments.

**Rs13 Closedness.**
- An identifier that is already `Bound β` in a reference position is left unchanged, but only if β is the identity of a binder in some scope of the current Γ. Otherwise the error is E-G3.
- Textual shadowing does not matter here. Only whether β is present decides.

*Note on Rs10.* `[ref 42]` is rejected because a literal has no cell. `[ref [+ 1 2]]` is rejected because the result of an application has no β. Under A9, a Ref always denotes the cell of a *definition*, never a temporary.

*Note on Rs12.* The barrier is what makes the compile time and the run time agree. The expression of the i-th splice is evaluated after everything before it has been compiled. So nothing before it can depend on anything after it. Within one segment, forward references and mutual recursion work as before (C1).

*Note on Rs13.* Written source contains no Bound identifiers, so Rs13 affects only inserted output. It covers both cases with one condition:
- a binding to the Prelude or to an earlier module definition is present in Γ, so it is accepted;
- a binding to a parameter or local of the generator is absent from Γ, so it is rejected.

### 6.3 Initialisation check (A7)

**Rs11 Direct.**

```
Direct(x)             = {β_x}
Direct(literal)       = ∅
Direct([fn …])        = ∅
Direct([ref x])       = ∅
Direct([quote q])     = Direct([template q]) = ∪ Direct(expressions in the holes of q)
Direct([e₀ e₁ …])     = ∪ Direct(eᵢ)
Direct([match e cs…]) = Direct(e) ∪ ∪(Direct(branch body) − that branch's binders)
Direct(body)          = ∪ Direct(elements) − the body's own binders
```

**Check.** Let the `def`s of scope S, in written order, be d₁…dₙ. If Direct(eᵢ) contains any of βᵢ…βₙ, report E-N4. For a module, the check is applied to the expanded module (G7), which contains no top-level splice.

*Note.* Direct([ref x]) = ∅ is intended. `ref` resolves x but does not read it. Reading happens through `deref`, which is an ordinary application.

---

## §7 Quotation construction (A5)

| Rule | Content |
|---|---|
| Q1 | The skeleton is copied, with nesting and order unchanged |
| Q2 | Identifiers of the skeleton take their state from Rd2 for a quote and from Rs8 for a template |
| Q3 | Each evaluation of a template allocates a fresh k and replaces every ⟨site, ◇⟩ with ⟨site, k⟩. A β that refers to an existing binding is unchanged |
| Q4 | `[unquote e]` inserts one node, chosen by the static type of e (T-Q): **Syntax** is inserted as is, and its identifiers keep their states and bindings. **Int, Bool, String** produce a new literal node Int(n), Bool(b) or Str(s). A string is never read or parsed |
| Q5 | `[splice e]`: the value of e is a `[List Syntax]`, and its elements are inserted in order as siblings in the enclosing Form. The empty list inserts nothing |
| Q6 | Holes are evaluated from left to right |
| Q7 | Nested quotation is E-Q2: any `quote` or `template` syntactically inside another `quote` or `template`, whether in the skeleton or inside a hole, is rejected |

**T-Q**:
- `quote` and `template` have type `Syntax`.
- The expression in an unquote hole must have type `Syntax`, `Int`, `Bool` or `String`. Any other type is a type error ※. This includes functions, closures, Refs, lists and constructor values.
- The expression in a splice hole must have type `[List Syntax]` exactly. A list of any other element type is a type error. Converting it to `[List Syntax]` must be written explicitly.
- A splice hole must be an element of a Form inside q (E-Q4).
- In a pattern, a variable bound by unquote has type `Syntax`, and one bound by splice has type `[List Syntax]`.

*Note on Q4.* The two cases of Q4 must not merge into one vague notion of conversion:
- inserting Syntax carries binding identity;
- inserting a literal only builds structure.

"Code is structure, not strings." The text `"[+ 1 2]"` inserted by `unquote` stays a string literal (Experiment 23).

---

## §8 Evaluation (A7)

| Rule | Content |
|---|---|
| Ev1 | **Activation.** On entry into a scope S (a module segment, a function call, a case branch), let ρ′ = ρ ⊕ { β ↦ fresh cell \| β ∈ binders(S) }. Every entry allocates fresh cells. Cells for `def`s start as `uninit`. Cells for parameters and pattern variables are written with their values at once. Module segments are entered in order. Since no text is declared twice (Rs12), an implementation may allocate the cells of all segments at once |
| Ev2 | `[def x e]`: evaluate e under ρ′ and write the result into ρ′(β_x) |
| Ev3 | Reading a reference β: if ρ(β) holds a value, that value is the result. If it is `uninit`, evaluation stops at once with `uninitialized` |
| Ev4 | `fn` evaluates to the closure ⟨fn, ρ⟩. A call performs Ev1 starting from **the closure's ρ**, never from the caller's environment |
| Ev5 | Application: evaluate the head, then the arguments from left to right, then call |
| Ev6 | match: try the branches in order. Enter (Ev1) the first branch for which `p ⊨ v ⇒ σ` succeeds, using σ. If none succeeds, report `no-match` |
| Ev7 | quote and template build their values by Q1–Q6 |
| Ev8 | The elements of a body or module are evaluated in written order. The value of a body is that of its last expression |
| Ev9 | `ρ ⊢ [ref x] ⇓ Ref(ρ(β_x))`. The cell's content is not examined and may still be `uninit` |

No rule other than Ev1 and Ev2 writes a cell. A program that is run has already been expanded and contains no top-level splice (I18).

β says only "which definition in the source", and ρ says only "which cell in this activation". Under recursion, one β denotes different cells in different ρ.

**Observable result.** An implementation may evaluate a program by any means that gives the same observable result as the rules of this section. The observable result consists of:
- the value produced;
- which run-time error is raised, if any;
- whether evaluation terminates;
- the sequence of effects performed, as given by the Type and Effect Specification ※;
- the sequence of trace records (§9.6), in the order in which this section's evaluation produces them.

In particular:
- an implementation may not discard a read (Ev3) that could find `uninit`, even if the value read is unused;
- an implementation that evaluates parts of a computation in parallel must commit their results, effects and trace records in sequential order, and must raise the error that sequential evaluation would raise first.

The same holds during compile-time evaluation (G4). During G4, trace records are compiler diagnostics. They are not part of the observable result of the program that runs.

---

## §9 Prelude primitives

The functions in this section are ordinary Prelude names. They are called by Ev5, resolved by Rs1, and counted by Rs11 like any other application. None of them is a kernel form, and none of them is in K.

### 9.1 `=`

| Operands | Equal when |
|---|---|
| integers, booleans, strings | the values are equal |
| Syntax | ≡ (§12) |
| Ref | they denote the same cell |
| BindingId (§20) | the β are equal |
| all others | ※ |

Applying `=` to operands of different kinds, such as a Syntax and a Ref, is a type error ※.

### 9.2 `deref`

`deref : [Ref T] → T` ※

`[deref r]`: r evaluates to `Ref(c)`, and c is then read by Ev3. If c holds a value, that value is the result. If c is `uninit`, evaluation stops with `uninitialized`.

*Note.* By Rs11, Direct([deref a]) = {β_deref, β_a}. `deref` reads, and the check treats it as reading.

### 9.3 `resolve`

`resolve : Syntax → Syntax → Syntax` ※

`[resolve s env]` resolves s in the environment that env describes, and in no other.

| Rule | Content |
|---|---|
| Dy1 | **Environment shape.** env must be a Bound Id, or a Form each of whose elements is a Bound Id (including the empty Form `Form()`, which yields an empty scope E). Anything else is `bad-env` |
| Dy2 | **Environment names.** Two elements with the same text and different β are `bad-env`. Two elements with the same text and the same β count as one |
| Dy3 | **Environment scope.** The elements of env form a single scope E that maps text(β) to β. E is the only scope outside s. The Prelude and the module are visible only if their names are passed in env |
| Dy4 | **Resolution.** s is resolved in E by Rs0–Rs10, exactly as Rs8 resolves a template fragment in Γ: a fragment scope F is created inside E |
| Dy5 | **Fresh binders.** Every binder collected by Rs0 inside s gets ⟨dyn, k⟩, with its own fresh k |
| Dy6 | **Already bound.** An identifier whose state is already Bound is left unchanged. In a binder position it is entered into its scope under its existing β. E-N2 still applies, by text. `resolve` does not check the condition of G6. Its result is data (Dy9), and the condition is checked if the result is inserted |
| Dy7 | **Strictness.** Any condition that §6 would report as a static error if s were source text makes `resolve` fail with `unresolved`. This covers every static error of §17 except E-L1 (s has already been read), E-N4, E-G\* and E-T\*. No partial result is ever returned |
| Dy8 | **No quotation inside.** If s contains a `quote` or `template` form, the case is treated as nested quotation (E-Q2), and Dy7 makes it `unresolved` |
| Dy9 | **Nothing more.** `resolve` does not type-check, does not perform the initialisation check, and does not evaluate. Its result is Syntax. That result becomes program structure only through a top-level splice, where it is checked by G5–G7 |
| Dy10 | **Metadata.** Spans are kept from s. Node IDs are freshly allocated (§13) |

*Note on Dy3.* The caller supplies the environment as a list of identifiers it has already resolved, and the only way to obtain such identifiers is from resolution itself (I3). A program can therefore hand `resolve` only bindings it can name itself (C18). Even `+` must be passed in explicitly.

*Note on Dy5.* A binder made at run time has no source site. Using its Node ID as a site would let a Node ID take part in a judgement, which A8 forbids. So the site is `dyn`, and all distinctions are carried by k. G6 follows the same reasoning.

*Note on Dy8.* A template inside s would need ◇ in an evaluated value, and I13 forbids that. Both forms are deferred to open problem 2.

### 9.4 `list`

`[list e…]` evaluates its arguments from left to right and builds a list of their values. Its type ※ is `[List T]` when every argument has type T (see also CP1″ ※). It is the ordinary way for a generator to return `[List Syntax]`.

### 9.5 Integer arithmetic

`+`, `-`, `*` : `Int → Int → Int` ※

- They compute the exact sum, difference and product.
- Integers have unbounded range, so these operations never fail and raise no run-time error.

*Note.* Any Prelude operation added later that can fail on some operands, such as division by zero, must raise a named run-time error listed in §17. It may never return a value in that case. This is the same principle A7 applies to reading an uninitialised cell.

### 9.6 `trace`

`trace : T → T` ※

`[trace e]`: the argument is evaluated by Ev5. `trace` appends one trace record carrying that value to the observable result (§8), and returns the value unchanged.

- `trace` is PURE (EF1 ※). A trace record is not an effect, and `trace` takes no part in Effect Requirements (ER1 ※).
- Trace records are diagnostics. No program can read them.

*Note.* Trace records belong to the observable result, so an implementation may not drop, duplicate or reorder a trace, even inside a PURE computation that it evaluates in parallel. This is the only constraint `trace` places on optimisation. It is stated in §8, not as an optimiser rule.

---

## §10 Staging (A10)

### 10.1 Position

- A top-level splice is a `[splice e]` written as a direct element of a module.
- A `[splice e]` outside a quotation anywhere else is E-Q1. This includes the body of a `def` or an `fn`.
- Written form of a module: S₀ `[splice e₁]` S₁ … `[splice eₙ]` Sₙ, where each Sᵢ is a possibly empty sequence of `def`s.

### 10.2 Expansion

| Rule | Content |
|---|---|
| G1 | **Order.** Top-level splices are expanded one at a time, in written order. Expansion of eᵢ begins only after the output of eᵢ₋₁ has been inserted |
| G2 | **Prefix.** The prefix Pᵢ is everything before `[splice eᵢ]`, with outputs O₁…Oᵢ₋₁ already in place. Pᵢ is compiled as a module: resolution (§6), initialisation check (Rs11), type and effect ※. Its errors are reported as usual. If Pᵢ has any static error, compilation stops there, and eᵢ is not evaluated |
| G3 | **Expression.** eᵢ is resolved in the Prelude and the segment scopes of Pᵢ. It must have type `[List Syntax]` (T-G) and must be PURE by EF1 ※. An effectful eᵢ is E-G5 |
| G4 | **Compile-time evaluation.** A fresh compile-time activation of Pᵢ is built from the Prelude by Ev1, Ev2 and Ev8, and eᵢ is evaluated in it by §8. A run-time error during this step stops compilation with E-G1. An implementation may bound the step, and exceeding the bound is also E-G1. Once the value is obtained, the activation is discarded |
| G5 | **Output shape.** The value is a list ℓ₁…ℓₘ, possibly empty. Each ℓⱼ must be a well-formed `def` by §5: a 3-element Form `[Id⟨def, Keyword⟩, Id, Syntax]`. Anything else is E-G2. (A keyword `Id` in the binder position is rejected by Rs2 as E-N3 at G7) |
| G6 | **Insertion.** The elements replace `[splice eᵢ]` in order and become Oᵢ, the start of segment i (Rs12). Every identifier in a binder position of Oᵢ (as in §6.1) whose state is Unbound receives ⟨dyn, k⟩, with its own fresh k. All other identifiers keep their states. A Bound identifier in a binder position keeps its β only if β is not the identity of any other binder occurrence in the Prelude, in the module as expanded so far (every segment, including the scopes nested in function bodies), or elsewhere in Oᵢ. Otherwise the splice is rejected with E-G4, reported at this splice |
| G7 | **Checking.** When every splice has been expanded, the expanded module M′ is compiled exactly as source: §6, with Rs13 for identifiers that are already Bound; Rs11; type and effect ※. M′ is the program that runs |

**T-G.** In a top-level splice, e : `[List Syntax]`.

*Note on G3.* A generator performs no effect, so compile-time evaluation can emit only trace records (C32). There is no compile-time platform.

*Note on G4.* Each splice gets its own fresh compile-time activation. There is no assignment, and compile-time effects are excluded (G3, EF3 ※), so no program can tell this apart from sharing one activation. An implementation may share.

An implementation may reuse G4 output from an earlier compilation. If it does, it must renumber every k in the reused output consistently, to values that are fresh in the current compilation. Otherwise a reused stamp could collide with one allocated now, which would break Fresh (§2.1) and I20. Renumbering is permitted because comparison of β is not promised to be stable across compilations.

*Note on G5.* G5 is the reason a separate recursion ban is unnecessary. Each output element is a `def`, and a `splice` outside quotation inside a `def` is E-Q1. So no output can contain a top-level splice, and expansion takes exactly as many steps as there are top-level splices in the source (I18).

*Note on G6.* Unbound identifiers in output come from `quote` or `Sym`. Under A5 they are unresolved structure, so they are resolved where they land, as if they had been written there. I21 guarantees that every such identifier could indeed have been written there. Bound identifiers in output come from `template` or `resolve`, and they keep their bindings wherever they land (Rs13). This is the same quote/template distinction as before, carried through insertion. The binder condition is checked here, at insertion, and nowhere else, because every Bound binder of a program enters through G6. Declarations written after the splice need no check: their binders are Unbound in the source and receive their own sites.

---

## §11 Matching

### 11.1 Syntax information order ⊑ (A6 and §2.2, written out)

| Rule | Content |
|---|---|
| S0 | Nodes of different kinds are not related by ⊑ |
| S1 | Atoms: a literal requires the same kind and value. Wild ⊑ Wild |
| S2 | `Label(i) ⊑ Label(i′)` exactly when `i ⊑ i′` |
| S3 | `Form(s₁…sₙ) ⊑ Form(s′₁…s′ₘ)` exactly when n = m and every sᵢ ⊑ s′ᵢ |
| S4 | Identifiers: see the table below |

**S4** (each cell follows from §2.2):

| Pattern \ Target | Unbound(t′) | Keyword(t′) | Bound(t′, β′) |
|---|---|---|---|
| Unbound(t) | t = t′ | no (I4 ensures t ≠ t′) | t = t′ |
| Keyword(t) | no (target lacks keyword identity) | t = t′ | no (target lacks keyword identity) |
| Bound(t, β) | no (target lacks β) | no (target lacks β) | t = t′ and β = β′ |

### 11.2 Pattern matching ⊨

| Rule | Content |
|---|---|
| P1 | A bare `_` ⊨ v, binding nothing |
| P2 | x ⊨ v ⇒ {x ↦ v} |
| P3 | Literals are compared by value |
| P4 | Constructors ※ |
| P5 | Quotation patterns: v must be Syntax. The skeleton is aligned with v by H1–H4. The skeleton of a template pattern is resolved once, at compile time. By WF-P2 it contains no ◇, so it is a fixed Syntax value |
| P6 | A Ref matches only P1 and P2. The pattern language has no form for Ref |

**Skeleton alignment:**

| Rule | Content |
|---|---|
| H1 | A directly written atom k (Id, Label, literal, Wild) requires k ⊑ v |
| H2 | Form: the lengths must agree, and the elements are aligned one by one |
| H3 | `[unquote x]` ⇒ {x ↦ v}. `[unquote _]` matches any value and binds nothing |
| H4 | A Form containing `[splice x]`: the prefix and suffix are aligned element by element, and whatever lies between them is bound to x as a list |

### 11.3 Pattern formation (static checks)

| Rule | Content | Reason |
|---|---|---|
| WF-P1 | No duplicate names in PV(p) (E-P1) | σ must be a function |
| WF-P2 | No binder may be written directly in the skeleton of a template pattern (E-P2) | see below |
| WF-P3 | At most one splice in any one level of Form in a skeleton (E-Q3) | makes the split of H4 unique |

Exhaustiveness and unreachable branches are checked by EX1 and EX2 ※.

**Coverage of WF-P2.** It covers binders at any depth of the skeleton, as given by §6.1:
- names of `def`s;
- identifiers in `fn` parameter labels;
- pattern variables of `case`s inside the fragment;
- binders of the fragment scope F.

Pattern variables inside holes belong to the outer S_c and are not covered.

**Nature of WF-P2.** Every binder of every template instance carries a freshly allocated stamp (Q3), and S4 demands equal β. So a binder written directly in a skeleton has no stable identity for matching across instances. WF-P2 is a static formation rule, not a logical consequence of A5. It expresses a design principle: a program that is syntactically legal but can never do what it appears to do should not be accepted. To match a structure that contains binders, write the binder positions as holes (Experiment 13).

---

## §12 Equality (a corollary of A6)

**Eq.** `s ≡ s′` exactly when `s ⊑ s′` and `s′ ⊑ s`.

| Case | Result |
|---|---|
| Bound vs Bound | same text and same β (by I11, equivalent to same β) |
| Unbound vs Unbound | compare text |
| Keyword vs Keyword | compare text |
| Bound vs Unbound | unequal (⊑ holds in one direction only) |
| Form | same length, elements compared one by one |
| Label | compare the identifiers inside |
| literal, Wild | compare kind and value |
| Span, Node ID | ignored (A8) |

≡ is defined on Syntax values only. Pattern variables are not Syntax values and take no part in ≡. Refs are compared by `=` (§9.1) and never by ≡.

---

## §13 Span and Node ID

| Origin of node | Span | Node ID |
|---|---|---|
| Reader | source position | freshly allocated |
| quotation skeleton | source position of the quotation expression | freshly allocated at each evaluation |
| inserted by a hole | kept from the original | freshly allocated |
| literal built by Q4 | source position of the hole | freshly allocated |
| `Sym` and other constructors | none | freshly allocated |
| `resolve` result | kept from the input | freshly allocated |
| inserted by a top-level splice (G6) | kept from the output | freshly allocated |

A Node ID is not a program identity that survives across versions. Quotation, `resolve` and insertion always produce copies. Diagnostics for inserted declarations should report both the kept span and the span of the top-level splice. This is a quality requirement and affects no judgement (A8).

---

## §14 Corollaries

| No. | Corollary | Derivation |
|---|---|---|
| C1 | `rec` is unnecessary, and functions in one segment may be mutually recursive | A3 ⇒ Rs0; Ev4 captures ρ |
| C2 | Source read directly is not matched by template patterns unless it is first passed through `resolve` (C17) | Rd2 ⇒ Unbound; S4 row three |
| C3 | Quote patterns apply to Syntax from any origin | S4 row one |
| C4 | A misspelling can be told apart from a new name | Rs8, Dy7 and G7 ⇒ an unresolvable name is always an error |
| C5 | A binder written directly in a template skeleton has no stable identity for matching | A5, Q3, S4; WF-P2 decides to reject it |
| C6 | Two evaluations of one template introduce distinct bindings | Q3 |
| C7 | `Sym` produces only Unbound or Keyword | A4 |
| C8 | ≡ is an equivalence relation | ⊑ is a preorder |
| C9 | Once a Prelude name is shadowed, the original cannot be reached in that scope by text (known limitation). Syntax made by `template` before the shadowing still reaches it (Rs13) | A3; no paths |
| C10 | In `[def a [f b]]`, b is read directly | Rs11 |
| C11 | Matching is not equality. Matching a hole-free skeleton means q ⊑ v, not q ≡ v. For example `[quote x]` matches the value of `[template x]`, but the two are unequal | H1, Eq |
| C12 | Recursive calls do not interfere with one another, and neither do closures created separately | Ev1, Ev4 |
| C13 | In `[template x]`, x refers to an existing binding with stamp ⊥, so two evaluations give equal results | Q3 replaces only ◇ |
| C14 | Identifiers in a pattern skeleton are never captured by pattern variables of the same branch | Rs6, Rs7, Rs8 |
| C15 | `ref` does not read: `[def a [ref b]] [def b 1]` passes the static check. Whether a read succeeds is decided at `deref`, by Ev3 | Rs11, Ev9, Ev3 |
| C16 | Activation identity is observable through `ref` and never through Syntax | A9, Ev1, Ev9, I12, C13 |
| C17 | Read source can be matched by template patterns once it has been passed through `resolve` with an environment that holds the right bindings | Dy3, Dy4, S4 |
| C18 | `resolve` cannot attach a binding that the caller could not itself name or had not itself received | Dy1, Dy3, I3 |
| C19 | Two calls of `resolve` on the same s that contains binders give unequal results | Dy5, S4 |
| C20 | Neither `deref` nor `resolve` needs to be a kernel form | `deref` = Ev5 + Ev3; `resolve` reuses Rs0–Rs10 |
| C21 | Holding a Ref never changes what a later read returns, apart from the single initialising write of Ev2 | A9, I16 |
| C22 | Any ordinary PURE function of type `… → [List Syntax]` can serve as a generator. There is no generator kind | A10, G3, G4 |
| C23 | Output made by `template` keeps its bindings wherever it lands, even where the text is shadowed. Output made by `quote` or `Sym` is resolved where it lands | Q4, G6, Rs1, Rs13 |
| C24 | No expansion produces a further expansion | G5, E-Q1 |
| C25 | A string is never code | Q4 |
| C26 | A generator cannot leak its own activation into the program, either as a Ref or as a binding to its locals | I14, Rs13 |
| C27 | A declaration cannot see across a later top-level splice | Rs12 |
| C28 | Names declared by output are visible by text to their own segment and to every later segment | G6, Rs12, Rs1 |
| C29 | Every identifier made by `Sym` could have been written in source with the same text | Rd6, §20 |
| C30 | A read whose value is unused is still performed, and can still stop with `uninitialized` | §8 (observable result), Ev3 |
| C31 | Evaluating an expression at compile time gives the same value as evaluating it at run time | §2.3, G4, §8 |
| C32 | A generator cannot perform an effect. Compile-time evaluation emits only trace records | G2, G3, EF1 ※, EF3 ※, §8 |

---

## §15 Invariants

| No. | Invariant | Source |
|---|---|---|
| I1 | Reading is deterministic | A2, Rd6 |
| I2 | Complete resolution: no Unbound identifier in a reference position, either in an expanded, resolved program or in a `resolve` result | Rs1, Rs8, Dy7, G7 |
| I3 | Unforgeability: Bound comes only from resolution, static or dynamic | A4 |
| I4 | Keyword consistency: a text belongs to K exactly when its state is Keyword | Rd2, Rs2, Dy7 |
| I5 | Initialisation safety: a read either yields a value or stops with an error | Ev3 |
| I6 | For hole-free skeletons, ⊨ is ⊑, and ≡ is ⊑ in both directions | A6, H1–H2 |
| I7 | Instance independence: two evaluations of a template introduce disjoint bindings | Q3 |
| I8 | Metadata irrelevance | A8 |
| I9 | Type safety ※ | type and effect rules |
| I10 | Rule uniqueness: every cell of the matrix corresponds to exactly one rule, or is marked "—" for a stated reason | §16, §18 |
| I11 | Binding text: if `⟨t, Bound β⟩`, then t = text(β) | Rs1, Dy3–Dy6, G6, I3 |
| I12 | Activation independence: two entries into the same scope allocate disjoint cells | Ev1 |
| I13 | No placeholder stamps: ◇ does not appear in any Syntax value produced by evaluation, at compile time or at run time | Q3, P5, WF-P2, Dy5, Dy8 |
| I14 | No Syntax value contains a Ref | A1, T-Q, §2.3 |
| I15 | Two Refs are equal exactly when they come from the same β in the same activation | Ev9, I12 |
| I16 | Write-once: every cell is written at most once, and only by Ev1 or Ev2 | Ev1, Ev2, A9 |
| I17 | Phase separation: no cell of a compile-time activation is reachable from the program that runs | G4, I14, Rs13 |
| I18 | Finite expansion: the number of expansion steps equals the number of top-level splices in the source, and the expanded module contains none | G1, G5, E-Q1 |
| I19 | Closed program: every Bound identifier in the expanded module refers to a binder of the expanded module or of the Prelude | Rs1, Rs13, G6 |
| I20 | One source per binding: in every program that compiles, each β is the identity of at most one binder occurrence. So Ev1 never gives one β two cells in one activation, and every Bound reference has exactly one definition it can mean | Fresh (§2.1), Rs0, Q3, Dy5, G6 |
| I21 | Readable texts: the text of every identifier in any Syntax value, including one inside a Label, is an identifier text by Rd6 | Rd6, Rs1, Dy6, G6, §20 |
| I22 | Exhaustive matching: no program that compiles raises `no-match`, at compile time or at run time | EX1 ※, G2, G7, Ev6 |

---

## §16 Matrix

| Form | Read | Resolve | Initialise | Type | Evaluate | As pattern | ⊑ / equality |
|---|---|---|---|---|---|---|---|
| identifier | Rd2, Rd6 | Rs1/Rs2/Rs13 | Rs11 | ※ | Ev3 | P2 (variable) / H1 (skeleton) | S4 |
| literal | Rd4, Rd6 | Rs9 | ∅ | ※ | itself | P3 / H1 | S1 |
| Label | Rd3, Rd6 | Rs9; Rs4 in parameter position | — | — | not evaluable (E-S1) | H1 | S2 |
| bare `_` (pattern language) | Rd4 | Rs9 | — | — | not evaluable (E-N6) | P1 | — (not a value) |
| Wild (skeleton/data) | Rd4 | Rs9 | — | — | built as data | H1 | S1 |
| def | Rd1 | Rs3 | Rs11 | ※ | Ev2 | skeleton only (H2); E-P2 in a template skeleton | S3 |
| fn | Rd1 | Rs4 | ∅ | ※ | Ev4 | H2; a directly written binder in a template skeleton is E-P2 | S3 |
| application | Rd1 | Rs5 | Rs11 | ※ | Ev5 | H2 | S3 |
| match/case | Rd1 | Rs6 | Rs11 | ※ | Ev6 | H2; pattern variables in a template skeleton are E-P2 | S3 |
| quote | Rd1 | Rs7 | holes only | T-Q | Ev7 | P5 | S3 |
| template | Rd1 | Rs8 | holes only | T-Q | Ev7 | P5 | S3 |
| unquote hole | Rd1 | Rs7/Rs8 | counted | T-Q | Q4 | H3 | — (values have no holes) |
| splice hole | Rd1 | Rs7/Rs8; E-Q4 | counted | T-Q | Q5 | H4 | — (values have no holes) |
| top-level splice | Rd1 | G3, Rs12 | — (evaluated after its prefix is initialised, G4) | T-G; PURE (G3) | G4–G6 at compile time; absent at run time | — (not a pattern) | — (removed before run time) |
| ref | Rd1 | Rs10 | ∅ | ※ | Ev9 | skeleton only (H2) | S3 |

`=`, `+`, `-`, `*`, `deref`, `resolve`, `list`, `trace`, and the higher-order functions of HO1 ※ (`map`, `map!`, `fold`, `fold!`, `for_each!`) are applications and take the application row. Their particular behaviour is given in §9 and Part II (T5).

---

## §17 Errors

**Static errors:**

| Code | Meaning |
|---|---|
| E-L1 | text that cannot be read (Rd6) |
| E-S1 | malformed structure (including a stray Label, Rs9) |
| E-B1 | last element of a body is not an expression |
| E-N1 | unbound name |
| E-N2 | duplicate name in one scope, or in two segments of one module |
| E-N3 | keyword misused |
| E-N4 | initialisation directly reads itself or a later definition |
| E-N5 | `def` not at the top level of a body or module |
| E-N6 | bare `_` outside the pattern language |
| E-R1 | `ref` not applied to exactly one identifier |
| E-Q1 | hole outside a quotation, other than a top-level splice |
| E-Q2 | nested quotation (Q7) |
| E-Q3 | violation of WF-P3 |
| E-Q4 | splice hole not an element of a Form |
| E-P1 | violation of WF-P1 |
| E-P2 | violation of WF-P2 |
| E-G1 | compile-time evaluation failed (G4) |
| E-G2 | output element is not a well-formed `def` (G5) |
| E-G3 | open output: a Bound identifier whose β is not in Γ (Rs13) |
| E-G4 | a generated binder reuses a binding that already has a binder occurrence: an existing reference made by `template` used as a binder, or one evaluated fragment inserted twice (G6) |
| E-G5 | top-level splice expression is not PURE (G3) |
| E-T* | type and effect errors ※, including E-TE\* and E-TX\* of Part II |

**Run-time errors:**

| Name | Raised by |
|---|---|
| `uninitialized` | Ev3, including reads through `deref` |
| `no-match` | Ev6. Unreachable in programs that pass EX1 (I22); kept as a defensive stop |
| `bad-env` | Dy1, Dy2 |
| `unresolved` | Dy7, Dy8 |
| `bad-sym` | `Sym` (§20) |

Every run-time error stops evaluation at once and produces no value. During G4, every run-time error becomes E-G1 and carries the name of the original error.

---

## §18 Change rules

Every change must answer five questions:

1. Is it a derived form or a kernel form?
2. Which cells of the matrix does it fill? A new kernel form must fill a whole row.
3. Does it alter an axiom, or break an invariant?
4. Which identity of §2.4 does it observe, if any? Does it keep the principle that each identity is observed by exactly one form?
5. **Which complete program cannot be written in the current version, and does the change make it writable?** A change that cannot name such a program is not admitted. Being more precise, more general or more symmetric is not enough on its own.

Version rule: a derived form is a minor version, a new kernel form is a middle version, and a change to the axioms is a major version that requires every corollary to be checked again. Before 1.0 all versions are numbered 0.x, so the rule fixes how much verification a change needs, not the number it gets. Before 1.0, compatibility with earlier versions is not required.

### Version 0.6

- adds A10;
- extends the type of unquote holes;
- adds the top-level splice position;
- adds no keyword;
- keeps the meaning of every 0.5 program;
- has been verified as a major version.

**Erratum (G6, E-G4, I20).** The binder condition of G6 restores the single-origin property of §2.1. It is a correction, not a feature, so question 5 does not apply. It narrows the set of legal programs only for binders that come from generated output.

**Erratum (Rd6, E-L1, §9.5, §8, `Sym`, I21).** These changes close gaps in 0.6. They add no feature, so question 5 does not apply.
- **Rd6.** It fixes the reading of texts that 0.6 left unspecified. It rejects only texts that had no stated reading.
- **§9.5.** It defines arithmetic that the experiments already relied on. It adds no error.
- **The end of §8.** The observable-result paragraph restricts implementations, not programs.
- **`Sym`.** The new condition narrows only the experimental interface of §20, so that every identifier in a Syntax value can be written in source (I21).

### Version 0.7

- adds effects and trace records to the observable result, and constrains parallel evaluation to it (§8);
- adds `trace` to the Prelude (§9.6);
- fixes the compile-time effect condition of G3 as PURE, with E-G5, and stops expansion when a prefix has any static error (G2);
- requires module initialisation to be PURE (EF3 ※); since 0.6 had no effects, this narrows no 0.6 program;
- adds C32 and I22;
- adds the effect clauses of the Type and Effect Specification (Part II);
- adds no keyword and no kernel form, and fills no new matrix cell.

**Narrowing.** 0.7 does not keep every 0.6 program legal. EX1 ※ rejects every match that cannot be shown exhaustive. Experiments 7, 13 and 28 have been restated accordingly. This follows A7: whether a match is exhaustive can be decided from the syntax and the types, so the error belongs at compile time. Compatibility with 0.6 is not a goal.

**Question 5.** 0.6 cannot write a program that performs input or output. 0.7, together with Part II, can write one in which every effectful call is visible in the source, and whose effects can be served by a Test platform instead of a CLI platform.

**Clarification erratum (0.7).** Driven by writing *A Tutorial on Due (0.7)*, these edits close wording gaps without changing any axiom, judgement or legal program, so question 5 does not apply:
- **§5, §6.1, §16:** note empty `fn` parameter lists `[]` and align the Prelude list with HO1 ※.
- **Rs9:** state explicitly that a stray `Label` outside parameter lists and quotation skeletons is E-S1 (matching §16).
- **Q7:** state explicitly that nested quotation covers both the skeleton and hole expressions.
- **Dy1:** state explicitly that the empty Form `Form()` is a valid empty environment.
- **G5, E-G4:** clarify the 3-element `def` shape and the E-G4 diagnostic wording.
- **§20:** make `Syntax.binding` total on `Syntax`, returning `None` outside Bound `Id`/`Label`.
- **Part II (NM2, CP1″):** scope NM2 explicitly to function-typed `e`, and align CP1″'s notation with FT1/CP1.

**Part I of 0.7 is frozen.** Part II is frozen only after it has been merged with the Type and Effect Specification. Further changes are driven by implementation and by real programs, under question 5.

---

## §19 Acceptance experiments

Unless stated otherwise, Experiments 1–21 are written in one module, in the order given, and their names do not clash. Experiments 22, 26 and 35 are appended to that module, in that order. Every other staging experiment, and every experiment that expects a static error, is compiled on its own. An experiment that ends in a run-time error is run on its own.

**Experiment 1: matching by binding identity (S4 row three, C2)**

```
[def f [fn [n: Int] Int n]]
[def is-f [fn [s: Syntax] Bool
  [match s
    [case [template [f [unquote _]]] true]
    [case _ false]]]]
[def h [fn [f: Int] Syntax [template [f 1]]]]
```

Expected:
- `[is-f [template [f 1]]]` is `true`.
- `[is-f [h 0]]` is `false`. The text is the same, but β refers to the parameter of h.
- `[is-f [quote [f 1]]]` is `false`. The target is Unbound and lacks β.

**Experiment 2: structural matching from any origin (S4 row one, C3, C7)**

```
[def g [fn [n: Int] Int n]]
[def r [fn [s: Syntax] Int
  [match s
    [case [quote [g [unquote _]]] 1]
    [case [quote g] 2]
    [case _ 0]]]]
```

Expected:
- `[r [quote [g 1]]]` is `1`.
- `[r [template [g 1]]]` is `1`.
- `[r [Sym "g"]]` is `2`.
- `[= [Sym "g"] [quote g]]` is `true`.
- `[= [Sym "fn"] [quote fn]]` is `true`.

**Experiment 3: keywords as data (S4 row two, Rs2, Rs7)**

```
[def is-fn [fn [s: Syntax] Bool
  [match s
    [case [quote [fn [unquote ps] [unquote r] [splice b]]] true]
    [case _ false]]]]
```

Expected:
- `[is-fn [quote [fn [n: Int] Int n]]]` is `true`.
- `[is-fn [quote [fun [n: Int] Int n]]]` is `false`.
- `[quote [a fn]]` is legal.
- `[template [a fn]]` is E-N3.

**Experiment 4: mutual recursion without rec (C1)**

```
[def is-even [fn [n: Int] Bool [match n [case 0 true]  [case _ [is-odd  [- n 1]]]]]]
[def is-odd  [fn [n: Int] Bool [match n [case 0 false] [case _ [is-even [- n 1]]]]]]
```

Expected: `[is-even 10]` is `true`.

**Experiment 5: initialisation check (Rs11, C10, I5)**

Compiled on its own:

```
[def id [fn [n: Int] Int n]]
[def a [id b]]
[def b 1]
```

Expected: E-N4.

Run on its own:

```
[def get [fn [] Int c]]
[def d [get]]
[def c 1]
```

Expected:
- The static check passes: Direct([get]) = {β_get}, and get comes before d.
- At run time, get reads the uninitialised c, and evaluation stops with `uninitialized`.

**Experiment 6: template instances are independent (C6, I7)**

```
[def mk [fn [] Syntax [template [fn [y: Int] Int y]]]]
```

Expected:
- `[= [mk] [mk]]` is `false`. The two evaluations introduce different binders.
- `[= [quote [fn [y: Int] Int y]] [quote [fn [y: Int] Int y]]]` is `true`.

**Experiment 7: scope and formation of pattern variables (Rs6, WF-P1, WF-P3)**

Assume y is defined in no enclosing scope. Each row is compiled on its own, as the first branch of a match over a Syntax scrutinee whose last branch is irrefutable and has the same type (EX1 ※).

| Branch | Expected |
|---|---|
| `[case [quote [b [unquote z]]] z]` | legal |
| `[case [quote [b [unquote z]]] y]` | E-N1 |
| `[case [quote [f [unquote x] [unquote x]]] x]` | E-P1 |
| `[case [quote [f [splice a] [splice b]]] a]` | E-Q3 |

**Experiment 8: activation independence under recursion (Ev1, I12)**

```
[def fact [fn [n: Int] Int
  [def m n]
  [match m
    [case 0 1]
    [case _ [* [fact [- m 1]] m]]]]]
```

Expected: `[fact 5]` is `120`.

**Experiment 9: closures capture their own environment (Ev4, C12)**

```
[def adder [fn [n: Int] [-> Int Int] [fn [k: Int] Int [+ k n]]]]
[def a5 [adder 5]]
[def a7 [adder 7]]
```

Expected: `[a5 1]` is `6` and `[a7 1]` is `8`. Function types are written by FT1 ※.

**Experiment 10: the two contexts of `_` (P1, H1, H3, Rs9)**

```
[def p [fn [s: Syntax] Int
  [match s
    [case [quote [f _]] 1]
    [case [quote [f [unquote _]]] 2]
    [case _ 3]]]]
```

Expected:
- `[p [quote [f _]]]` is `1`.
- `[p [quote [f 1]]]` is `2`.
- `[p [quote [g 1]]]` is `3`.
- `[def w _]` is E-N6 (compiled on its own).

**Experiment 11: matching is not equality (C11, C13)**

```
[def x 10]
```

Expected:
- `[= [quote x] [quote y]]` is `false`.
- `[= [quote [f _]] [quote [f _]]]` is `true`.
- `[= [quote x] [template x]]` is `false`.
- `[match [template x] [case [quote x] true] [case _ false]]` is `true`.
- `[= [template x] [template x]]` is `true`.

**Experiment 12: the resolution environment of pattern skeletons (Rs6–Rs8, C14)**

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

Expected:
- `[g1 [template [f 1]]]` is the Syntax `1`.
- `[g1 [quote [f 1]]]` returns the original `[f 1]`.
- `[g2 [quote [f 1]]]` and `[g2 [template [f 1]]]` are both the Syntax `1`.
- If zz is undefined, `[case [template [zz [unquote a]]] a]` is E-N1 (compiled on its own, framed as in Experiment 7).

**Experiment 13: coverage of WF-P2, and the legal alternative**

Each row is compiled on its own, framed as in Experiment 7.

| Branch | Expected |
|---|---|
| `[case [template [fn [y: Int] Int y]] 1]` | E-P2 (fn parameter) |
| `[case [template [def y 1]] 1]` | E-P2 (def name) |
| `[case [template [match [unquote e] [case w w]]] 1]` | E-P2 (pattern variable inside the fragment) |
| `[case [template [fn [unquote ps] Int [unquote b]]] b]` | legal |

The last branch matches `[mk]` from Experiment 6: ps is bound to the parameter list, and b to the identifier y in the body.

**Experiment 14: activations told apart (C16, I15)**

```
[def mk-ref [fn [n: Int] [Ref Int] [def x n] [ref x]]]
[def mk-tx  [fn [n: Int] Syntax    [def x n] [template x]]]
```

Expected:
- `[= [mk-ref 1] [mk-ref 1]]` is `false`.
- `[= [deref [mk-ref 1]] [deref [mk-ref 1]]]` is `true`.
- `[= [mk-tx 1] [mk-tx 2]]` is `true`.

**Experiment 15: equality within one activation (I15)**

```
[def same [fn [] Bool [def x 1] [= [ref x] [ref x]]]]
```

Expected: `[same]` is `true`.

**Experiment 16: forward references and the initialisation boundary (C15, Rs11, Ev3)**

```
[def ra2 [ref rb2]]
[def rb2 1]
[def rc2 [deref ra2]]
```

Expected: the static check passes, and rc2 is `1`.

Run on its own:

```
[def ra [ref rb]]
[def rc [deref ra]]
[def rb 1]
```

Expected:
- The static check passes.
- When rc is evaluated, evaluation stops with `uninitialized`.

Compiled on its own: `[def c2 [deref b2]] [def b2 1]` is E-N4.

**Experiment 17: formation of ref (Rs10)**

| Expression | Expected |
|---|---|
| `[ref 42]` | E-R1 |
| `[ref [+ 1 2]]` | E-R1 |
| `[ref fn]` | E-N3 |
| `[def ref 1]` | E-N3 |
| `[quote [ref x]]` | legal; `ref` is Keyword data |
| `[template [ref x]]` | legal; x resolves to Experiment 11's x |

**Experiment 18: Syntax and Ref are kept apart (I14, T-Q)**

`[template [g [unquote [ref x]]]]` is a type error ※. A Ref is not one of the types an unquote hole accepts.

**Experiment 19: resolve establishes binding identity (C17, C18, Dy6)**

```
[def h-env [fn [f: Int] Syntax [template f]]]
```

| Expression | Expected |
|---|---|
| `[is-f [resolve [quote [f 1]] [template f]]]` | `true` |
| `[is-f [resolve [quote [f 1]] [h-env 0]]]` | `false` |
| `[is-f [quote [f 1]]]` | `false` |
| `[is-f [resolve [template [f 1]] [h-env 0]]]` | `true` (Dy6) |

**Experiment 20: strictness of resolve (Dy1–Dy3, Dy7, Dy8)**

```
[def e1  [template f]]
[def e2  [h-env 0]]
[def dup [template [[unquote e1] [unquote e2]]]]
[def kq  [Sym "quote"]]
[def s-q [quote [f [[unquote kq] a]]]]
```

| Expression | Expected |
|---|---|
| `[resolve [quote [zz 1]] [template f]]` | `unresolved` |
| `[resolve [quote [+ 1 2]] [template f]]` | `unresolved` (Dy3) |
| `[resolve [quote [+ 1 2]] [template +]]` | succeeds |
| `[resolve [quote [f fn]] [template f]]` | `unresolved` (Rs2) |
| `[resolve s-q [template f]]` | `unresolved` (Dy8) |
| `[resolve [quote [f 1]] [quote f]]` | `bad-env` (Dy1) |
| `[resolve [quote [f 1]] dup]` | `bad-env` (Dy2) |

**Experiment 21: binders introduced by resolve (Dy5, C19)**

```
[def src [quote [fn [y: Int] Int y]]]
[def linked [fn [s: Syntax] Bool
  [match s
    [case [template [fn [[unquote l] Int] Int [unquote b]]]
      [= [Syntax.binding l] [Syntax.binding b]]]
    [case _ false]]]]
```

Expected:
- `[= [resolve src [template f]] [resolve src [template f]]]` is `false`.
- `[linked [resolve src [template f]]]` is `true`.
- `[linked [mk]]` is `true`.

*Note.* `[linked src]` is also `true`, but only vacuously: on unresolved input both sides are `None`. It is evidence of nothing.

**Experiment 22: generation, insertion and chaining (G1–G7, Q4, C22, C28)**

```
[def make-const [fn [name: Syntax n: Int] [List Syntax]
  [list [template [def [unquote name] [unquote n]]]]]]
[splice [make-const [quote ten] 10]]
[def eleven [+ ten 1]]
[def gen-twelve [fn [] [List Syntax]
  [list [template [def twelve [+ eleven 1]]]]]]
[splice [gen-twelve]]
```

Expected:
- eleven is `11`, and twelve is `12`.
- `[unquote n]` with n : Int inserts the literal `10`.
- `ten` is an Unbound binder in the output and receives ⟨dyn, k⟩ (G6).
- The second generator refers to `eleven`, which is visible in its own segment, and its output lands in a later segment, where `eleven` is still in Γ (Rs13).

**Experiment 23: a string is not code (Q4, C25)**

```
[def gen-str [fn [] [List Syntax]
  [list [template [def code-str [unquote "[+ 1 2]"]]]]]]
[splice [gen-str]]
```

Expected: `[= code-str "[+ 1 2]"]` is `true`. code-str is not `3`.

**Experiment 24: the splice barrier and module-wide names (Rs12, C27)**

```
[def no-decls [fn [] [List Syntax] [list]]]
```

Each row is compiled on its own, with no-decls above it.

| Module tail | Expected |
|---|---|
| `[def early [fn [] Int late]] [splice [no-decls]] [def late 1]` | E-N1 (late is beyond the barrier) |
| `[splice [no-decls]] [def early2 [fn [] Int late2]] [def late2 1]` | legal; a forward reference within one segment |
| `[splice [make-const [quote dupname] 1]] [def dupname 2]` | E-N2 (module-wide) |

Rows that use make-const include Experiment 22's definition of it above the splice.

**Experiment 25: closedness (Rs13, E-G3, C26)**

```
[def leak [fn [k: Int] [List Syntax] [list [template [def leaked k]]]]]
[splice [leak 1]]
```

Expected: E-G3. The k in the output is bound to the parameter of leak, which is not in Γ at module level.

For comparison, in a separate module:

```
[def no-leak [fn [k: Int] [List Syntax] [list [template [def kept [unquote k]]]]]]
[splice [no-leak 1]]
```

Expected: legal, and kept is `1`. Here the value was inserted, not the binding.

**Experiment 26: template output keeps bindings, quote output lands (C23)**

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
```

Expected:
- `[shadow-t 1]` is `100`. The body identifier keeps the β of the module's base, and Rs13 accepts it even though the parameter shadows the text.
- `[shadow-q 1]` is `1`. The body identifier is Unbound and resolves where it lands, to the parameter.

**Experiment 27: output shape (G5, E-G2, C24)**

Each row is compiled on its own.

| Declaration | Expected |
|---|---|
| `[splice [list [template 1]]]` | E-G2 |
| `[splice [list [quote [ref x]]]]` | E-G2 |
| `[splice [list]]` | legal; inserts nothing |

**Experiment 28: compile-time failure (G4, E-G1)**

Compiled on its own:

```
[def bad-gen [fn [] [List Syntax]
  [list [template [def out [unquote [resolve [quote [zz 1]] [template +]]]]]]]]
[splice [bad-gen]]
```

Expected: E-G1 (`unresolved` during compile-time evaluation).

Compiled on its own:

```
[def pick [fn [n: Int] [List Syntax] [match n [case 0 [list]]]]]
```

Expected: E-TX1 ※. Int is not a closed type, and the match has no irrefutable branch.

**Experiment 29: positions and hole types (E-Q1, E-Q4, T-Q, T-G)**

```
[def xs0 [list [quote a]]]
```

Each row is compiled on its own, with xs0 above it.

| Expression or declaration | Expected |
|---|---|
| `[def t1 [template [splice xs0]]]` | E-Q4 |
| `[def t2 [fn [] Int [splice xs0]]]` | E-Q1 |
| `[def t3 [template [f [unquote [fn [] Int 1]]]]]` | type error ※ |
| `[splice [list 1 2]]` | type error ※ (T-G) |
| `[def t4 [template [g [unquote true]]]]` | legal; inserts `Bool(true)` |

**Experiment 30: a template-made name is not a new name (G6, E-G4, I20)**

Compiled on its own, with Experiment 22's make-const above it:

```
[splice [make-const [template +] 1]]
```

Expected: E-G4. The binder would carry the β of the Prelude's `+`, which already has a binder occurrence.

**Experiment 31: no capture of a module binding (G6, E-G4, I20)**

Compiled on its own:

```
[def base2 1]
[def base2-t [template base2]]
[def gen-cap [fn [] [List Syntax]
  [list [template [def cap [fn [] Int [def [unquote base2-t] 2] base2]]]]]]
[splice [gen-cap]]
```

Expected: E-G4. The inner `def` would carry the β of the module's base2, and the body reference to base2 would then have two definitions it could mean.

**Experiment 32: one evaluated fragment, inserted twice (G6, E-G4, I20)**

Compiled on its own:

```
[def frag [template [fn [k: Int] Int k]]]
[def twice-frag [fn [] [List Syntax]
  [list [template [def id1 [unquote frag]]]
        [template [def id2 [unquote frag]]]]]]
[splice [twice-frag]]
```

Expected: E-G4. Both copies carry the same k.

For comparison, in a separate module:

```
[def mk-id [fn [] Syntax [template [fn [k: Int] Int k]]]]
[def twice-id [fn [] [List Syntax]
  [list [template [def id3 [unquote [mk-id]]]]
        [template [def id4 [unquote [mk-id]]]]]]]
[splice [twice-id]]
```

Expected: legal, and `[id4 7]` is `7`. Each call of mk-id gives a fresh k (Q3).

**Experiment 33: repeated generation stays legal (Q3, Fresh, I20)**

Compiled on its own:

```
[def make-scaler [fn [name: Syntax n: Int] [List Syntax]
  [list [template [def [unquote name] [fn [k: Int] Int [* k [unquote n]]]]]]]]
[splice [make-scaler [quote double] 2]]
[splice [make-scaler [quote triple] 3]]
```

Expected: legal. `[double 5]` is `10` and `[triple 5]` is `15`. The two splices run in separate compile-time activations (G4). Under the definition of Fresh, the two k are still distinct.

**Experiment 34: an unused read is still a read (§8 observable result, C30)**

Run on its own:

```
[def ra3 [ref rb3]]
[def z [* 0 [deref ra3]]]
[def rb3 1]
```

Expected:
- The static check passes: Direct of z's expression is {β_\*, β_deref, β_ra3}, and ra3 comes before z.
- When z is evaluated, evaluation stops with `uninitialized`.

An implementation that reduces `[* 0 …]` to `0` without performing the read does not conform.

**Experiment 35: compile time and run time agree (G4, §2.3, C31)**

Appended to the main module, after Experiment 26:

```
[def gen-fact [fn [] [List Syntax]
  [list [template [def fact5-ct [unquote [fact 5]]]]]]]
[splice [gen-fact]]
```

Expected:
- fact5-ct is `120`.
- `[= fact5-ct [fact 5]]` is `true`.

The hole is evaluated at compile time, using Experiment 8's fact. The comparison is evaluated at run time.

**Experiment 36: reading and integers (Rd6, E-L1, §9.5)**

Each row is compiled on its own.

| Source | Expected |
|---|---|
| `[def m1 -1] [def m2 [- 0 1]] [def m3 [= m1 m2]]` | legal; m3 is `true`. `-1` is an integer, and `-` alone is an identifier |
| `[def n1 1_000]` | E-L1 (rule 3) |
| `[def a:b 1]` | E-L1 (rule 7) |
| `[def f1 [fn [x:: Int] Int 1]]` | E-L1 (rule 7) |
| `［def x 1］` | E-L1; the diagnostic names `[` and `]` |
| `[def s1 "a\qb"]` | E-L1 (unknown escape) |
| `[def s3 "x;y [z]"]` | legal; s3 is the string `x;y [z]` |
| `[def big [* 1000000000000 1000000000000]] [def ok [= big 1000000000000000000000000]]` | legal; ok is `true`, and there is no overflow |

**Experiment 37: `Sym` yields only writable identifiers (§20, I21, C29)**

Each of the first seven rows is run on its own, as `[def y E]`.

| E | Expected |
|---|---|
| `[Sym "a b"]` | `bad-sym` (two tokens) |
| `[Sym ""]` | `bad-sym` (no token) |
| `[Sym "_"]` | `bad-sym` (reads as Wild) |
| `[Sym "x:"]` | `bad-sym` (reads as a Label) |
| `[Sym "1"]` | `bad-sym` (reads as an Int) |
| `[Sym "a;"]` | `bad-sym` (what is read has text `a`, not `a;`) |
| `[Sym "ref"]` | succeeds; the result is a Keyword |

Compiled on its own:

```
[splice [list [template [def [unquote [Sym "a b"]] 1]]]]
```

Expected: E-G1 (`bad-sym` during compile-time evaluation).

**Implementation self-checks** (not user-visible experiments):
- After compilation, visit every Bound identifier and assert I11 and I19.
- Assert I13, I14 and I21 for every Syntax value built by evaluation, at compile time or at run time, including every result of `resolve` and every output of G4.
- Assert I16 on every cell write.
- Assert I17: no compile-time cell is referenced by the expanded program.
- Assert I18: the expanded module contains no top-level splice.
- Assert I20: no β is the identity of two binder occurrences in the expanded module and the Prelude.
- Round trip: for every Syntax value s built by evaluation whose identifiers are all Unbound or Keyword, assert `Read(Print(s)) ≡ s`, where Print is the implementation's printer. Bound identifiers are excluded by design, because Bound cannot be read (I3).
- If G4 output from an earlier compilation is reused, assert that its k have been renumbered to fresh values (Note on G4).
- For any parallel evaluation, assert that trace records are emitted in the order sequential evaluation would produce (§8).

---

## §20 Experimental interface (not part of the language proper)

- `[Syntax.binding s] : Syntax → [Option BindingId]`: returns `Some(β)` when `s` is `Id⟨_, Bound β⟩` or `Label(⟨_, Bound β⟩)`, and `None` otherwise (including Unbound or Keyword identifiers and any non-Id, non-Label Syntax value).
- `BindingId` is an opaque type. Its only operation is `=`.
- `[Sym t]`: if reading the string t by Rd1–Rd6 yields exactly one Id, and that Id's text is t, the result is that Id. So `[Sym "ref"]` is a Keyword. In every other case, including any text that would be E-L1, evaluation stops with `bad-sym`. During G4 this becomes E-G1 (§17).

---

## §21 Position on hygiene

This version **does not claim** to be a complete hygienic macro system, for these reasons:
- there is no expansion at use sites and no user-defined syntax;
- generation happens only at declaration level;
- holes in binder positions are not linked to references inside the fragment;
- nested quotation is not supported;
- matching does not respect α-equivalence.

What this version provides is a foundation for hygiene, together with one checked route for generated code:
- the three identities are separate, and each is observed by exactly one form (§2.4);
- identifiers in a skeleton are never captured by local pattern variables (C14);
- the bindings of different template instances are disjoint (I7);
- dynamic resolution takes an explicit environment, and only bindings the caller can name can enter it (C18);
- output made by template keeps its bindings through insertion, even where the text is shadowed (C23);
- output cannot capture a generator's activation or locals (C26, I17);
- expansion is finite and never triggers further expansion (I18);
- generation performs no effect (C32).

**Design decision (activation and Syntax).** A Syntax value carries structural identity and binding identity, and never activation identity. A program that needs to tell activations apart uses `ref` (C16).

**Design decision (formerly open problem 1: compiling generated code).**
- Generated code is compiled only after a top-level splice has inserted it.
- It is compiled as source, with Rs13 added (G7).
- Type checking and the initialisation check happen at that point, and only there.

---

## §22 Open problems

1. **α-equivalence matching.**
2. **Nested quotation**, including quotation inside the input of `resolve` (Dy8), and therefore the writing of generators that generate generators.
3. **Modules and paths**, including how to reach a shadowed Prelude name by text (C9) and whether generation may cross module boundaries. Direction: the explicit environment of `resolve` is the seed of an import list, and module design should extend that model rather than invent a second one. Until this is decided, generation across modules is not supported.
4. **Closed sum type declarations** (Part II, Note on EX1).

**Standing constraint.** No decision on any of these problems may require run-time eval, or require Γ to be reflected as a value.

**Excluded, not open.**
- **Assignment.** It needs an axiom of its own, and it may not enter by way of `ref` (A9, I16).
- **Generation in expression position, macros, AST transformation APIs, compile-time reflection.** Each of these would turn A10's single checked route into a general rewriting system. A proposal to reopen any of them must answer question 5 of §18 first.
- **Effect polymorphism (v1).** Pure and effectful higher-order functions are separate Prelude names (HO1). Reopening it must answer question 5.

---

# Part II — Type and Effect Specification: effect clauses (draft for merge)

> Status: these clauses are written to be merged into the Type and Effect Specification. Rule numbers, error codes (E-TE\*, E-TX\*) and hint codes (H-E\*) are provisional. Hints are never errors and affect no judgement.

## T1 Function types

| Rule | Content |
|---|---|
| FT1 | A function type is written `[-> T₁ … Tₙ R]` (PURE) or `[=> T₁ … Tₙ R]` (EFFECTFUL), n ≥ 0. Every function type carries its parameter types, its result type and its effect |
| FT2 | An `fn` writes every parameter type and its result type (§5). It writes no effect. Its effect is given by EF1. A binder that holds it shows that effect in its text (NM1) |

## T2 Effects

| Rule | Content |
|---|---|
| EF1 | An expression is EFFECTFUL exactly when it contains, in a counted position, an application whose head has a `[=> …]` type. **Not counted:** the body of any `fn`, including the case where the expression itself is an `fn`, because evaluating an `fn` only builds a closure (Ev4); and the skeleton of any quotation. **Counted:** everything else, including `def`s in a body, `case` branches and hole expressions. An `fn` has type `[=> …]` if its body is EFFECTFUL, and `[-> …]` otherwise. Every expression that is not EFFECTFUL is PURE |
| EF2 | **Call head.** The head of an application whose type is `[=> …]` must be an identifier whose text ends in `!`. Otherwise E-TE2 |
| EF3 | **Module initialisation.** The expression of every `def` at the top level of a module must be PURE. This covers `def`s written in the source and `def`s inserted by G6. It is checked on every prefix by G2 and on the expanded module by G7. Otherwise E-TE3. `def`s in an `fn` body or a `case` branch are not affected; EF1 counts them toward the effect of their enclosing `fn` |

*Note on EF1.* By NM1 and EF2, in a program that compiles, an application is EFFECTFUL exactly when its head is an identifier ending in `!`. So EF1 is a syntactic scan, and effects need no fixed-point analysis, even under mutual recursion: every function's effect is already declared by its name. Effects are part of the interface, and EF1 only checks that the body agrees with it.

*Note on EF3.* G4 evaluates every top-level `def` of the prefix, once for each top-level splice. Without EF3, an effectful initialiser would run at compile time, possibly several times, and then again at run time. G2 stops compilation at any static error in the prefix, so G4 never runs on a prefix that violates EF3. Together they make every compile-time activation PURE, which is what C32 and the Note on G4 rely on. EF3 does not prevent defining effectful functions at module level. `[def main! [fn [] Int [emit! 1]]]` is legal, because its expression is an `fn` and so is PURE by EF1. Effects enter a program only when the Platform calls an effectful function such as `main!` (Platform specification).

## T3 Naming

| Rule | Content |
|---|---|
| NM1 | Let a binder have a function type: a `def` name, the identifier in a parameter label, a pattern variable, or a constructor field ※. Its text ends in `!` exactly when that type is `[=> …]`. A binder whose type is not a function type must not end in `!`. Any violation is E-TE1 |
| NM2 | When `e` has a function type, a `def` whose name ends in `!` gives its binder a `[=> …]` type, and `e` is checked against that type under CP1. If `e` has a `[-> …]` type, the compiler may report H-E1. (If `e` does not have a function type, NM1 reports E-TE1) |

Data obtained from an effectful call takes no `!`. In `[def data [read! path]]`, `data` stays as written.

## T4 Pure-to-Effectful Compatibility

| Rule | Content |
|---|---|
| CP1 | **Slots.** Where a slot expects `[=> T₁ … Tₙ R]`, a value of type `[-> T₁ … Tₙ R]` is accepted, and the slot keeps the effectful type. The slots are: (a) an argument for a parameter; (b) the result of an `fn` checked against R; (c) the value of a `def` whose name ends in `!` |
| CP1′ | **Tail positions.** A slot's expected type passes into tail positions. If the expression in a slot is a `match`, the last expression of each branch body stands in that same slot, recursively. Outside a slot, the branches of a `match` must have exactly the same type. No merging is done |
| CP1″ | **List elements.** In `[list e…]`, if every element has type `[-> T₁ … Tₙ R]` or `[=> T₁ … Tₙ R]` and at least one is effectful, the element type is `[=> T₁ … Tₙ R]`. This is the only rule that merges types |
| CP2 | The converse is never accepted. CP1 does not apply beneath a type constructor: `[List [-> A B]]` is not accepted for `[List [=> A B]]`, and the parameter and result types inside a function type must match exactly. Converting such a type must be written explicitly (compare T-Q) |
| CP3 | A call through a `[=> …]` type is EFFECTFUL, whatever function value it carries (EF1). A pure function accepted by CP1 does not become effectful. Only the call site is treated as effectful |

*Note.* CP1 is a compatibility rule at the slots it names, not a subtyping relation. CP1′ moves a slot to the tail positions without creating a new slot, and CP2 keeps the rule from spreading into subtyping. A `match` outside a slot needs no merge rule: if its branches mixed `[->]` and `[=>]`, its value would appear in a position where no `[=> …]` type is expected—for example, as a call head (rejected by EF2) or as the value of a `def` without `!` (rejected by NM1).

## T5 Higher-order functions (v1)

| Rule | Content |
|---|---|
| HO1 | `map : [-> [-> A B] [List A] [List B]]` and `map! : [=> [=> A B] [List A] [List B]]`. `fold : [-> [-> S A S] S [List A] S]` and `fold! : [=> [=> S A S] S [List A] S]`. `for_each! : [=> [=> A Unit] [List A] Unit]` has the effectful form only. `Unit` ※. The v1 Prelude adds no other `!` variants |
| HO2 | All of them apply their function argument to the elements from left to right, and the result keeps the input order. `map!`, `fold!` and `for_each!` complete each call before starting the next, along the token chain ※ |
| HO3 | An implementation may evaluate `map` in parallel, provided the observable result is that of §8. This is an instance of §8, not an additional permission |
| HO4 | If the argument given to `map!` or `fold!` has a `[-> …]` type before CP1 is applied, the compiler may report H-E2, suggesting the pure variant. It may not reject the program or rewrite it. Suppressing hints is a tool option, not part of the language |

*Note on HO3.* §8 already lets any PURE computation, `fold` included, be evaluated by any means that preserves the observable result. In general, the result of `fold` depends on the order in which its function is applied. So §8 admits a parallel `fold` only when the implementation can show the result is the same: the same value, the same first error, and the same trace records in the same order.

## T6 Exhaustiveness

| Rule | Content |
|---|---|
| EX1 | Every `match` must be exhaustive. A match is exhaustive when (a) some branch has an irrefutable pattern (a bare `_` or a variable), or (b) the scrutinee has a closed type and the branches cover every constructor, checked recursively for constructor arguments. The closed types are Bool (`true`/`false`), Option, Result and closed sum types ※. Int, String, Syntax, BindingId, Ref and function types are not closed, so they require (a). Quotation patterns never count toward coverage. Otherwise E-TX1 |
| EX2 | A branch is unreachable when it follows an irrefutable branch, when it repeats an earlier literal pattern, or when every constructor it covers is already covered by earlier branches. An unreachable branch is E-TX2. This follows the principle behind WF-P2: a program that can never do what it appears to do is not accepted |

*Note.* The declaration syntax for closed sum types is not fixed in this version (open problem 4). It must first be stress-tested against nested sum types, Option combined with Result, named constructors, constructors with arguments, nested matches and recursive data. Whether it becomes a kernel form or a form derived from `def` must answer §18. A full ML-style pattern system is not a goal.

## T7 Effect Requirements

| Rule | Content |
|---|---|
| ER1 | The Effect Requirements of an expanded module M′ are the effect primitives whose β occurs in M′. The definition is deliberately syntactic and conservative: unreachable code also counts. `trace` is not an effect primitive (§9.6) |

*Note.* Platform Implementations and Capability Grants are outside this specification. The conditions Requirements ⊆ Implementations and Requirements ⊆ Grants are checked by the Platform specification. Under EF3, module initialisation performs no effect, so every effect a program performs happens inside a call made by the Platform.

## T8 Errors and hints

| Code | Meaning |
|---|---|
| E-TE1 | naming violation (NM1) |
| E-TE2 | effectful call whose head is not an identifier ending in `!` (EF2) |
| E-TE3 | top-level module `def` whose expression is not PURE (EF3) |
| E-TX1 | match not exhaustive (EX1) |
| E-TX2 | unreachable branch (EX2) |
| H-E1 | a `def` ending in `!` holds a PURE function (NM2) |
| H-E2 | `map!` or `fold!` given a PURE function; the pure variant is suggested (HO4) |

## T9 Acceptance experiments

Assume a Test-platform primitive `emit! : [=> Int Int]`, which records its argument and returns it. Each row is compiled on its own.

| No. | Source | Expected |
|---|---|---|
| TE1 | `[def bad [fn [n: Int] Int [emit! n]]]` | E-TE1 |
| TE1′ | `[def ok! [fn [n: Int] Int [emit! n]]]` | legal |
| TE2 | `[def run! [fn [] Int [def v [emit! 1]] v]]` | legal; v is data, and a local `def` is not affected by EF3 |
| TE2′ | `[def run2! [fn [] Int [def v! [emit! 1]] v!]]` | E-TE1 |
| TE3 | `[def get [fn [] [=> Int Int] emit!]]` `[def use! [fn [] Int [[get] 1]]]` | E-TE2 |
| TE3′ | `[def get [fn [] [=> Int Int] emit!]]` `[def use2! [fn [] Int [def e! [get]] [e! 1]]]` | legal; get is PURE, since it returns `emit!` without calling it |
| TE4 | `[def apply! [fn [f!: [=> Int Int] n: Int] Int [f! n]]]` `[def inc [fn [n: Int] Int [+ n 1]]]` `[def r! [fn [] Int [apply! inc 1]]]` | legal (CP1); calling r! yields `2` |
| TE4′ | `[def apply [fn [f: [-> Int Int] n: Int] Int [f n]]]` `[def r2 [apply emit! 1]]` | type error (CP2) |
| TE5 | `[def t [fn [b: Bool] Int [match b [case true 1]]]]` | E-TX1 |
| TE5′ | `[def t2 [fn [b: Bool] Int [match b [case true 1] [case false 0] [case _ 2]]]]` | E-TX2 |
| TE6 | `[def tr [map [fn [n: Int] Int [trace n]] [list 1 2 3]]]` | legal; trace records 1, 2, 3 in that order, even if evaluated in parallel (§8, HO3) |
| TE7 | `[splice [list [template [def z [unquote [emit! 1]]]]]]` | E-G5 |
| TE8 | `[def x [emit! 1]]` | E-TE3 |
| TE8′ | `[def main! [fn [] Int [emit! 1]]]` | legal; the expression is an `fn`, so it is PURE (EF1) |
| TE9 | `[def x [emit! 1]]` `[def none [fn [] [List Syntax] [list]]]` `[splice [none]]` | E-TE3, reported by G2. G4 is not performed, so `emit!` never runs at compile time |
| TE10 | `[splice [list [quote [def y [emit! 1]]]]]` | E-TE3, reported by G7. The generator is PURE, since a quote skeleton is not counted, but the inserted `def` is not |
| TE11 | `[def inc [fn [n: Int] Int [+ n 1]]]` `[def pick [fn [b: Bool] [=> Int Int] [match b [case true emit!] [case false inc]]]]` | legal (CP1 slot (b), CP1′); pick is PURE |

# Part III — Tool Specification (`due`)

> Status: this part specifies the command-line tool `due`. It is not part of the language: Parts I and II alone determine what a program means. Rule numbers (CL\*), error codes (E-CL\*), hint codes (H-C\*) and exit codes are provisional. ※ marks a point defined by Part I, Part II or the Platform specification.

## D1 Scope and principles

| Rule | Content |
|---|---|
| CL1 | **No option changes a judgement.** No command or option changes any of these: whether the program is accepted, any static error, the value, the first run-time error, the effect sequence, the run-time trace records (§8 ※) or the compile-time trace diagnostics (CL8). Options only choose the output format, which hints are shown, parallelism, the Platform, the grants and where output goes. The choice of Platform never affects S1–S5. It only affects the checks of D6 and what happens at run time |
| CL2 | **Same diagnostics.** `check`, `expand`, `reqs`, `build`, `run` and `test` run the same static pipeline (D3). They report the same static errors and stop at the same point (G2 ※). `expand`, `reqs` and `build` produce no result for a module that has a static error |
| CL3 | **No compile-time platform.** No command or option gives a compile-time activation access to effects (C32, EF3 ※). No option relaxes or turns off EF2, EF3, NM1, EX1, EX2 or any other rule of Part I or Part II |

## D2 Invocation

```
due <command> [options] <file> [-- <args>…]
due explain <code>
due version
due help [<command>]
```

- `<file>` names the module. Version 0.7 covers a single module (§0 ※). How other modules are located is open (OP-T3, §22 problem 3 ※).
- Everything after `--` is passed unchanged to the Platform as program arguments. Only `run` and `test` accept `--`. The Platform specification ※ defines what the arguments mean.
- Options may appear in any order before `<file>`. If an option is repeated, the last one wins, except `--grant`, which accumulates.
- Each of the following is E-CL1 (exit 64): an unknown command, an unknown option, an invalid option value, an option the command does not accept, a `--platform` name the tool does not know, or `build` without `--out`.

## D3 Static pipeline

Every command except `explain`, `version` and `help` starts with these stages, in this order:

| Stage | Content | Source |
|---|---|---|
| S1 parse | read and parse `<file>` | §4, §5 ※ |
| S2 prefix | for each top-level splice in source order, check its prefix Pᵢ. **Stop at the first prefix that has a static error** | G2, EF3 ※ |
| S3 splice | check that eᵢ is PURE, build the compile-time activation, evaluate eᵢ, check the output and insert it | G3–G6 ※ |
| S4 module | check the expanded module M′ | G7, Rs13, T1–T6 ※ |
| S5 requirements | compute the Effect Requirements of M′ | ER1 ※ |

S2 and S3 alternate splice by splice, as G1 ※ requires.

| Rule | Content |
|---|---|
| CL10 | **Errors in S3** are static errors (exit 1): E-G5 (G3), E-G1 (G4, which carries the name of the run-time error, §17 ※), E-G2 (G5) and E-G4 (G6). They are reported at the position of the splice. As a quality requirement, E-G1 should also give the position where the run-time error arose (§13 ※) |
| CL11 | When a stage stops, no later stage runs. All diagnostics found within the failing stage are reported (CL7) |

## D4 Commands

| Command | Runs | Result |
|---|---|---|
| `check` | S1–S5 | diagnostics only; exit 0 if accepted |
| `expand` | S1–S5 | prints M′ (CL12) |
| `reqs` | S1–S5 | prints the Effect Requirements (CL13) |
| `build` | S1–S5, then generates the artefact | writes the artefact to `--out` (CL14) |
| `run` | the `build` steps without writing an artefact, then the Platform checks (D6), then module initialisation, then the entry point | program output, trace records, exit code (D9) |
| `test` | like `run`, on the Test platform | the observable result, compared with any expectation given (D7) |
| `explain <code>` | none | the rule text and an example for that code. An unknown code is E-CL1 |
| `version` | none | the tool version and the language version (§18 ※) |
| `help` | none | usage text |

| Rule | Content |
|---|---|
| CL12 | **`expand` output.** M′ is printed in surface syntax, one top-level form per entry, in module order, to stdout or to `--out`. Identifiers introduced by splices are printed with their binding identity where needed to tell them apart. The printed form is for reading: it need not be re-parseable, and its appearance is not normative. `--format=json` gives a structured form that includes BindingIds ※ |
| CL13 | **`reqs` output.** One effect primitive per line, each listed once, sorted by code-point order of the text (no normalisation, Rd6 ※). Unreachable code counts too (ER1 ※). An empty set prints nothing and exits 0. `--format=json` prints one JSON array of the names |
| CL14 | **Artefact.** `build` requires `--out`. The tool never picks an output path itself. The artefact records the language version and the Effect Requirements of M′. Its contents depend only on the source and the language version; no option other than `--out` changes it. The artefact format is defined by the Platform specification ※ |

## D5 Options

| Option | Commands | Meaning |
|---|---|---|
| `--format=text\|json` | all except `help` | format of diagnostics (CL7) and of the results of `expand` and `reqs`. It does not affect the `test` result (CL20). Default `text` |
| `--hints=on\|off` | `check`, `expand`, `reqs`, `build`, `run`, `test` | show or hide H-\* hints (CL5). Default `on` |
| `--jobs <n>` | `check`, `expand`, `reqs`, `build`, `run`, `test` | parallelism limit, n ≥ 1 (CL6). Default chosen by the implementation |
| `--out <path>` | `build` (required), `expand` | output destination |
| `--diag-out <path>` | all | send diagnostics, including compile-time trace diagnostics, to a file instead of stderr |
| `--trace-out <path>` | `run`, `test` | send run-time trace records to a file instead of stderr (CL8) |
| `--platform <name>` | `run` | choose the Platform. The default is given by the Platform specification ※ |
| `--grant <cap>` | `run`, `test` | grant one capability; may be repeated (D6) |
| `--expect <path>` | `test` | expected observable result (D7) |

| Rule | Content |
|---|---|
| CL5 | **Hints.** `--hints` controls only whether H-\* hints are shown (HO4 ※). Hints never affect the exit code and never stop a stage. `--hints` does not hide compile-time trace diagnostics |
| CL6 | **Parallelism.** Under `--jobs <n>` the implementation may evaluate in parallel, at compile time and at run time, but only within §8 ※. For every n the output is the same: the order of trace records and compile-time trace diagnostics, the effect sequence and the first error (HO3 ※) |

## D6 Platform checks and grants

| Rule | Content |
|---|---|
| CL4 | **Grants before effects.** Before module initialisation, `run` and `test` check, in this order: (1) the module defines the entry point the Platform requires (`main!` ※), otherwise E-CL3; (2) Requirements ⊆ Implementations of the chosen Platform, otherwise E-CL4; (3) Requirements ⊆ Grants, otherwise E-CL5. If a check fails, no run-time trace record is emitted, no effect is performed and nothing is written to stdout. Exit 3 |
| CL15 | **Deny by default.** Nothing is granted unless named with `--grant`. There is no wildcard and no option that grants everything. `test` follows the same rule: the Test platform gets no implicit grants |
| CL16 | **Capability names (v1).** A capability is named by an effect primitive, as in `--grant 'emit!'`, so every line printed by `due reqs` can be passed to `--grant` as it is. A name that is not a capability of the chosen Platform is E-CL6 (exit 64). This check is part of argument processing and runs before S1. A misspelt grant is therefore reported even when the program has static errors (CL24), and can never turn into a silently missing grant. *Forward compatibility:* if the Platform specification later defines capability groups, a group name will stand for a fixed set of primitives, and check (3) of CL4 becomes "Requirements ⊆ the union of the granted sets". Primitive names stay valid |
| CL17 | **Unused grants.** Granting a capability that is not in the Requirements is allowed and has no effect. The tool may report H-C1 |
| CL18 | **Order at run time.** Once CL4 succeeds, module initialisation runs (PURE by EF3 ※), and then the Platform calls the entry point. A run-time error in either is reported as the first error under §8 ※ (exit 2) |

*Note on CL16.* Some shells treat `!` specially, which is why the examples quote capability names. Quoting is a shell matter; the tool sees the same name either way.

## D7 `test`

| Rule | Content |
|---|---|
| CL19 | **Observable result.** `test` performs D6 on the Test platform ※ and records: the run-time trace records from module initialisation and from the entry-point call; the effect sequence (each effectful primitive call, with its arguments and result, in order); the value of the entry point, if the module defines one; and the first run-time error, if any. Compile-time trace diagnostics (CL8) are not part of it. A module without `main!` is allowed under `test`: only initialisation runs, and the value is absent. For this command only, check (1) of CL4 is skipped |
| CL20 | **Without `--expect`.** The observable result is printed on stdout as one JSON object, whatever `--format` says (`--format` governs only diagnostics). Exit 0, or 2 if the result contains a run-time error. On refusal (CL4, exit 3), nothing is printed on stdout. The printed object can be saved and used as an expectation file |
| CL21 | **With `--expect`.** The expectation file is read in the input step (CL24). If it is missing or unreadable, the error is E-CL2 (exit 66). If it is not a valid expectation object, the error is E-CL9 (exit 65). The observable result is compared exactly with the file, field by field, in the order `value`, `effects`, `trace`, `error`. Any difference is reported as diagnostic E-CL7, naming the first differing field, and exits 4. A run-time error that the expectation also contains counts as a match: exit 0. A refusal by CL4 exits 3 and is not compared |

**Expectation file.** A JSON object with exactly the fields `value`, `effects`, `trace` and `error`:
- `value` is `null` when the value is absent;
- `error` is `null` when there is no run-time error;
- `effects` and `trace` are arrays, possibly empty.

There are no wildcards: comparison is always exact. Values are encoded as in §9 ※ and the Test platform specification ※.

## D8 Diagnostics and output streams

| Rule | Content |
|---|---|
| CL7 | **Diagnostic format.** Every diagnostic carries a code (E-\*, H-\*; none for a trace diagnostic), a severity (`error`, `hint` or `trace`), the rule it comes from, a stage (S1–S5, `platform`, `run`, `test`) and a source position (file, line, column, end). Only the code, the rule, the stage and the position are normative. Message text is not. Diagnostics are ordered by position, then by code. Compile-time trace diagnostics keep their evaluation order (§8 ※) among themselves |
| CL8 | **Two kinds of trace.** *Run-time* trace records (§9.6 ※), produced during module initialisation and the entry-point call, go to stderr or to `--trace-out`. They never mix with the program's own output, which the Platform writes to stdout ※. The destination does not change the records or their order. *Compile-time* trace records, produced in S3 (§8 ※, last paragraph), are compiler diagnostics. They have severity `trace` and stage S3, and carry the position of the `trace` application and of the splice. They go with the other diagnostics (stderr or `--diag-out`), never to `--trace-out`, and never into the `test` result |
| CL22 | **Streams.** stdout carries the command's result (M′, the Requirements, the `test` result, program output). stderr carries diagnostics and run-time trace records, unless they are redirected. In `text` format, every stderr line starts with `error`, `hint` or `trace`. In `json` format, every stderr line is one JSON object whose `kind` is `diagnostic` (with a `severity`) or `trace` (a run-time record) |

Text format, for illustration (not normative):

```
m.due:3:1: error E-TE3 [EF3] (S2): top-level def `x` is not PURE
m.due:1:40: trace (S3) [splice at m.due:2:1]: 7
trace: 1
```

## D9 Exit codes

| Rule | Content |
|---|---|
| CL9 | **0** success; **1** static error (S1–S5); **2** run-time error (the first error under §8 ※); **3** refused before any effect or run-time trace (CL4); **4** test mismatch (CL21); **64** usage error (E-CL1, E-CL6); **65** malformed expectation file (E-CL9); **66** input file missing or unreadable (E-CL2); **70** internal error of the tool (E-CL8) |
| CL23 | When `main!` completes under `run`, the Platform specification ※ maps its result to the exit code. It may use 0, but none of the other codes reserved in CL9 |
| CL24 | When more than one code could apply, the earliest step wins: usage (including E-CL6), then input (`<file>`, the `--expect` file), then static, then the platform checks, then run time, then the test comparison. E-CL8 may arise at any step |

*Note on CL23.* This is a deliberate trade-off. Under `due run`, a program cannot use exit 1 for an ordinary failure of its own. That is acceptable because `due run` is a development runner. Running a stored artefact directly is not in v1 (D11), and its exit-code mapping belongs to the Platform specification.

## D10 Errors and hints

| Code | Meaning | Exit |
|---|---|---|
| E-CL1 | unknown command or option, invalid value, option not accepted by the command, unknown `--platform`, `build` without `--out`, unknown code in `explain` | 64 |
| E-CL2 | `<file>` or the `--expect` file is missing or unreadable | 66 |
| E-CL3 | the entry point the Platform requires is missing (CL4 check 1) | 3 |
| E-CL4 | a Requirement is not implemented by the Platform (CL4 check 2) | 3 |
| E-CL5 | a Requirement is not granted (CL4 check 3) | 3 |
| E-CL6 | `--grant` names no capability of the chosen Platform | 64 |
| E-CL7 | the `test` result differs from the expectation | 4 |
| E-CL8 | internal error of the tool; never a judgement about the program | 70 |
| E-CL9 | the expectation file is not a valid expectation object | 65 |
| H-C1 | a granted capability is not required (CL17) | — |

## D11 Acceptance experiments

TE numbers refer to Part II T9, where `emit!` is the Test-platform effect primitive. Each row is run on its own. Every row that uses `run` passes `--platform test`.

| No. | Command | Expected |
|---|---|---|
| CT1 | `due check` on TE9 | exit 1, E-TE3 at stage S2; `emit!` never runs |
| CT2 | `due expand` on TE10 | exit 1, E-TE3 at stage S4; no M′ printed (CL2) |
| CT3 | `due run --platform test` on TE8′, no `--grant` | exit 3, E-CL5; effect sequence empty, no trace, stdout empty (CL4) |
| CT4 | `due run --platform test --grant 'emit!'` on TE8′ | passes CL4; effect sequence `emit!(1)`; exit code given by the Platform (CL23) |
| CT5 | `due test --jobs 1` and `--jobs 8` on TE6 | identical results; trace 1, 2, 3 (CL6) |
| CT6 | `due check --hints=off` and `--hints=on` on `[def inc [fn [n: Int] Int [+ n 1]]]` `[def r! [fn [] [List Int] [map! inc [list 1 2]]]]` | both exit 0; H-E2 shown only with `on` (CL5) |
| CT7 | `due reqs` on TE8′ | prints `emit!`, exit 0 |
| CT8 | `due reqs` on `[def f! [fn [] Int [emit! 1]]]`, where `f!` is never called | prints `emit!` (ER1, conservative) |
| CT9 | `due run --platform test --grant 'emti!'` on TE8′ | exit 64, E-CL6; S1 does not run (CL16, CL24) |
| CT10 | `due check --format=text` and `--format=json` on TE5 | same code E-TX1, rule, stage and position (CL7) |
| CT11 | `due test` on TE6, then `due test --expect` with that output | exit 0 (CL20, CL21) |
| CT12 | as CT11, with `trace` changed to `[1, 3, 2]` in the expectation | exit 4, E-CL7, first differing field `trace` |
| CT13 | `due test` on TE6, with and without `--trace-out t.txt` | same records in the same order (CL8) |
| CT14 | `due check --allow-toplevel-effects` on TE8 | exit 64, E-CL1; the option does not exist (CL3) |
| CT15 | `due build` on TE8′ without `--out` | exit 64, E-CL1 (CL14) |
| CT16 | `due test --trace-out t.txt` on `[def g [fn [] [List Syntax] [list [template [def c [unquote [trace 7]]]]]]]` `[splice [g]]` | exit 0; one trace diagnostic `7` at stage S3 among the diagnostics; t.txt empty; `trace` in the result is `[]` (CL8, CL19) |
| CT17 | `due test --expect missing.json` on TE6, where the file does not exist | exit 66, E-CL2; S1 does not run (CL24) |
| CT18 | `due test --expect bad.json` on TE6, where the file is `{"value": null}` | exit 65, E-CL9 (fields missing) |
| CT19 | `due check --jobs 4` on TE6 | exit 0; `--jobs` is accepted by `check` (D5) |
| TE11′ | `[def inc [fn [n: Int] Int [+ n 1]]]` `[def pick2 [fn [b: Bool] [-> Int Int] [match b [case true emit!] [case false inc]]]]` | type error (CP2) |

## D12 Open problems

| No. | Problem |
|---|---|
| OP-T1 | *Decided for v1* (CL16: one capability per effect primitive). Still open: capability groups, to be defined with the Platform specification under the forward-compatibility clause of CL16 |
| OP-T2 | A REPL that agrees with G2 and G4 |
| OP-T3 | How modules other than the root are located (§22 problem 3 ※) |
| OP-T4 | How `main!`'s result and the program arguments map to the exit code (CL23, Platform ※) |
