package main

import "strings"

type PKind int

const (
	PWild PKind = iota // Var may be nil
	PLit
	PCon
	PQuote
)

type Pat struct {
	K    PKind
	Var  *Var
	Lit  *S
	Key  string // identity of a literal or quotation
	Ctor *Ctor
	Sub  []*Pat
	Q    *Quote
}

func (c *checker) matchForm(sc *Scope, s *S, want *T) (*Node, *T) {
	if len(s.L) < 3 {
		fail(s.Pos, "match needs a value and at least one branch")
	}
	arms := s.L[1 : len(s.L)-1]
	for _, a := range arms {
		if a.K != SList || len(a.L) < 2 || !a.L[1].is("~>") {
			fail(a.Pos, "a branch [pattern ~> ...] is expected; the value examined must be a single expression")
		}
		if len(a.L) < 3 {
			fail(a.Pos, "this branch has no body")
		}
	}
	target, tt := c.infer(sc, s.L[0], nil)
	c.settle()
	res := fresh()
	n := &Node{Op: OMatch, Kids: []*Node{target}}
	var rows [][]*Pat
	for _, a := range arms {
		in := newScope(sc)
		p := c.pattern(in, a.L[0], tt)
		plain, code := erase(p)
		if !useful(rows, []*Pat{plain}) {
			fail(a.Pos, "this branch can never be reached")
		}
		if !code {
			rows = append(rows, []*Pat{plain})
		}
		b, t := c.body(in, a.L[2:], want)
		if !unify(res, t) {
			fail(a.L[len(a.L)-1].Pos, "this branch has type %s, but the others have type %s", t, res)
		}
		c.settle()
		n.Arms = append(n.Arms, Arm{p, b})
	}
	if useful(rows, []*Pat{{K: PWild}}) {
		fail(s.Pos, "the branches do not cover every value of type %s", tt)
	}
	return n, res
}

// erase replaces code patterns by _, and reports whether there were any.
func erase(p *Pat) (*Pat, bool) {
	if p.K == PQuote {
		return &Pat{K: PWild}, true
	}
	q, code := *p, false
	q.Sub = nil
	for _, s := range p.Sub {
		e, had := erase(s)
		q.Sub = append(q.Sub, e)
		code = code || had
	}
	return &q, code
}

func (c *checker) expectPat(s *S, got, want *T) {
	if !unify(got, want) {
		fail(s.Pos, "this pattern has type %s, but the value has type %s", got, want)
	}
	c.settle()
}

func (c *checker) pattern(sc *Scope, s *S, t *T) *Pat {
	switch s.K {
	case SInt:
		c.expectPat(s, tInt, t)
		return &Pat{K: PLit, Lit: s, Key: s.String()}
	case SStr:
		c.expectPat(s, tString, t)
		return &Pat{K: PLit, Lit: s, Key: s.String()}
	case SFloat:
		fail(s.Pos, "a floating-point literal may not be used as a pattern")
	case SSym:
		if s.Text == "_" {
			return &Pat{K: PWild}
		}
		if y := c.ctorSym(s); y != nil {
			if len(y.Ctor.Fields) > 0 {
				fail(s.Pos, "constructor %s carries values; write [... %s]", s.Text, s.Text)
			}
			c.expectPat(s, c.inst(y.Sch, s.Pos), t)
			return &Pat{K: PCon, Ctor: y.Ctor}
		}
		if !isName(strings.TrimSuffix(s.Text, "!")) { // TODO: really?
			fail(s.Pos, "%s is not a valid name for a pattern variable", s.Text)
		}
		return &Pat{K: PWild, Var: c.local(sc, s.Text, s.Pos, &Scheme{T: t})}
	}
	if s.L[0].is("quote") {
		return c.quotePattern(sc, s, t)
	}
	h := s.L[len(s.L)-1]
	if h.K != SSym {
		fail(h.Pos, "a constructor or record type is expected last")
	}
	l := s.L[:len(s.L)-1]
	if isTypeName(h.Text) && !isLabel(h) && !isAccessor(h) {
		d := c.recordDef(h)
		rt := freshCon(d)
		c.expectPat(s, rt, t)
		idx, xs, ts := fields(l, rt, s.Pos, true)
		p := &Pat{K: PCon, Ctor: d.Ctors[0], Sub: make([]*Pat, len(idx))}
		for i, x := range xs {
			p.Sub[idx[i]] = c.pattern(sc, x, ts[i])
		}
		return p
	}
	y := c.ctorSym(h)
	if y == nil {
		fail(h.Pos, "%s is not a constructor", h.Text)
	}
	if len(l) == 0 || len(l) != len(y.Ctor.Fields) {
		fail(s.Pos, "constructor %s carries %d values", h.Text, len(y.Ctor.Fields))
	}
	ct := prune(c.inst(y.Sch, s.Pos))
	c.expectPat(s, ct.Res, t)
	p := &Pat{K: PCon, Ctor: y.Ctor}
	for i, x := range l {
		p.Sub = append(p.Sub, c.pattern(sc, x, ct.Args[i]))
	}
	return p
}

func (c *checker) ctorSym(s *S) *Sym {
	var y *Sym
	if strings.Contains(s.Text, ":") {
		y = c.lookup(nil, s)
	} else if y = c.m.Syms[s.Text]; y == nil {
		y = prelude.Syms[s.Text]
	}
	if y != nil && y.Kind == SyCtor {
		return y
	}
	return nil
}

func (c *checker) quotePattern(sc *Scope, s *S, t *T) *Pat {
	if c.inQuote {
		fail(s.Pos, "quotations do not nest, even within a hole")
	}
	if len(s.L) != 2 {
		fail(s.Pos, "quote takes exactly one node")
	}
	c.expectPat(s, tExpr, t)
	q := c.template(s.L[1], false, func(x *S, q *Quote) {
		if x.K != SSym {
			fail(x.Pos, "a hole in a pattern holds a name or _")
		}
		if x.Text == "_" {
			return
		}
		if !isName(x.Text) {
			fail(x.Pos, "a hole in a pattern holds a name or _")
		}
		ht := tExpr
		if q.K == QSplice {
			ht = con(listDef, tExpr)
		}
		q.Var = c.local(sc, x.Text, x.Pos, &Scheme{T: ht})
	})
	oneSplice(q, s.Pos)
	return &Pat{K: PQuote, Q: q, Key: s.String()}
}

func oneSplice(q *Quote, pos Pos) {
	n := 0
	for _, k := range q.Kids {
		if k.K == QSplice {
			n++
		}
		oneSplice(k, pos)
	}
	if n > 1 {
		fail(pos, "each list in a pattern may contain at most one splice")
	}
}

// ---- coverage ----

func wilds(n int) []*Pat {
	out := make([]*Pat, n)
	for i := range out {
		out[i] = &Pat{K: PWild}
	}
	return out
}

// specialize keeps the rows that can match head, with its parts exposed.
func specialize(rows [][]*Pat, head *Pat, arity int) [][]*Pat {
	var out [][]*Pat
	for _, r := range rows {
		var sub []*Pat
		switch {
		case r[0].K == PWild:
			sub = wilds(arity)
		case r[0].K == head.K && r[0].Ctor == head.Ctor && r[0].Key == head.Key:
			sub = r[0].Sub
		default:
			continue
		}
		out = append(out, append(append([]*Pat{}, sub...), r[1:]...))
	}
	return out
}

// useful reports whether q matches a value that no row matches.
func useful(rows [][]*Pat, q []*Pat) bool {
	if len(q) == 0 {
		return len(rows) == 0
	}
	h, rest := q[0], q[1:]
	if h.K != PWild {
		return useful(specialize(rows, h, len(h.Sub)), append(append([]*Pat{}, h.Sub...), rest...))
	}
	seen := map[*Ctor]bool{}
	var d *TypeDef
	for _, r := range rows {
		if r[0].K == PCon {
			seen[r[0].Ctor] = true
			d = r[0].Ctor.Type
		}
	}
	if d != nil && len(seen) == len(d.Ctors) {
		for _, k := range d.Ctors {
			n := len(k.Fields)
			if useful(specialize(rows, &Pat{K: PCon, Ctor: k}, n), append(wilds(n), rest...)) {
				return true
			}
		}
		return false
	}
	var def [][]*Pat
	for _, r := range rows {
		if r[0].K == PWild {
			def = append(def, r[1:])
		}
	}
	return useful(def, rest)
}

