package main

import "strings"

type TKind int

const (
	KCon TKind = iota
	KFn
	KVar   // to be inferred
	KRigid // a declared type parameter
)

type T struct {
	K    TKind
	Def  *TypeDef
	Args []*T // type arguments, or function parameters
	Res  *T
	Eff  bool
	Ref  *T // binding of a KVar
	Name string
}

type TypeDef struct {
	Name   string
	Mod    *Module
	Params []*T
	Ctors  []*Ctor
	Record bool
	src    *S
}

type Ctor struct {
	Name   string
	Tag    int
	Type   *TypeDef
	Fields []*T
	Labels []string
}

type Scheme struct {
	Vars []*T
	T    *T
}

func con(d *TypeDef, args ...*T) *T { return &T{K: KCon, Def: d, Args: args} }
func fnType(ps []*T, res *T, eff bool) *T {
	return &T{K: KFn, Args: ps, Res: res, Eff: eff}
}
func fresh() *T { return &T{K: KVar} }

func prune(t *T) *T {
	for t.K == KVar && t.Ref != nil {
		t = t.Ref
	}
	return t
}

func subst(t *T, m map[*T]*T) *T {
	t = prune(t)
	if r, ok := m[t]; ok {
		return r
	}
	if t.K == KVar || t.K == KRigid || (t.K == KCon && len(t.Args) == 0) {
		return t
	}
	n := &T{K: t.K, Def: t.Def, Eff: t.Eff}
	for _, a := range t.Args {
		n.Args = append(n.Args, subst(a, m))
	}
	if t.Res != nil {
		n.Res = subst(t.Res, m)
	}
	return n
}

func walk(t *T, f func(*T)) {
	t = prune(t)
	f(t)
	for _, a := range t.Args {
		walk(a, f)
	}
	if t.Res != nil {
		walk(t.Res, f)
	}
}

func occurs(v, t *T) bool {
	found := false
	walk(t, func(x *T) {
		if x == v {
			found = true
		}
	})
	return found
}

func unify(a, b *T) bool {
	a, b = prune(a), prune(b)
	if a == b {
		return true
	}
	if a.K == KVar {
		if occurs(a, b) {
			return false
		}
		a.Ref = b
		return true
	}
	if b.K == KVar {
		return unify(b, a)
	}
	if a.K != b.K || a.K == KRigid || a.Def != b.Def || a.Eff != b.Eff || len(a.Args) != len(b.Args) {
		return false
	}
	for i := range a.Args {
		if !unify(a.Args[i], b.Args[i]) {
			return false
		}
	}
	return a.K != KFn || unify(a.Res, b.Res)
}

// coerce accepts got where want is declared. Only the outermost arrow may
// differ. want is deliberately not pruned: a type variable that has been
// bound to a function type does not count as a declared arrow.
func coerce(got, want *T) bool {
	g := prune(got)
	if want.K == KFn && want.Eff && g.K == KFn && !g.Eff {
		g = fnType(g.Args, g.Res, true)
	}
	return unify(g, want)
}

func (t *T) String() string {
	t = prune(t)
	var parts []string
	for _, a := range t.Args {
		parts = append(parts, a.String())
	}
	switch t.K {
	case KVar:
		return "?"
	case KRigid:
		return t.Name
	case KFn:
		arrow := "->"
		if t.Eff {
			arrow = "=>"
		}
		parts = append(parts, arrow, t.Res.String())
	default:
		if len(parts) == 0 {
			return t.Def.Name
		}
		parts = append(parts, t.Def.Name)
	}
	return "[" + strings.Join(parts, " ") + "]"
}
