# The Due Language Specification

## eXtReNewVer 0.5

> **How to read this document**
>
> - The material is set out in this order: axioms, definitions, judgements, corollaries, invariants, matrix. Every rule that is not an axiom states where it comes from.
> - **※** marks a rule that belongs to the Type and Effect Specification. This document names such rules but does not develop them.
> - Paragraphs headed *Note* explain why a rule takes the form it does. They add no rules. If a note and a rule ever disagree, the rule is right and the note is wrong.
> - **Frozen scope**: structure, binding, quotation, `ref`, and the basic matching kernel. The type and effect rules will be frozen only after they have been merged with this document and checked against it.

---

## §0 Scope

- This version covers a single module.
- It does not cover the expansion phase, eval, module import and export, nested quotation, or assignment.
- This version has two aims: to give name resolution a reliable foundation, and to make each of the three identities of §2.4 observable by exactly one means. It is not a macro system, and it does not pretend to be one.

---

## §1 Axioms

**A1 Uniform structure.** Program structure and Syntax share one underlying representation. Program structure may be read, stored, matched and constructed as Syntax data. The existence of a piece of Syntax does not imply that it will be evaluated. Syntax values and run-time values are distinct semantic objects.

**A2 Context-free reading.** Reading depends on the text alone. It depends on no environment.

**A3 Lexical scope.**
- The definition a name refers to is determined by the name's position in the source.
- Scopes are established by binder structures only.
- All binders of one scope are visible at once, and no two of them may share a name.
- An inner scope may shadow an outer one.

**A4 Attached binding.** Binding information is recorded on the identifier. Only resolution may attach it. Resolution is either static (§6) or dynamic, through `resolve` (§9.3). Both follow A3.

**A5 Quotation.**
- `quote` and `template` are one construction.
- Everything written directly inside a quotation is literal structure. The variable parts may only be written as holes (`unquote`, `splice`).
- The two differ in one respect only: the literal structure of a template is resolved according to A3, and that of a quote is not.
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

**A9 Observable activation.** The cell denoted by a resolved reference may be obtained as a value. Obtaining the cell does not read it, and it gives no power to write it.

*Note.* In 0.4 a program could depend on the third identity but could not see it. A9 lets it see the identity but not touch it. The phrase "no power to write" matters: A9 does not let assignment in by the back door. If assignment is ever wanted, it will need an axiom of its own.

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
         | dyn                 ; a binder introduced by resolve (§9.3)
stamp  ::= ⊥                   ; ordinary binding
         | ◇                   ; binder in a template fragment, before evaluation
         | k                   ; freshly allocated, by a template evaluation or a resolve call
```

- The keyword set is K = { `def` `fn` `match` `case` `quote` `template` `unquote` `splice` `ref` }.
- `x:` stands for `Label(⟨"x", …⟩)`. In an `fn` parameter list, the identifier inside a label is a binder (Rs4).
- **Wild is an ordinary Syntax value. It has no wildcard meaning of its own.**
- ◇ appears only in resolved, unevaluated template fragments. It never appears in a run-time Syntax value (I13).
- A β of the form ⟨dyn, k⟩ always carries a k and never ⊥ or ◇. Every binder introduced by one call of `resolve` gets its own k.
- Every β has exactly one *origin*. For ⟨site, _⟩ the origin is the binder at that site. For ⟨dyn, k⟩ it is the binder to which `resolve` assigned k. **text(β)** is the text of the origin.
- Comparison of β is reliable only within one compilation and run session. It is not promised to be stable across compilations.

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
v ::= integer | boolean | string | Syntax value
    | closure⟨fn, ρ⟩ | Ref(c) | constructor value ※
ρ ::= a finite map from β to cells
c ::= a cell, whose content is uninit or a value
```

- **ρ is a value, not a global table.** Every activation extends it (Ev1), and every closure captures it (Ev4).
- Cells are created by Ev1 and nowhere else. A cell's content changes at most once, from `uninit` to a value (I16).
- `Ref(c)` is not Syntax and can never be part of a Syntax value (I14).
- An implementation may represent ρ as a chain of scope frames. The two representations are equivalent.

### 2.4 The three identities

| Identity | Question answered | Carrier | Fixed when | Observed by | Compared by |
|---|---|---|---|---|---|
| Structural | What structure is this? | Syntax value | reading or construction | `quote` | ≡ |
| Binding | Which static definition does this identifier refer to? | β | resolution | `template` | ≡ (including β) |
| Activation | Which cell does that definition denote in this run? | ρ(β) | scope entry (Ev1) | `ref` | same cell |

No one of these can be reduced to another. β cannot tell apart two activations of the same definition. ρ takes no part in ≡. And a Ref, which denotes a cell, has nothing to say about structure.

**Principle.** Each identity is made into a value by exactly one form. A change that adds a second form for one identity, or makes one form carry two identities, must amend this table and answer question 4 of §17.

*Note.* This table is the reason `ref` was not asked to do the work of `resolve` (§9.3). `resolve` needs a β, and a Ref has a cell. Every β corresponds to many cells, one for each activation, so a Ref carries the wrong identity for the job.

### 2.5 Bodies and pattern variables

- **Body**: a sequence of `def`s and expressions in any order. Its last element must be an expression. The **top level** of a body means its direct elements.
- **PV(p)**: the pattern variables introduced by pattern p. These are every x in a variable position of p, and every x in `[unquote x]` or `[splice x]` inside a quotation pattern. `_` and `[unquote _]` introduce no variable.

---

## §3 Judgements

| Judgement | Meaning |
|---|---|
| `Read(text) = s` | reading |
| `Γ ⊢ s ⇒ r` | static name resolution; Γ is a chain of scopes |
| `Resolve(s, E) = s′` | dynamic name resolution (§9.3) |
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
| Rd2 | A text t reads as `⟨t, Keyword⟩` if t ∈ K, and as `⟨t, Unbound⟩` otherwise |
| Rd3 | `t:` reads as `Label(i)`, where i is read by Rd2 |
| Rd4 | Integers, `true`/`false` and strings read as the corresponding atoms. `_` reads as `Wild` |
| Rd5 | `;` begins a comment that runs to the end of the line |

`List.map` is one complete identifier text. It is not a path.

*Note.* Since `ref` ∈ K, the text `ref` always reads as a keyword. A 0.4 program that used `ref` as an ordinary name must rename it. This is the whole of the incompatibility between 0.4 and 0.5.

---

## §5 Kernel forms and the pattern language

| Form | Written |
|---|---|
| `def` | `[def x e]` |
| `fn` | `[fn [ℓ₁ T₁ …] R body…]` |
| application | `[e₀ e₁ …]`, where e₀ is not a keyword |
| `match` | `[match e [case p body…]…]` |
| `quote` / `template` | `[quote q]` / `[template q]` |
| hole | `[unquote e]`, `[splice e]`; allowed only inside q |
| `ref` | `[ref x]`, where x is an identifier |

**Pattern language**:

```
p ::= _                          ; wildcard (this meaning exists only in the pattern language)
    | x                          ; pattern variable
    | literal
    | [quote q] | [template q]   ; quotation patterns
    | constructor pattern ※
```

Inside the q of a quotation pattern:
- The parts written directly form the **skeleton**. The skeleton is a Syntax value, and an `_` in it is the Wild value.
- `[unquote x]` binds a Syntax.
- `[splice x]` binds a `[List Syntax]`.
- `[unquote _]` is a wildcard hole.

The kernel has no `rec` (C1) and no `deref` (C20). `deref` and `resolve` are Prelude functions (§9).

---

## §6 Name resolution (A3, A4)

### 6.1 Scope table

| Structure | Establishes a scope? | Binders |
|---|---|---|
| Prelude | yes (outermost) | standard library names, including `=`, `deref` and `resolve` |
| Module | yes | names of top-level `def`s |
| `fn` | yes, exactly one | identifiers in parameter labels, and names of the body's top-level `def`s |
| `case` | yes, exactly one, written S_c | PV(p), and names of the branch body's top-level `def`s |
| `template` | yes; called the **fragment scope F** | the binders q would contribute if it stood as an element of the enclosing body: its name if q is a `def`, otherwise none |
| `quote` | no (not resolved) | — |
| `ref` | no | — |
| all others | no | — |

**Fragment scope.** F is only the outermost layer of q. Any `fn` or `case` inside q sets up its own scope in the usual way, nested inside F. They are not all flattened into one layer. Binders at every depth of q are stamped ◇.

### 6.2 Rules

**Rs0 Scope (two passes).**
1. Collect all binders of scope S. Check for duplicates (E-N2). Assign each binder β = ⟨site, ⊥⟩, or ⟨site, ◇⟩ if S lies inside the q of a template.
2. Resolve all contents of S in Γ, S.

**Rs1 Reference.** Look up `⟨t, Unbound⟩` in Γ, innermost scope first. If a β is found, the result is `⟨t, Bound β⟩`. If none is found, report E-N1.

**Rs2 Keywords.** In any structure being resolved, template fragments included, a keyword may appear only at the head of a core form. A keyword anywhere else in a reference position, or a keyword used as a binder, is E-N3.

**Rs3 def.**
- Allowed only at the top level of a body (E-N5).
- x has already been collected by Rs0.
- e is resolved in the current Γ.

**Rs4 fn.**
- Sets up its scope as given in 6.1.
- Identifiers in type positions are left as they are ※.

**Rs5 Application.** Each element is resolved in turn.

**Rs6 match/case.**
- The scrutinee is resolved in Γ.
- Each case sets up its own scope S_c.
- The pattern p is processed in Γ, **without S_c**. A bare `_`, pattern variables and literals are handled by the pattern language. The skeleton of a quotation pattern is handled by Rs7 (quote) or Rs8 (template).
- Pattern variables inside the holes of a quotation pattern are binders of S_c.
- The branch body is resolved in Γ, S_c.

**Rs7 quote.**
- The skeleton is not resolved. It keeps the result of Rd1–Rd4. Rs2 does not apply to it, so keywords may appear anywhere in it as data.
- In an expression, the expressions inside holes are resolved in Γ.
- In a pattern, holes contain pattern variables that belong to S_c. No binder of S_c affects any identifier of the skeleton.

**Rs8 template.**
- The skeleton is treated as a code fragment. A fragment scope F is created inside the lexical environment Γ of the quotation, and the fragment is resolved by Rs0–Rs6 and Rs10. In a pattern, Γ does not include S_c.
- An identifier of the skeleton that cannot be resolved is E-N1. Keywords are handled by Rs2.
- In an expression, the expressions inside holes are resolved in Γ. They cannot see F or any binder inside it.
- In a pattern, holes contain pattern variables that belong to S_c.
- A hole in a binder position supplies no binder.
- Labels in non-binder positions and identifiers in type positions are left as they are.
- The fragment is resolved only. It is neither type-checked nor checked for initialisation (open problem 1).

**Rs9 Atoms.**
- Literals are not resolved.
- A bare `_` may appear only in the pattern language. Anywhere else it is E-N6.
- An `_` in a quote skeleton is Wild data and is allowed in any position.
- A template fragment follows the fragment's own rules: `_` may appear only in pattern positions of the fragment.

**Rs10 ref.**
- `[ref x]` must have exactly one operand, and that operand must be an identifier. Anything else is E-R1.
- x is resolved by Rs1. If x is a keyword, the error is E-N3 (Rs2).
- In a quote skeleton, `ref` is keyword data like any other (Rs7). In a template fragment, Rs10 applies as it does to any core form (Rs8).

*Note.* `[ref 42]` is rejected because a literal has no cell. `[ref [+ 1 2]]` is rejected for a less obvious reason: the result of an application has no β, so there is no definition for the Ref to denote. Under A9, a Ref always denotes the cell of a *definition*, never a temporary.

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

**Check.** Let the `def`s of scope S, in written order, be d₁…dₙ. If Direct(eᵢ) contains any of βᵢ…βₙ, report E-N4.

*Note.* Direct([ref x]) = ∅ is the point of the rule, not an oversight. `ref` resolves x but does not read it, so taking a Ref to a later definition is no more dangerous than mentioning that definition inside an `fn` body. The danger arrives with `deref`, and `deref` is an ordinary application, which Rs11 already covers.

---

## §7 Quotation construction (A5)

| Rule | Content |
|---|---|
| Q1 | The skeleton is copied, with nesting and order unchanged |
| Q2 | Identifiers of the skeleton take their state from Rd2 for a quote and from Rs8 for a template |
| Q3 | Each evaluation of a template allocates a fresh k and replaces every ⟨site, ◇⟩ with ⟨site, k⟩. A β that refers to an existing binding is unchanged |
| Q4 | `[unquote e]`: the value of e must be Syntax. It is inserted as is |
| Q5 | `[splice e]`: the value of e must be a `[List Syntax]`. Its elements are inserted in order |
| Q6 | Holes are evaluated from left to right |
| Q7 | Nested quotation is E-Q2 |

**T-Q**:
- `quote` and `template` have type `Syntax`.
- The expression in an unquote hole must have type `Syntax`, and the expression in a splice hole must have type `[List Syntax]`. A Ref is therefore never inserted (I14).
- In a pattern, a variable bound by unquote has type `Syntax`, and one bound by splice has type `[List Syntax]`.

---

## §8 Evaluation (A7)

| Rule | Content |
|---|---|
| Ev1 | **Activation.** On entry into a scope S (a module, a function call, a case branch), let ρ′ = ρ ⊕ { β ↦ fresh cell \| β ∈ binders(S) }. Every entry allocates fresh cells. Cells for `def`s start as `uninit`. Cells for parameters and pattern variables are written with their values at once |
| Ev2 | `[def x e]`: evaluate e under ρ′ and write the result into ρ′(β_x) |
| Ev3 | Reading a reference β: if ρ(β) holds a value, that value is the result. If it is `uninit`, evaluation stops at once with `uninitialized` |
| Ev4 | `fn` evaluates to the closure ⟨fn, ρ⟩. A call performs Ev1 starting from **the closure's ρ**, never from the caller's environment |
| Ev5 | Application: evaluate the head, then the arguments from left to right, then call |
| Ev6 | match: try the branches in order. Enter (Ev1) the first branch for which `p ⊨ v ⇒ σ` succeeds, using σ. If none succeeds, report `no-match` |
| Ev7 | quote and template build their values by Q1–Q6 |
| Ev8 | The elements of a body are evaluated in written order. The value of the body is that of its last expression |
| Ev9 | `ρ ⊢ [ref x] ⇓ Ref(ρ(β_x))`. The cell's content is not examined and may still be `uninit` |

No rule other than Ev1 and Ev2 writes a cell.

β says only "which definition in the source". ρ says only "which cell in this activation". Under recursion, one β denotes different cells in different ρ.

---

## §9 Prelude primitives

The functions in this section are ordinary Prelude names. They are called by Ev5, resolved by Rs1, and counted by Rs11 like any other application. None of them is a kernel form, and none of them is in K.

### 9.1 `=`

| Operands | Equal when |
|---|---|
| integers, booleans, strings | the values are equal |
| Syntax | ≡ (§11) |
| Ref | they denote the same cell |
| BindingId (§19) | the β are equal |
| all others | ※ |

Applying `=` to operands of different kinds, such as a Syntax and a Ref, is a type error ※.

### 9.2 `deref`

`deref : [Ref T] → T` ※

`[deref r]`: r evaluates to `Ref(c)`, and c is then read by Ev3. If c holds a value, that value is the result. If c is `uninit`, evaluation stops with `uninitialized`.

*Note.* By Rs11, Direct([deref a]) = {β_deref, β_a}. In particular it is not ∅. `deref` reads, and the check treats it as reading.

### 9.3 `resolve`

`resolve : Syntax → Syntax → Syntax` ※

`[resolve s env]` resolves s in the environment that env describes, and in no other.

| Rule | Content |
|---|---|
| Dy1 | **Environment shape.** env must be a Bound Id, or a Form each of whose elements is a Bound Id. Anything else is `bad-env` |
| Dy2 | **Environment names.** Two elements with the same text and different β are `bad-env` (the analogue of E-N2). Two elements with the same text and the same β count as one |
| Dy3 | **Environment scope.** The elements of env form a single scope E that maps text(β) to β. E is the only scope outside s. The Prelude and the module are not visible unless their names are passed in env |
| Dy4 | **Resolution.** s is resolved in E by Rs0–Rs10, exactly as Rs8 resolves a template fragment in Γ: a fragment scope F is created inside E |
| Dy5 | **Fresh binders.** Every binder collected by Rs0 inside s gets ⟨dyn, k⟩, with its own fresh k |
| Dy6 | **Already bound.** An identifier whose state is already Bound is left unchanged. In a binder position it is entered into its scope under its existing β. E-N2 still applies, by text |
| Dy7 | **Strictness.** Any condition that §6 would report as a static error if s were source text makes `resolve` fail with `unresolved`. This covers every static error of §16 except E-N4 and E-T\*. No partial result is ever returned |
| Dy8 | **No quotation inside.** If s contains a `quote` or `template` form, the case is treated as nested quotation (E-Q2), and Dy7 makes it `unresolved` |
| Dy9 | **Nothing more.** `resolve` does not type-check, does not perform the initialisation check, and does not evaluate. Its result is Syntax, and this version never evaluates Syntax (§0) |
| Dy10 | **Metadata.** Spans are kept from s. Node IDs are freshly allocated (§12) |

*Note on Dy3.* Dy3 is the rule that does the work. The environment is not reflected from Γ. It is supplied by the caller as a list of identifiers the caller has already resolved, and the only way to get such identifiers is to have resolution give them to you (I3). A program can therefore hand `resolve` only bindings it can name itself (C18). Even `+` must be passed in explicitly. This may look tiresome, but it is the price of never having an environment that nobody asked for.

*Note on Dy5.* A binder made at run time has no source site. Using its Node ID as a site would let a Node ID take part in a judgement, which A8 forbids. So the site is recorded simply as `dyn`, and all distinctions are carried by k.

*Note on Dy8.* A template inside s would need ◇ in a run-time value, and I13 forbids that. Resolving a quote inside s would be harmless, but it would be odd to admit one and refuse the other. Both are therefore deferred to open problem 3.

---

## §10 Matching

### 10.1 Syntax information order ⊑ (A6 and §2.2, written out)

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

### 10.2 Pattern matching ⊨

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

### 10.3 Pattern formation (static checks)

| Rule | Content | Reason |
|---|---|---|
| WF-P1 | No duplicate names in PV(p) (E-P1) | σ must be a function |
| WF-P2 | No binder may be written directly in the skeleton of a template pattern (E-P2) | see below |
| WF-P3 | At most one splice in any one level of Form in a skeleton (E-Q3) | makes the split of H4 unique |

**Coverage of WF-P2.** It covers binders at any depth of the skeleton, as determined by the scope table of §6.1. That includes:
- names of `def`s;
- identifiers in `fn` parameter labels;
- pattern variables of `case`s inside the fragment;
- binders of the fragment scope F.

Pattern variables inside holes belong to the outer S_c and are not covered.

**Nature of WF-P2.** Under the binding identity and matching rules of this specification, a binder written directly in a skeleton has no stable identity for matching across instances. Every binder of every template instance carries a freshly allocated stamp (Q3), and S4 demands equal β. This specification therefore forbids writing binders directly in quotation patterns. The rule is a static formation rule. **It is not a logical consequence of A5.** It expresses a design principle: a program that is syntactically legal but can never do what it appears to do should not be accepted.

To match a structure that contains binders, write the binder positions as holes (Experiment 13).

---

## §11 Equality (a corollary of A6)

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

## §12 Span and Node ID

| Origin of node | Span | Node ID |
|---|---|---|
| Reader | source position | freshly allocated |
| quotation skeleton | source position of the quotation expression | freshly allocated at each evaluation |
| inserted by a hole | kept from the original | freshly allocated |
| `Sym` and other constructors | none | freshly allocated |
| `resolve` result | kept from the input | freshly allocated |

A Node ID is not a program identity that survives across versions. Quotation and `resolve` always produce copies.

---

## §13 Corollaries

| No. | Corollary | Derivation |
|---|---|---|
| C1 | `rec` is unnecessary, and functions may be mutually recursive | A3 ⇒ Rs0; Ev4 captures ρ |
| C2 | Source read directly is not matched by template patterns, unless it is first passed through `resolve` (C17) | Rd2 ⇒ Unbound; S4 row three |
| C3 | Quote patterns apply to Syntax from any origin | S4 row one |
| C4 | A misspelling can be told apart from a new name | Rs8 and Dy7 ⇒ an unresolvable name is always an error |
| C5 | A binder written directly in a template skeleton has no stable identity for matching | A5, Q3, S4; whether to reject it is decided by WF-P2 |
| C6 | Two evaluations of one template introduce distinct bindings | Q3 |
| C7 | `Sym` produces only Unbound or Keyword | A4 |
| C8 | ≡ is an equivalence relation | ⊑ is a preorder |
| C9 | Once a Prelude name is shadowed, the original cannot be reached in that scope (known limitation) | A3; there are no paths |
| C10 | In `[def a [f b]]`, b is read directly | Rs11 |
| C11 | Matching is not equality: matching a hole-free skeleton means q ⊑ v, not q ≡ v. For example `[quote x]` matches the value of `[template x]`, but the two are unequal | H1, Eq |
| C12 | Recursive calls do not interfere with one another, and neither do closures created separately | Ev1, Ev4 |
| C13 | In `[template x]`, x refers to an existing binding with stamp ⊥, so two evaluations give equal results. Syntax does not carry activation identity (C16) | Q3 replaces only ◇ |
| C14 | Identifiers in a pattern skeleton are never captured by pattern variables of the same branch | Rs6, Rs7, Rs8 |
| C15 | `ref` does not read: `[def a [ref b]] [def b 1]` passes the static check. Whether a read succeeds is decided at `deref`, by Ev3 | Rs11, Ev9, Ev3 |
| C16 | Activation identity is observable through `ref` and never through Syntax. Refs from two activations are unequal even where the corresponding template results are equal | A9, Ev1, Ev9, I12, C13 |
| C17 | Read source can be matched by template patterns once it has been passed through `resolve` with an environment that holds the right bindings | Dy3, Dy4, S4 row three |
| C18 | `resolve` cannot attach a binding that the caller could not itself name or had not itself received | Dy1, Dy3, I3 |
| C19 | Two calls of `resolve` on the same s that contains binders give unequal results | Dy5, S4 |
| C20 | Neither `deref` nor `resolve` needs to be a kernel form | `deref` = Ev5 + Ev3; `resolve` reuses Rs0–Rs10 |
| C21 | Holding a Ref never changes what a later read returns, apart from the single initialising write of Ev2 | A9, I16 |

---

## §14 Invariants

| No. | Invariant | Source |
|---|---|---|
| I1 | Reading is deterministic | A2 |
| I2 | Complete resolution: no Unbound identifier in a reference position, either in a resolved program or in a `resolve` result | Rs1, Rs8, Dy7 |
| I3 | Unforgeability: Bound comes only from resolution, static or dynamic | A4 |
| I4 | Keyword consistency: a text belongs to K exactly when its state is Keyword | Rd2, Rs2, Dy7 |
| I5 | Initialisation safety: a read either yields a value or stops with an error | Ev3 |
| I6 | For hole-free skeletons ⊨ is ⊑, and ≡ is ⊑ in both directions | A6, H1–H2 |
| I7 | Instance independence: two evaluations of a template introduce disjoint bindings | Q3 |
| I8 | Metadata irrelevance | A8 |
| I9 | Type safety ※ | type and effect rules |
| I10 | Rule uniqueness: every cell of the matrix corresponds to exactly one rule, or is marked "—" for a stated reason | §15, §17 |
| I11 | Binding text: if `⟨t, Bound β⟩`, then t = text(β) | Rs1, Dy3–Dy6, I3 |
| I12 | Activation independence: two entries into the same scope allocate disjoint cells | Ev1 |
| I13 | No placeholder stamps: ◇ does not appear in any run-time Syntax value | Q3, P5, WF-P2, Dy5, Dy8 |
| I14 | No Syntax value contains a Ref | A1, T-Q, §2.3 |
| I15 | Two Refs are equal exactly when they come from the same β in the same activation | Ev9, I12 |
| I16 | Write-once: every cell is written at most once, and only by Ev1 or Ev2 | Ev1, Ev2, A9 |

---

## §15 Matrix

| Form | Read | Resolve | Initialise | Type | Evaluate | As pattern | ⊑ / equality |
|---|---|---|---|---|---|---|---|
| identifier | Rd2 | Rs1/Rs2 | Rs11 | ※ | Ev3 | P2 (variable) / H1 (skeleton) | S4 |
| literal | Rd4 | Rs9 | ∅ | ※ | itself | P3 / H1 | S1 |
| Label | Rd3 | Rs9; Rs4 in parameter position | — | — | not evaluable (E-S1) | H1 | S2 |
| bare `_` (pattern language) | Rd4 | Rs9 | — | — | not evaluable (E-N6) | P1 | — (not a value) |
| Wild (skeleton/data) | Rd4 | Rs9 | — | — | built as data | H1 | S1 |
| def | Rd1 | Rs3 | Rs11 | ※ | Ev2 | skeleton only (H2); E-P2 in a template skeleton | S3 |
| fn | Rd1 | Rs4 | ∅ | ※ | Ev4 | H2; a directly written binder in a template skeleton is E-P2 | S3 |
| application | Rd1 | Rs5 | Rs11 | ※ | Ev5 | H2 | S3 |
| match/case | Rd1 | Rs6 | Rs11 | ※ | Ev6 | H2; pattern variables in a template skeleton are E-P2 | S3 |
| quote | Rd1 | Rs7 | holes only | T-Q | Ev7 | P5 | S3 |
| template | Rd1 | Rs8 | holes only | T-Q | Ev7 | P5 | S3 |
| unquote hole | Rd1 | Rs7/Rs8 | counted | T-Q | Q4 | H3 | — (values have no holes) |
| splice hole | Rd1 | Rs7/Rs8 | counted | T-Q | Q5 | H4 | — (values have no holes) |
| ref | Rd1 | Rs10 | ∅ | ※ | Ev9 | skeleton only (H2) | S3 |

`=`, `deref` and `resolve` are applications and take the application row. Their particular behaviour is given in §9.

---

## §16 Errors

**Static errors:**

| Code | Meaning |
|---|---|
| E-S1 | malformed structure |
| E-B1 | last element of a body is not an expression |
| E-N1 | unbound name |
| E-N2 | duplicate name in one scope |
| E-N3 | keyword misused |
| E-N4 | initialisation directly reads itself or a later definition |
| E-N5 | `def` not at the top level of a body |
| E-N6 | bare `_` outside the pattern language |
| E-R1 | `ref` not applied to exactly one identifier |
| E-Q1 | hole outside a quotation |
| E-Q2 | nested quotation |
| E-Q3 | violation of WF-P3 |
| E-P1 | violation of WF-P1 |
| E-P2 | violation of WF-P2 |
| E-T* | type and effect errors ※ |

**Run-time errors:**

| Name | Raised by |
|---|---|
| `uninitialized` | Ev3, including reads through `deref` |
| `no-match` | Ev6 |
| `bad-env` | Dy1, Dy2 |
| `unresolved` | Dy7, Dy8 |

Every run-time error stops evaluation at once and produces no value.

---

## §17 Change rules

Every change must answer four questions:

1. Is it a derived form or a kernel form?
2. Which cells of the matrix does it fill? A new kernel form must fill a whole row.
3. Does it alter an axiom, or break an invariant?
4. Which identity of §2.4 does it observe, if any? Does it keep the principle that each identity is observed by exactly one form?

Version rule: a derived form is a minor version, a new kernel form is a middle version, and a change to the axioms is a major version that requires every corollary to be checked again. Before 1.0 all versions are numbered 0.x, so the rule fixes the *amount of verification* a change requires, not the number it gets. Version 0.5 adds A9 and revises A4, and has been verified as a major version.

---

## §18 Acceptance experiments

Unless stated otherwise, all experiments are written in one module, and their names do not clash. An experiment that expects a static error is compiled on its own. An experiment that ends in a run-time error is run on its own.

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

Assume y is defined in no enclosing scope. Each row is compiled on its own.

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

Expected: `[fact 5]` is `120`. The recursive call happens before m is read. If all calls shared one cell for m, the result would be `0`.

**Experiment 9: closures capture their own environment (Ev4, C12)**

```
[def adder [fn [n: Int] [-> Int Int] [fn [k: Int] Int [+ k n]]]]
[def a5 [adder 5]]
[def a7 [adder 7]]
```

The notation for function types belongs to the type rules ※.

Expected: `[a5 1]` is `6` and `[a7 1]` is `8`.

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
- Compare Experiment 6, where `[= [mk] [mk]]` is `false`.

**Experiment 12: the resolution environment of pattern skeletons (Rs6–Rs8, C14)**

This experiment uses f from Experiment 1.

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
- In g1, the skeleton's `f` is bound to the top-level f and is not affected by the pattern variable f.
- `[g1 [template [f 1]]]` is the Syntax `1`.
- `[g1 [quote [f 1]]]` does not match the first branch, so the original value `[f 1]` is returned.
- In g2, the skeleton's `f` stays Unbound.
- `[g2 [quote [f 1]]]` and `[g2 [template [f 1]]]` are both the Syntax `1`.
- If zz is undefined, `[case [template [zz [unquote a]]] a]` is E-N1 (compiled on its own).

**Experiment 13: coverage of WF-P2, and the legal alternative**

Each of the first three rows is compiled on its own.

| Branch | Expected |
|---|---|
| `[case [template [fn [y: Int] Int y]] 1]` | E-P2 (fn parameter) |
| `[case [template [def y 1]] 1]` | E-P2 (def name) |
| `[case [template [match [unquote e] [case w w]]] 1]` | E-P2 (pattern variable inside the fragment) |
| `[case [template [fn [unquote ps] Int [unquote b]]] b]` | legal |

The last branch matches the result of `[mk]` from Experiment 6:
- ps is bound to the parameter list;
- b is bound to the identifier y in the function body.

**Experiment 14: activations told apart (C16, I15; compare C13)**

```
[def mk-ref [fn [n: Int] [Ref Int] [def x n] [ref x]]]
[def mk-tx  [fn [n: Int] Syntax    [def x n] [template x]]]
```

Expected:
- `[= [mk-ref 1] [mk-ref 1]]` is `false`: two activations, two cells.
- `[= [deref [mk-ref 1]] [deref [mk-ref 1]]]` is `true`.
- `[= [mk-tx 1] [mk-tx 2]]` is `true`. Syntax carries the binding identity only, and that is the same in both calls.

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
- The static check passes: Direct([ref rb]) = ∅, and Direct([deref ra]) = {β_deref, β_ra}.
- When rc is evaluated, the uninitialised rb is read, and evaluation stops with `uninitialized`.

Compiled on its own, for comparison: `[def c2 [deref b2]] [def b2 1]` is E-N4.

**Experiment 17: formation of ref (Rs10)**

Each error row is compiled on its own.

| Expression | Expected |
|---|---|
| `[ref 42]` | E-R1 |
| `[ref [+ 1 2]]` | E-R1 |
| `[ref fn]` | E-N3 |
| `[def ref 1]` | E-N3 |
| `[quote [ref x]]` | legal; `ref` is Keyword data |
| `[template [ref x]]` | legal; x is resolved to Experiment 11's x |

**Experiment 18: Syntax and Ref are kept apart (I14)**

`[template [g [unquote [ref x]]]]` is a type error, because an unquote hole requires Syntax ※.

**Experiment 19: resolve establishes binding identity (C17, C18, Dy6)**

This experiment uses f, is-f and h from Experiment 1.

```
[def h-env [fn [f: Int] Syntax [template f]]]
```

| Expression | Expected | Reason |
|---|---|---|
| `[is-f [resolve [quote [f 1]] [template f]]]` | `true` | C2 lifted by resolve |
| `[is-f [resolve [quote [f 1]] [h-env 0]]]` | `false` | the environment supplies the parameter's β |
| `[is-f [quote [f 1]]]` | `false` | for comparison: not resolved |
| `[is-f [resolve [template [f 1]] [h-env 0]]]` | `true` | Dy6: already Bound, left unchanged |

**Experiment 20: strictness of resolve (Dy1–Dy3, Dy7, Dy8)**

```
[def e1  [template f]]
[def e2  [h-env 0]]
[def dup [template [[unquote e1] [unquote e2]]]]
[def kq  [Sym "quote"]]
[def s-q [quote [f [[unquote kq] a]]]]
```

Each row that ends in an error is run on its own.

| Expression | Expected | Reason |
|---|---|---|
| `[resolve [quote [zz 1]] [template f]]` | `unresolved` | zz is not in the environment |
| `[resolve [quote [+ 1 2]] [template f]]` | `unresolved` | Dy3: the Prelude is not implicitly visible |
| `[resolve [quote [+ 1 2]] [template +]]` | succeeds | `+` was passed in |
| `[resolve [quote [f fn]] [template f]]` | `unresolved` | keyword misused (Rs2) |
| `[resolve s-q [template f]]` | `unresolved` | quotation inside s (Dy8) |
| `[resolve [quote [f 1]] [quote f]]` | `bad-env` | the environment is not Bound (Dy1) |
| `[resolve [quote [f 1]] dup]` | `bad-env` | same text, different β (Dy2) |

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
- `[= [resolve src [template f]] [resolve src [template f]]]` is `false`. Each call allocates fresh binders.
- `[linked [resolve src [template f]]]` is `true`. The label y and the reference y carry the same ⟨dyn, k⟩.
- `[linked [mk]]` is `true`. Syntax made by a template has the same property.

*Note.* `[linked src]` is also `true`, but only vacuously: on unresolved input both sides are `None`. That is why the experiment applies `linked` only to resolved input. The reader should not take it for evidence of anything.

**Implementation self-checks** (not user-visible experiments):
- After compilation, visit every Bound identifier and assert I11.
- Assert I13 and I14 for every Syntax value built at run time, including every result of `resolve`.
- Assert I16 on every cell write.

---

## §19 Experimental interface (not part of the language proper)

- `[Syntax.binding s]`: when s is an Id or a Label, returns `[Option BindingId]`.
- `BindingId` is an opaque type. Its only operation is `=`.
- `[Sym "t"]` produces an identifier by Rd2. So `[Sym "ref"]` is a Keyword.

---

## §20 Position on hygiene

This version **does not claim** to be a complete hygienic macro system, for these reasons:
- there is no expansion phase;
- generated code cannot be compiled;
- holes in binder positions are not linked to references inside the fragment;
- nested quotation is not supported;
- matching does not respect α-equivalence.

What this version provides is a foundation for hygiene:
- the three identities (structural, binding, activation) are separate, and each is observed by exactly one form (§2.4);
- identifiers in a skeleton are never captured by local pattern variables (C14);
- the bindings of different template instances are disjoint (I7);
- dynamic resolution takes an explicit environment, and only bindings the caller can name can enter it (C18).

**Design decision (formerly open problem 2).** A Syntax value carries structural identity and binding identity, and never activation identity. If two calls of one function each evaluate `[template x]`, the two results are equal even though they correspond to different cells at run time. This is intended. A program that needs to tell the activations apart uses `ref` (C16). Execution was never in doubt: Ev1 and I12 already ensure it.

---

## §21 Open problems

1. **Compiling generated code**: at what stage type checking and the initialisation check take place. Boundary to keep until then: the result of `resolve` is never evaluated.
2. **α-equivalence matching.**
3. **Nested quotation**, including quotation inside the input of `resolve` (Dy8).
4. **Modules and paths**, and how to reach a Prelude name after it has been shadowed (C9). Direction: the explicit environment of `resolve` is the seed of an import list. Module design should extend that model, not invent a second one.

**Standing constraint.** No decision on any of these problems may require eval, or require Γ to be reflected as a value.

**Excluded, not open.** Assignment. It needs an axiom of its own, and it may not enter by way of `ref` (A9, I16).
