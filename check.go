package main

import (
	"embed"
	"os"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed std/*.due
var stdFS embed.FS

// ---- typed intermediate form ----

type Op int

const (
	OImm       Op = iota // I
	OInt                 // I
	OFloat               // F
	OStr                 // Str
	OVar                 // Var
	OGlobal              // Def
	OCtorFn              // Ctor
	OBuiltinFn           // Str: C name; I: arity
	OFieldFn             // I: index
	OCallD               // Def, Kids
	OCallV               // Kids[0] is the callee, the rest are arguments
	OCallB               // Str: C name, Kids
	OCon                 // Ctor, Kids, Idx
	OField               // I, Kids[0]
	OUpdate              // Kids[0], fields Kids[1:], Idx
	OList                // Kids
	ODict                // Kids: key value key value ...
	OLam                 // Fn
	OLet                 // Var, Kids[0]
	OBlock               // Kids
	OMatch               // Kids[0], Arms
	OQuote               // Q
)

type Node struct {
	Op   Op
	Kids []*Node
	Idx  []int
	I    int64
	F    float64
	Str  string
	Var  *Var
	Def  *Def
	Ctor *Ctor
	Fn   *Func
	Arms []Arm
	Q    *Quote
}

type Arm struct {
	Pat  *Pat
	Body *Node
}

type Var struct {
	Name  string
	Owner *Func
	Sch   *Scheme
	c     string
}

type Func struct {
	Name   string
	Params []*Var
	Body   *Node
	Self   *Var
	Caps   []*Var
	Eff    bool
	c      string
}

type Def struct {
	Name  string
	Mod   *Module
	Pos   Pos
	Body  *S
	IsFn  bool
	Sch   *Scheme
	Fn    *Func // the function, or the initializer of a value
	Refs  []*Def
	state int // 0 new, 1 active, 2 done, 3 failed
	c     string
}

type SymKind int

const (
	SyLocal SymKind = iota
	SyDef
	SyCtor
	SyBuiltin
)

type Sym struct {
	Kind SymKind
	Mod  *Module
	Var  *Var
	Def  *Def
	Ctor *Ctor
	C    string
	Sch  *Scheme
}

type Module struct {
	File   string
	Types  map[string]*TypeDef
	Syms   map[string]*Sym
	Prefix map[string]*Module
	Exp    map[string]bool // exported names, including constructors
	Defs   []*Def
	own    []*TypeDef
}

type Program struct {
	Root    string
	Errs    []*CompileError
	Mods    []*Module
	Values  []*Def // in order of initialization
	Main    *Def
	loaded  map[string]*Module
	loading map[string]bool
	vstate  map[*Def]int
	Warns []*CompileError
}

var errSkip = &CompileError{} // already reported elsewhere

func (p *Program) guard(f func()) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ce, is := r.(*CompileError)
			if !is {
				panic(r)
			}
			if ce != errSkip {
				p.Errs = append(p.Errs, ce)
			}
			ok = false
		}
	}()
	f()
	return true
}

func isTypeName(s string) bool {
	if i := strings.IndexByte(s, ':'); i > 0 {
		s = s[i+1:]
	}
	return s != "" && s[0] >= 'A' && s[0] <= 'Z'
}
func isTypeVar(s string) bool  { return len(s) == 1 && s[0] >= 'A' && s[0] <= 'Z' }
func isLabel(s *S) bool        { return s.K == SSym && len(s.Text) > 1 && strings.HasSuffix(s.Text, ":") }
func isAccessor(s *S) bool     { return s.K == SSym && len(s.Text) > 1 && s.Text[0] == ':' }
func labelName(s *S) string    { return strings.TrimSuffix(s.Text, ":") }
func isForm(s *S, h string) bool { return s.K == SList && s.L[0].is(h) }
func isFnLiteral(s *S) bool {
	return isForm(s, "fn") && len(s.L) >= 2 && s.L[1].K == SList
}

var reserved = map[string]bool{}

func init() {
	for _, w := range strings.Fields("def fn type import export match update list dict quote unquote splice _ -> => ~>") {
		reserved[w] = true
	}
}

// ---- built-in names ----

const preludeSrc = `
[type Bool [false true]]
[type Unit [unit]]
[type [A Option] [none [A some]]]
[type [A E Result] [[A ok] [E err]]]
[type [A List] [nil [A [A List] cons]]]
[type [A B Pair] [first: A second: B]]
`

var builtins = [][3]string{
	{"+", "[Int Int -> Int]", "due_add"}, {"-", "[Int Int -> Int]", "due_sub"},
	{"*", "[Int Int -> Int]", "due_mul"}, {"/", "[Int Int -> Int]", "due_div"},
	{"%", "[Int Int -> Int]", "due_rem"},
	{"=", "[Int Int -> Bool]", "due_eq"}, {"!=", "[Int Int -> Bool]", "due_ne"},
	{"<", "[Int Int -> Bool]", "due_lt"}, {"<=", "[Int Int -> Bool]", "due_le"},
	{">", "[Int Int -> Bool]", "due_gt"}, {">=", "[Int Int -> Bool]", "due_ge"},
	{"+.", "[Float Float -> Float]", "due_fadd"}, {"-.", "[Float Float -> Float]", "due_fsub"},
	{"*.", "[Float Float -> Float]", "due_fmul"}, {"/.", "[Float Float -> Float]", "due_fdiv"},
	{"=.", "[Float Float -> Bool]", "due_feq"}, {"!=.", "[Float Float -> Bool]", "due_fne"},
	{"<.", "[Float Float -> Bool]", "due_flt"}, {"<=.", "[Float Float -> Bool]", "due_fle"},
	{">.", "[Float Float -> Bool]", "due_fgt"}, {">=.", "[Float Float -> Bool]", "due_fge"},
	{"bool=", "[Bool Bool -> Bool]", "due_eq"},
	{"and", "[Bool Bool -> Bool]", "due_and"}, {"or", "[Bool Bool -> Bool]", "due_or"},
	{"not", "[Bool -> Bool]", "due_not"},
	{"str-concat", "[String String -> String]", "due_concat"},
	{"str=", "[String String -> Bool]", "due_str_eq"},
	{"int->string", "[Int -> String]", "due_int_to_string"},
	{"float->string", "[Float -> String]", "due_float_to_string"},
	{"int->float", "[Int -> Float]", "due_int_to_float"},
	{"float->int", "[Float -> Int]", "due_float_to_int"},
	{"print!", "[String => Unit]", "due_print"},
	{"read-line!", "[=> [String Option]]", "due_read_line"},
	{"map", "[[A List] [A -> B] -> [B List]]", "due_map"},
	{"map!", "[[A List] [A => B] => [B List]]", "due_map"},
	{"filter", "[[A List] [A -> Bool] -> [A List]]", "due_filter"},
	{"fold", "[[A List] B [B A -> B] -> B]", "due_fold"},
	{"fold!", "[[A List] B [B A => B] => B]", "due_fold"},
	{"each!", "[[A List] [A => Unit] => Unit]", "due_each"},
	{"dict-empty", "[K V Dict]", ""},
	{"dict-get", "[[K V Dict] K -> [V Option]]", "due_dict_get"},
	{"dict-put", "[[K V Dict] K V -> [K V Dict]]", "due_dict_put"},
	{"dict-remove", "[[K V Dict] K -> [K V Dict]]", "due_dict_remove"},
	{"dict->list", "[[K V Dict] -> [[K V Pair] List]]", "due_dict_to_list"},
	{"list->dict", "[[[K V Pair] List] -> [K V Dict]]", "due_list_to_dict"},
	{"expr->string", "[Expr -> String]", "due_expr_to_string"},
	{"int-literal", "[Expr -> [Int Option]]", "due_int_literal"},
	{"float-literal", "[Expr -> [Float Option]]", "due_float_literal"},
	{"string-literal", "[Expr -> [String Option]]", "due_string_literal"},
}

var (
	prelude                                 *Module
	tInt, tFloat, tString, tExpr            *T
	tBool, tUnit                            *T
	dictDef, listDef, optionDef             *TypeDef
)

func newModule(file string) *Module {
	return &Module{File: file, Types: map[string]*TypeDef{}, Syms: map[string]*Sym{},
		Prefix: map[string]*Module{}, Exp: map[string]bool{}}
}

func init() {
	m := newModule("<prelude>")
	prim := func(n string, ps ...*T) *TypeDef {
		d := &TypeDef{Name: n, Mod: m, Params: ps}
		m.Types[n] = d
		return d
	}
	tInt, tFloat = con(prim("Int")), con(prim("Float"))
	tString, tExpr = con(prim("String")), con(prim("Expr"))
	dictDef = prim("Dict", &T{K: KRigid, Name: "K"}, &T{K: KRigid, Name: "V"})
	prelude = m
	c := &checker{m: m}
	forms := parseSource(m.File, preludeSrc)
	for _, f := range forms {
		c.declareType(f)
	}
	for _, d := range m.own {
		c.defineType(d)
	}
	tBool, tUnit = con(m.Types["Bool"]), con(m.Types["Unit"])
	listDef, optionDef = m.Types["List"], m.Types["Option"]
	for _, b := range builtins {
		tv := map[string]*T{}
		t := c.parseType(parseSource("<builtin>", b[1])[0], nil, tv)
		m.Syms[b[0]] = &Sym{Kind: SyBuiltin, Mod: m, C: b[2], Sch: &Scheme{tvars(tv), t}}
	}
}

func tvars(m map[string]*T) []*T {
	var out []*T
	for _, t := range m {
		out = append(out, t)
	}
	return out
}

// ---- modules ----

func loadProgram(file string, needMain bool) *Program {
	p := &Program{Root: filepath.Dir(file), loaded: map[string]*Module{},
		loading: map[string]bool{}, vstate: map[*Def]int{}}
	p.guard(func() {
		m := p.loadFile(file, Pos{File: file})
		if s := m.Syms["main!"]; s != nil && s.Kind == SyDef && s.Def.Mod == m {
			t := prune(s.Sch.T)
			if t.K != KFn || len(t.Args) != 0 || !t.Eff || prune(t.Res).Def != tUnit.Def {
				fail(s.Def.Pos, "main! must have type [=> Unit]")
			}
			p.Main = s.Def
		} else if needMain {
			fail(Pos{File: file}, "main! is not defined")
		}
	})
	return p
}

func (p *Program) warn(pos Pos, format string, a ...any) {
	p.Warns = append(p.Warns, &CompileError{pos, fmt.Sprintf(format, a...)})
}

func (p *Program) warnBidi(file, src string) {
	line, col := 1, 1
	for _, r := range src {
		if r == 0x61C || r == 0x200E || r == 0x200F ||
			(r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) {
			p.warn(Pos{file, line, col}, "bidirectional control character %U", r)
		}
		col++
		if r == '\n' {
			line, col = line+1, 1
		}
	}
}

func (p *Program) load(path string, at Pos) *Module {
	if strings.HasPrefix(path, "std/") {
		b, err := stdFS.ReadFile(path + ".due")
		if err != nil {
			fail(at, "there is no standard module %q", path)
		}
		return p.loadSource(path, "<"+path+">", string(b), at)
	}
	return p.loadFile(filepath.Join(p.Root, filepath.FromSlash(path)+".due"), at)
}

func (p *Program) loadFile(file string, at Pos) *Module {
	key, err := filepath.Abs(file)
	if real, err := filepath.EvalSymlinks(key); err == nil {
		key = real
	}
	if err != nil {
		fail(at, "%v", err)
	}
	if m := p.loaded[key]; m != nil {
		return m
	}
	b, err := os.ReadFile(file)
	if err != nil {
		fail(at, "%v", err)
	}
	return p.loadSource(key, file, string(b), at)
}

func (p *Program) loadSource(key, file, src string, at Pos) *Module {
	if m := p.loaded[key]; m != nil {
		return m
	}
	if p.loading[key] {
		fail(at, "modules import one another in a circle through %s", file)
	}
	p.loading[key] = true
	m := newModule(file)
	c := &checker{p: p, m: m}
	p.warnBidi(file, src)
	c.module(parseSource(file, src))
	if len(p.Errs) > 0 {
		panic(errSkip)
	}
	delete(p.loading, key)
	p.loaded[key] = m
	p.Mods = append(p.Mods, m)
	return m
}

type pending struct {
	key  bool // t must be a dictionary key type; otherwise a field access
	t    *T
	name string
	res  *T
	node *Node
	pos  Pos
}

type checker struct {
	p       *Program
	m       *Module
	fn      *Func
	def     *Def
	pend    []*pending
	inQuote bool
	eff     int
}

type Scope struct {
	up   *Scope
	vars map[string]*Sym
	tv   map[string]*T
}

func newScope(up *Scope) *Scope { return &Scope{up: up, vars: map[string]*Sym{}} }

func (c *checker) validName(n string, pos Pos) {
	if reserved[n] {
		fail(pos, "%s is a reserved word", n)
	}
	if strings.Contains(n, ":") || isTypeName(n) {
		fail(pos, "%s is not a valid name for a value", n)
	}
}

func (c *checker) declare(n string, s *Sym, pos Pos) {
	c.validName(n, pos)
	if c.m.Syms[n] != nil || (prelude != nil && prelude.Syms[n] != nil) {
		fail(pos, "%s is already defined", n)
	}
	c.m.Syms[n] = s
}

func (c *checker) addType(n string, d *TypeDef, pos Pos) {
	if c.m.Types[n] != nil || (prelude != nil && prelude.Types[n] != nil) {
		fail(pos, "type %s is already defined", n)
	}
	c.m.Types[n] = d
}

func (c *checker) module(forms []*S) {
	if len(forms) == 0 {
		fail(Pos{File: c.m.File}, "a module needs at least one declaration")
	}
	var exports []*S

	for _, f := range forms {
		if f.K != SList || f.L[0].K != SSym {
			fail(f.Pos, "a declaration is expected here")
		}
		switch f.L[0].Text {
		case "export":
			if len(f.L) != 2 || f.L[1].K != SList {
				fail(f.Pos, "write [export [name ...]]")
			}
			exports = append(exports, f.L[1].L...)
		case "import":
			c.importForm(f)
		case "type":
			c.declareType(f)
		case "def":
			c.collectDef(f)
		default:
			fail(f.Pos, "a declaration is expected here")
		}
	}
	for _, d := range c.m.own {
		c.defineType(d)
	}
	for _, d := range c.m.Defs {
		if d.IsFn {
			d := d
			c.p.guard(func() {
				sig := c.signature(nil, d.Body.L[1])
				d.Sch = &Scheme{tvars(sig.tv), sig.t}
				c.effectName(d.Name, sig.t, d.Pos)
				c.m.Syms[d.Name].Sch = d.Sch
			})
		}
	}
	if len(c.p.Errs) > 0 {
		panic(errSkip)
	}
	for _, d := range c.m.Defs {
		c.p.ensure(d)
	}
	if len(c.p.Errs) > 0 {
		panic(errSkip)
	}
	c.order()
	c.exports(&S{K: SList, L: exports})
}

func (c *checker) importForm(f *S) {
	if len(f.L) != 3 || f.L[2].K != SStr {
		fail(f.Pos, `write [import prefix "path"] or [import [name ...] "path"]`)
	}
	im := c.p.load(f.L[2].Text, f.Pos)
	w := f.L[1]
	if w.K == SSym {
		if !isName(w.Text) {
			fail(w.Pos, "%s is not a valid module alias", w.Text)
		}
		c.validName(w.Text, w.Pos)
		if c.m.Prefix[w.Text] != nil {
			fail(w.Pos, "prefix %s is already used", w.Text)
		}
		c.m.Prefix[w.Text] = im
		return
	}
	if w.K != SList {
		fail(w.Pos, "a prefix or a list of names is expected")
	}
	for _, n := range w.L {
		y := im.Syms[n.Text]
		if n.K != SSym || !im.Exp[n.Text] || (y != nil && y.Kind == SyCtor) {
			fail(n.Pos, "%s is not a value or type exported by %q", n, f.L[2].Text)
		}
		if d := im.Types[n.Text]; d != nil {
			c.addType(n.Text, d, n.Pos)
			if !d.Record {
				for _, k := range d.Ctors {
					c.declare(k.Name, im.Syms[k.Name], n.Pos)
				}
			}
		} else {
			c.declare(n.Text, im.Syms[n.Text], n.Pos)
		}
	}
}

func (c *checker) exports(l *S) {
	for _, n := range l.L {
		if n.K != SSym {
			fail(n.Pos, "a name is expected")
		}
		if c.m.Exp[n.Text] {
			fail(n.Pos, "%s is exported twice", n.Text)
		}
		if d := c.m.Types[n.Text]; d != nil && d.Mod == c.m {
			c.m.Exp[n.Text] = true
			if !d.Record {
				for _, k := range d.Ctors {
					c.m.Exp[k.Name] = true
				}
			}
			continue
		}
		s := c.m.Syms[n.Text]
		if s == nil || s.Mod != c.m || s.Kind != SyDef {
			fail(n.Pos, "%s is not a definition or type of this module", n.Text)
		}
		c.m.Exp[n.Text] = true
	}
	for _, n := range l.L {
		visible := func(t *T) {
			walk(t, func(x *T) {
				if x.K == KCon && x.Def.Mod == c.m && !c.m.Exp[x.Def.Name] {
					fail(n.Pos, "%s mentions type %s, which is not exported", n.Text, x.Def.Name)
				}
			})
		}
		if d := c.m.Types[n.Text]; d != nil {
			for _, k := range d.Ctors {
				for _, t := range k.Fields {
					visible(t)
				}
			}
		} else {
			visible(c.m.Syms[n.Text].Sch.T)
		}
	}
}

func (c *checker) collectDef(f *S) {
	if len(f.L) != 3 || f.L[1].K != SSym {
		fail(f.Pos, "write [def name expression]")
	}
	d := &Def{Name: f.L[1].Text, Mod: c.m, Pos: f.L[1].Pos, Body: f.L[2], IsFn: isFnLiteral(f.L[2])}
	c.declare(d.Name, &Sym{Kind: SyDef, Mod: c.m, Def: d}, d.Pos)
	c.m.Defs = append(c.m.Defs, d)
}

// ---- types ----

func (c *checker) declareType(f *S) {
	if len(f.L) != 3 || f.L[2].K != SList {
		fail(f.Pos, "write [type Name [...]]")
	}
	h := f.L[1]
	d := &TypeDef{Mod: c.m, src: f.L[2]}
	name := h
	if h.K == SList {
		if len(h.L) < 2 {
			fail(h.Pos, "a type without parameters is written without brackets")
		}
		name = h.L[len(h.L)-1]
		seen := map[string]bool{}
		for _, a := range h.L[:len(h.L)-1] {
			if a.K != SSym || !isTypeVar(a.Text) || seen[a.Text] {
				fail(a.Pos, "distinct single capital letters are expected as type parameters")
			}
			seen[a.Text] = true
			d.Params = append(d.Params, &T{K: KRigid, Name: a.Text})
		}
	}
	if name.K != SSym || !isTypeName(name.Text) || isTypeVar(name.Text) || strings.Contains(name.Text, ":") {
		fail(name.Pos, "a type name begins with a capital letter and is longer than one")
	}
	d.Name = name.Text
	c.addType(d.Name, d, name.Pos)
	c.m.own = append(c.m.own, d)
}

func (c *checker) defineType(d *TypeDef) {
	sc := newScope(nil)
	sc.tv = map[string]*T{}
	for _, p := range d.Params {
		sc.tv[p.Name] = p
	}
	l := d.src.L
	if isLabel(l[0]) {
		d.Record = true
		k := &Ctor{Name: d.Name, Type: d}
		if len(l)%2 != 0 {
			fail(d.src.Pos, "each field needs a label and a type")
		}
		seen := map[string]bool{}
		for i := 0; i < len(l); i += 2 {
			if !isLabel(l[i]) {
				fail(l[i].Pos, "a field label is expected")
			}
			n := labelName(l[i])
			if seen[n] || strings.HasSuffix(n, "!") {
				fail(l[i].Pos, "invalid or repeated field %s", n)
			}
			seen[n] = true
			k.Labels = append(k.Labels, n)
			k.Fields = append(k.Fields, c.parseType(l[i+1], sc, nil))
		}
		d.Ctors = []*Ctor{k}
		return
	}
	self := con(d, d.Params...)
	for i, a := range l {
		k := &Ctor{Tag: i, Type: d}
		n := a
		if a.K == SList {
			n = a.L[len(a.L)-1]
			if len(a.L) < 2 {
				fail(a.Pos, "a constructor that carries nothing is written without brackets")
			}
			for _, x := range a.L[:len(a.L)-1] {
				k.Fields = append(k.Fields, c.parseType(x, sc, nil))
			}
		}
		if n.K != SSym {
			fail(n.Pos, "a constructor name is expected")
		}
		if strings.HasSuffix(n.Text, "!") {
			fail(n.Pos, "a constructor is pure; its name may not end in !")
		}
		if prelude != c.m && !isName(n.Text) {
			fail(n.Pos, "%s is not a valid constructor name", n.Text)
		}
		k.Name = n.Text
		d.Ctors = append(d.Ctors, k)
		t := self
		if len(k.Fields) > 0 {
			t = fnType(k.Fields, self, false)
		}
		c.declare(k.Name, &Sym{Kind: SyCtor, Mod: c.m, Ctor: k, Sch: &Scheme{d.Params, t}}, n.Pos)
	}
}

func (c *checker) findType(s *S) *TypeDef {
	n := s.Text
	if i := strings.IndexByte(n, ':'); i > 0 {
		im := c.m.Prefix[n[:i]]
		if im == nil {
			fail(s.Pos, "unknown module prefix %s", n[:i])
		}
		if d := im.Types[n[i+1:]]; d != nil && im.Exp[n[i+1:]] {
			return d
		}
		fail(s.Pos, "type %s is not exported", n)
	}
	if d := c.m.Types[n]; d != nil {
		return d
	}
	if d := prelude.Types[n]; d != nil {
		return d
	}
	fail(s.Pos, "unknown type %s", n)
	return nil
}

// parseType reads a type. Unknown type variables are added to tv, or
// rejected when tv is nil.
func (c *checker) parseType(s *S, sc *Scope, tv map[string]*T) *T {
	if s.K == SSym && isTypeVar(s.Text) {
		for x := sc; x != nil; x = x.up {
			if t := x.tv[s.Text]; t != nil {
				return t
			}
		}
		if tv == nil {
			fail(s.Pos, "unknown type parameter %s", s.Text)
		}
		if tv[s.Text] == nil {
			tv[s.Text] = &T{K: KRigid, Name: s.Text}
		}
		return tv[s.Text]
	}
	if s.K == SSym {
		d := c.findType(s)
		if len(d.Params) != 0 {
			fail(s.Pos, "type %s needs %d arguments", s.Text, len(d.Params))
		}
		return con(d)
	}
	if s.K != SList {
		fail(s.Pos, "a type is expected")
	}
	for i, x := range s.L {
		if x.is("->") || x.is("=>") {
			if i != len(s.L)-2 {
				fail(s.Pos, "exactly one result type must follow the arrow")
			}
			var ps []*T
			for _, a := range s.L[:i] {
				ps = append(ps, c.parseType(a, sc, tv))
			}
			return fnType(ps, c.parseType(s.L[i+1], sc, tv), x.is("=>"))
		}
	}
	h := s.L[len(s.L)-1]
	if h.K != SSym || !isTypeName(h.Text) || isTypeVar(h.Text) {
		fail(h.Pos, "a type name is expected last")
	}
	d := c.findType(h)
	if len(s.L)-1 != len(d.Params) || len(d.Params) == 0 {
		fail(s.Pos, "type %s takes %d arguments", h.Text, len(d.Params))
	}
	var args []*T
	for _, a := range s.L[:len(s.L)-1] {
		args = append(args, c.parseType(a, sc, tv))
	}
	if d == dictDef && s.Pos.File != "<builtin>" && !isKey(args[0]) {
		fail(s.Pos, "dictionary keys must be Int, Bool or String")
	}
	return con(d, args...)
}

func isKey(t *T) bool {
	t = prune(t)
	return t.K == KCon && (t.Def == tInt.Def || t.Def == tString.Def || t.Def == prelude.Types["Bool"])
}

type sigInfo struct {
	names []*S
	types []*T
	t     *T
	tv    map[string]*T
}

func (c *checker) signature(sc *Scope, s *S) *sigInfo {
	g := &sigInfo{tv: map[string]*T{}}
	i := 0
	for i < len(s.L) && isLabel(s.L[i]) {
		if i+1 >= len(s.L) {
			fail(s.L[i].Pos, "this parameter has no type")
		}
		g.names = append(g.names, s.L[i])
		g.types = append(g.types, c.parseType(s.L[i+1], sc, g.tv))
		i += 2
	}
	if i >= len(s.L) || !(s.L[i].is("->") || s.L[i].is("=>")) {
		fail(s.Pos, "a signature is written [name: Type ... -> Type], with a space after each colon")
	}
	if i != len(s.L)-2 {
		fail(s.Pos, "exactly one result type must follow the arrow")
	}
	g.t = fnType(g.types, c.parseType(s.L[i+1], sc, g.tv), s.L[i].is("=>"))
	return g
}

// ---- definitions ----

func (p *Program) ensure(d *Def) {
	if d.state != 0 {
		return
	}
	d.state = 1
	c := &checker{p: p, m: d.Mod, def: d}
	ok := p.guard(func() {
		if d.IsFn {
			d.Fn = c.lambda(nil, d.Body, c.signature(nil, d.Body.L[1]), nil, d.Name)
			c.finish()
			return
		}
		f := &Func{Name: "init-" + d.Name}
		c.fn = f
		n, t := c.infer(newScope(nil), d.Body, nil)
		c.finish()
		c.effectName(d.Name, t, d.Pos)
		f.Body = n
		d.Fn = f
		d.Sch = generalize(nil, t)
		d.Mod.Syms[d.Name].Sch = d.Sch
	})
	d.state = 2
	if !ok {
		d.state = 3
	}
}

// order repeatedly takes the first definition in the text whose
// dependencies have all been initialized.
func (c *checker) order() {
	deps := map[*Def][]*Def{}
	var left []*Def
	for _, d := range c.m.Defs {
		if d.IsFn {
			continue
		}
		d := d
		left = append(left, d)
		seen := map[*Def]bool{}
		var visit func(x *Def)
		visit = func(x *Def) {
			for _, r := range x.Refs {
				if r.Mod != c.m || seen[r] {
					continue
				}
				seen[r] = true
				if r.IsFn {
					visit(r)
				} else {
					deps[d] = append(deps[d], r)
				}
			}
		}
		visit(d)
	}
	done := map[*Def]bool{}
	blocked := func(d *Def) *Def {
		for _, r := range deps[d] {
			if !done[r] {
				return r
			}
		}
		return nil
	}
	for len(left) > 0 {
		i := 0
		for i < len(left) && blocked(left[i]) != nil {
			i++
		}
		if i == len(left) {
			d := left[0]
			for seen := map[*Def]bool{}; !seen[d]; d = blocked(d) {
				seen[d] = true
			}
			fail(d.Pos, "the value of %s depends on itself", d.Name)
		}
		done[left[i]] = true
		c.p.Values = append(c.p.Values, left[i])
		left = append(left[:i], left[i+1:]...)
	}
}

func generalize(sc *Scope, t *T) *Scheme {
	bound := map[*T]bool{}
	for ; sc != nil; sc = sc.up {
		for _, s := range sc.vars {
			own := map[*T]bool{}
			for _, v := range s.Sch.Vars {
				own[v] = true
			}
			walk(s.Sch.T, func(x *T) {
				if x.K == KVar && !own[x] {
					bound[x] = true
				}
			})
		}
	}
	var vs []*T
	walk(t, func(x *T) {
		if x.K == KVar && !bound[x] {
			bound[x] = true
			vs = append(vs, x)
		}
	})
	return &Scheme{vs, t}
}

func (c *checker) inst(s *Scheme, pos Pos) *T {
	if len(s.Vars) == 0 {
		return s.T
	}
	m := map[*T]*T{}
	for _, v := range s.Vars {
		m[v] = fresh()
	}
	t := subst(s.T, m)
	walk(t, func(x *T) {
		if x.K == KCon && x.Def == dictDef {
			c.pend = append(c.pend, &pending{key: true, t: x.Args[0], pos: pos})
		}
	})
	return t
}

// settle resolves the constraints whose types have become known.
func (c *checker) settle() {
	for again := true; again; {
		again = false
		old := c.pend
		c.pend = nil
		for _, p := range old {
			t := prune(p.t)
			if t.K == KVar {
				c.pend = append(c.pend, p)
				continue
			}
			again = true
			if p.key {
				if !isKey(t) {
					fail(p.pos, "dictionary keys must be Int, Bool or String, not %s", t)
				}
				continue
			}
			i, ft := fieldOf(t, p.name)
			if i < 0 {
				fail(p.pos, "type %s has no field %s", t, p.name)
			}
			p.node.I = int64(i)
			if !unify(p.res, ft) {
				fail(p.pos, "field %s has type %s, but %s is needed", p.name, ft, p.res)
			}
		}
	}
}

func (c *checker) finish() {
	c.settle()
	if len(c.pend) > 0 {
		p := c.pend[0]
		if p.key {
			fail(p.pos, "the type of the dictionary's keys cannot be determined")
		}
		fail(p.pos, "the record type for field %s cannot be determined", p.name)
	}
}

func fieldOf(t *T, name string) (int, *T) {
	if t.K == KCon && t.Def.Record {
		k := t.Def.Ctors[0]
		for i, l := range k.Labels {
			if l == name {
				ft := subst(k.Fields[i], paramMap(t.Def, t.Args))
				if k.Fields[i].K == KRigid { // declared as a variable; see coerce
					ft = &T{K: KVar, Ref: ft}
				}
				return i, ft
			}
		}
	}
	return -1, nil
}

func paramMap(d *TypeDef, args []*T) map[*T]*T {
	m := map[*T]*T{}
	for i, p := range d.Params {
		m[p] = args[i]
	}
	return m
}

func (c *checker) effectName(n string, t *T, pos Pos) {
	t = prune(t)
	eff := t.K == KFn && t.Eff
	if eff && !strings.HasSuffix(n, "!") {
		fail(pos, "%s is an effectful function; its name must end in !", n)
	}
	if !eff && strings.HasSuffix(n, "!") {
		fail(pos, "%s is not an effectful function; its name may not end in !", n)
	}
}

func (c *checker) local(sc *Scope, n string, pos Pos, sch *Scheme) *Var {
	c.validName(n, pos)
	used := c.m.Syms[n] != nil || prelude.Syms[n] != nil
	for x := sc; x != nil; x = x.up {
		used = used || x.vars[n] != nil
	}
	if used {
		fail(pos, "%s is already visible here; choose another name", n)
	}
	c.effectName(n, sch.T, pos)
	v := &Var{Name: n, Owner: c.fn, Sch: sch}
	sc.vars[n] = &Sym{Kind: SyLocal, Var: v, Sch: sch}
	return v
}

func (c *checker) lambda(sc *Scope, s *S, g *sigInfo, self *Var, name string) *Func {
	if len(s.L) < 3 {
		fail(s.Pos, "this function has no body")
	}
	f := &Func{Name: name, Self: self, Eff: g.t.Eff}
	old, eff := c.fn, c.eff
	c.fn = f
	in := newScope(sc)
	in.tv = g.tv
	for i, n := range g.names {
		f.Params = append(f.Params, c.local(in, labelName(n), n.Pos, &Scheme{T: g.types[i]}))
	}
	n, t := c.body(in, s.L[2:], g.t.Res)
	c.agree(s.L[len(s.L)-1], n, t, g.t.Res)
	f.Body = n
	c.fn, c.eff = old, eff
	return f
}

// body checks a sequence. hint is the type expected of its value, if known;
// the caller must still compare the types.
func (c *checker) body(up *Scope, items []*S, hint *T) (*Node, *T) {
	sc := newScope(up)
	b := &Node{Op: OBlock}
	last := len(items) - 1
	for _, s := range items[:last] {
		if isForm(s, "def") {
			b.Kids = append(b.Kids, c.localDef(sc, s))
			continue
		}
		before := c.eff
		n, _ := c.infer(sc, s, nil)
		if c.eff == before {
			c.p.warn(s.Pos, "the value of this pure expression is discarded")
		}
		b.Kids = append(b.Kids, n)
	}
	if isForm(items[last], "def") {
		fail(items[last].Pos, "a body must end with an expression")
	}
	n, t := c.infer(sc, items[last], hint)
	if len(b.Kids) == 0 {
		return n, t
	}
	b.Kids = append(b.Kids, n)
	return b, t
}

func (c *checker) localDef(sc *Scope, s *S) *Node {
	if len(s.L) != 3 || s.L[1].K != SSym {
		fail(s.Pos, "write [def name expression]")
	}
	name, x := s.L[1], s.L[2]
	outer := c.pend
	c.pend = nil
	var v *Var
	var n *Node
	if isFnLiteral(x) {
		g := c.signature(sc, x.L[1])
		v = c.local(sc, name.Text, name.Pos, &Scheme{tvars(g.tv), g.t})
		n = &Node{Op: OLam, Fn: c.lambda(sc, x, g, v, name.Text)}
		c.finish()
	} else {
		before := c.eff
		var t *T
		n, t = c.infer(sc, x, nil)
		c.finish()
		sch := generalize(sc, t)
		if c.eff != before && len(sch.Vars) > 0 {
			fail(name.Pos, "the type of %s is not fully determined, and its content has an effect", name.Text)
		}
		v = c.local(sc, name.Text, name.Pos, sch)
	}
	c.pend = append(outer, c.pend...)
	return &Node{Op: OLet, Var: v, Kids: []*Node{n}}
}

// ---- expressions ----

func (c *checker) check(sc *Scope, s *S, want *T) (*Node, *T) {
	n, t := c.infer(sc, s, want)
	c.agree(s, n, t, want)
	return n, want
}

func (c *checker) agree(s *S, n *Node, t, want *T) {
	if !coerce(t, want) {
		fail(s.Pos, "this has type %s, but %s is expected", t, want)
	}
	c.settle()
	c.selector(s, n, t)
}

// selector requires the record type of [fn :x] to be known by now.
func (c *checker) selector(s *S, n *Node, t *T) {
	if n.Op == OFieldFn && prune(prune(t).Args[0]).K == KVar {
		fail(s.Pos, "the record type is not known here; write the function in full")
	}
}

func (c *checker) lookup(sc *Scope, s *S) *Sym {
	n := s.Text
	if reserved[n] {
		fail(s.Pos, "%s is not permitted here", n)
	}
	if isLabel(s) {
		fail(s.Pos, "label %s is not permitted here", n)
	}
	var y *Sym
	if i := strings.IndexByte(n, ':'); i > 0 {
		im := c.m.Prefix[n[:i]]
		if im == nil {
			fail(s.Pos, "unknown module alias %s; is a space missing after the colon?", n[:i])
		}
		if !im.Exp[n[i+1:]] || im.Syms[n[i+1:]] == nil {
			fail(s.Pos, "%s is not exported", n)
		}
		y = im.Syms[n[i+1:]]
	} else {
		for x := sc; x != nil && y == nil; x = x.up {
			y = x.vars[n]
		}
		if y == nil {
			y = c.m.Syms[n]
		}
		if y == nil {
			y = prelude.Syms[n]
		}
	}
	if y == nil {
		if len(n) > 1 && strings.ContainsAny(n, "->=") {
			fail(s.Pos, "%s is not defined; is a space missing?", n)
		}
		fail(s.Pos, "%s is not defined", n)
	}
	if y.Kind == SyDef {
		d := y.Def
		if d.Sch == nil {
			if d.state == 1 {
				fail(s.Pos, "the value of %s depends on itself", d.Name)
			}
			c.p.ensure(d)
			if d.state == 3 {
				panic(errSkip)
			}
		}
		c.def.Refs = append(c.def.Refs, d)
	}
	return y
}

func symValue(y *Sym) *Node {
	switch y.Kind {
	case SyLocal:
		return &Node{Op: OVar, Var: y.Var}
	case SyDef:
		return &Node{Op: OGlobal, Def: y.Def}
	case SyCtor:
		if len(y.Ctor.Fields) == 0 {
			return &Node{Op: OImm, I: int64(y.Ctor.Tag)}
		}
		return &Node{Op: OCtorFn, Ctor: y.Ctor}
	}
	if y.C == "" { // dict-empty
		return &Node{Op: OImm}
	}
	return &Node{Op: OBuiltinFn, Str: y.C, I: int64(len(y.Sch.T.Args))}
}

func symCall(y *Sym, args []*Node) *Node {
	switch {
	case y.Kind == SyDef && y.Def.IsFn:
		return &Node{Op: OCallD, Def: y.Def, Kids: args}
	case y.Kind == SyCtor:
		return &Node{Op: OCon, Ctor: y.Ctor, Kids: args}
	case y.Kind == SyBuiltin:
		return &Node{Op: OCallB, Str: y.C, Kids: args}
	}
	return &Node{Op: OCallV, Kids: append([]*Node{symValue(y)}, args...)}
}

func (c *checker) infer(sc *Scope, s *S, want *T) (*Node, *T) {
	switch s.K {
	case SInt:
		return &Node{Op: OInt, I: s.I}, tInt
	case SFloat:
		return &Node{Op: OFloat, F: s.F}, tFloat
	case SStr:
		return &Node{Op: OStr, Str: s.Text}, tString
	case SSym:
		if isAccessor(s) {
			fail(s.Pos, "nothing precedes %s; for the function write [fn %s]", s.Text, s.Text)
		}
		y := c.lookup(sc, s)
		t := c.inst(y.Sch, s.Pos)
		if prune(t).K == KFn {
			fail(s.Pos, "to mention function %s without calling it, write [fn %s]", s.Text, s.Text)
		}
		return symValue(y), t
	}
	if h := s.L[0]; h.K == SSym {
		switch h.Text {
		case "fn":
			return c.fnForm(sc, s, want)
		case "quote":
			return c.quoteForm(sc, s)
		case "def", "type", "import", "export":
			fail(s.Pos, "%s is not permitted here", h.Text)
		}
	}
	if h := s.L[len(s.L)-1]; h.K == SSym {
		switch h.Text {
		case "match":
			return c.matchForm(sc, s, want)
		case "update":
			return c.updateForm(sc, s)
		case "list":
			return c.listForm(sc, s)
		case "dict":
			return c.dictForm(sc, s)
		}
		if isTypeName(h.Text) && !isAccessor(h) && !isLabel(h) {
			return c.recordForm(sc, s, h)
		}
	}
	return c.apply(sc, s)
}

func (c *checker) fnForm(sc *Scope, s *S, want *T) (*Node, *T) {
	if len(s.L) < 2 {
		fail(s.Pos, "fn needs a name or a signature")
	}
	x := s.L[1]
	if x.K == SList {
		g := c.signature(sc, x)
		f := c.lambda(sc, s, g, nil, "fn")
		return &Node{Op: OLam, Fn: f}, c.inst(&Scheme{tvars(g.tv), g.t}, s.Pos)
	}
	if len(s.L) != 2 || x.K != SSym {
		fail(s.Pos, "write [fn name] or [fn [signature] body ...]")
	}
	if isAccessor(x) {
		n := &Node{Op: OFieldFn}
		a, r := fresh(), fresh()
		c.pend = append(c.pend, &pending{t: a, name: x.Text[1:], res: r, node: n, pos: x.Pos})
		if want != nil {
			if w := prune(want); w.K == KFn && len(w.Args) == 1 {
				unify(a, w.Args[0])
				c.settle()
			}
		}
		return n, fnType([]*T{a}, r, false)
	}

	y := c.lookup(sc, x)
	t := c.inst(y.Sch, x.Pos)
	if prune(t).K != KFn {
		fail(x.Pos, "%s is not a function", x.Text)
	}
	return symValue(y), t
}

type item struct {
	n *Node
	t *T
	s *S
}

func (c *checker) apply(sc *Scope, s *S) (*Node, *T) {
	var pile []item
	calls := 0
	for _, x := range s.L {
		if isAccessor(x) {
			if len(pile) == 0 {
				fail(x.Pos, "%s has no operand", x.Text)
			}
			c.settle()
			top := &pile[len(pile)-1]
			t := prune(top.t)
			if t.K == KVar {
				fail(x.Pos, "the record type for %s is not known here", x.Text)
			}
			i, ft := fieldOf(t, x.Text[1:])
			if i < 0 {
				fail(x.Pos, "type %s has no field %s", t, x.Text[1:])
			}
			*top = item{&Node{Op: OField, I: int64(i), Kids: []*Node{top.n}}, ft, x}
			calls++
			continue
		}
		if x.K != SSym {
			n, t := c.infer(sc, x, nil)
			pile = append(pile, item{n, t, x})
			continue
		}
		y := c.lookup(sc, x)
		t := prune(c.inst(y.Sch, x.Pos))
		if t.K != KFn {
			pile = append(pile, item{symValue(y), t, x})
			continue
		}
		k := len(t.Args)
		if len(pile) < k {
			fail(x.Pos, "%s needs %d operands, but only %d are present", x.Text, k, len(pile))
		}
		if t.Eff { // TODO: pus ahead or behind?
			c.eff++
		}
		if t.Eff && !c.fn.Eff {
			fail(x.Pos, "%s has an effect, which is not permitted in a pure context", x.Text)
		}
		var args []*Node
		for i, a := range pile[len(pile)-k:] {
			if !coerce(a.t, t.Args[i]) {
				fail(a.s.Pos, "operand %d of %s has type %s, but %s is expected", i+1, x.Text, a.t, t.Args[i])
			}
			c.selector(a.s, a.n, a.t)
			c.settle()
			args = append(args, a.n)
		}
		pile = append(pile[:len(pile)-k], item{symCall(y, args), t.Res, x})
		calls++
	}
	if calls == 0 {
		fail(s.Pos, "nothing is called in this list")
	}
	if len(pile) != 1 {
		fail(s.Pos, "%d values remain; exactly one is required", len(pile))
	}
	return pile[0].n, pile[0].t
}

func (c *checker) listForm(sc *Scope, s *S) (*Node, *T) {
	l := s.L[:len(s.L)-1]
	if len(l) == 0 {
		fail(s.Pos, "the empty list is written nil")
	}
	n, e := &Node{Op: OList}, fresh()
	for _, x := range l {
		k, _ := c.check(sc, x, e)
		n.Kids = append(n.Kids, k)
	}
	return n, con(listDef, e)
}

func (c *checker) dictForm(sc *Scope, s *S) (*Node, *T) {
	l := s.L[:len(s.L)-1]
	if len(l) == 0 {
		fail(s.Pos, "the empty dictionary is written dict-empty")
	}
	if len(l)%2 != 0 {
		fail(s.Pos, "each key needs a value")
	}
	n, k, v := &Node{Op: ODict}, fresh(), fresh()
	c.pend = append(c.pend, &pending{key: true, t: k, pos: s.Pos})
	keys := map[string]bool{}
	for i, x := range l {
		if i%2 == 0 && (x.K == SInt || x.K == SStr || x.is("true") || x.is("false")) {
			if keys[x.String()] {
				c.p.warn(x.Pos, "key %s is repeated; the last value is kept", x)
			}
			keys[x.String()] = true
		}
		w := k
		if i%2 == 1 {
			w = v
		}
		a, _ := c.check(sc, x, w)
		n.Kids = append(n.Kids, a)
	}
	return n, con(dictDef, k, v)
}

func (c *checker) recordDef(h *S) *TypeDef {
	if isTypeVar(h.Text) {
		fail(h.Pos, "a type parameter cannot be constructed")
	}
	d := c.findType(h)
	if !d.Record {
		fail(h.Pos, "%s is not a record type", h.Text)
	}
	return d
}

// fields pairs labels with contents and returns the index of each field.
func fields(l []*S, t *T, pos Pos, all bool) (idx []int, xs []*S, ts []*T) {
	if len(l)%2 != 0 {
		fail(pos, "each label is followed by exactly one expression")
	}
	seen := map[int]bool{}
	for i := 0; i < len(l); i += 2 {
		if !isLabel(l[i]) {
			fail(l[i].Pos, "a field label is expected")
		}
		k, ft := fieldOf(t, labelName(l[i]))
		if k < 0 {
			fail(l[i].Pos, "type %s has no field %s", t, labelName(l[i]))
		}
		if seen[k] {
			fail(l[i].Pos, "field %s is given twice", labelName(l[i]))
		}
		seen[k] = true
		idx, xs, ts = append(idx, k), append(xs, l[i+1]), append(ts, ft)
	}
	if all {
		for i, n := range t.Def.Ctors[0].Labels {
			if !seen[i] {
				fail(pos, "field %s is missing", n)
			}
		}
	}
	return
}

func freshCon(d *TypeDef) *T {
	t := con(d)
	for range d.Params {
		t.Args = append(t.Args, fresh())
	}
	return t
}

func (c *checker) recordForm(sc *Scope, s, h *S) (*Node, *T) {
	d := c.recordDef(h)
	t := freshCon(d)
	idx, xs, ts := fields(s.L[:len(s.L)-1], t, s.Pos, true)
	n := &Node{Op: OCon, Ctor: d.Ctors[0], Idx: idx}
	for i, x := range xs {
		k, _ := c.check(sc, x, ts[i])
		n.Kids = append(n.Kids, k)
	}
	return n, t
}

func (c *checker) updateForm(sc *Scope, s *S) (*Node, *T) {
	if len(s.L) < 4 {
		fail(s.Pos, "write [record field: value ... update]")
	}
	r, t := c.infer(sc, s.L[0], nil)
	c.settle()
	t = prune(t)
	if t.K != KCon || !t.Def.Record {
		fail(s.L[0].Pos, "update needs a record, not %s", t)
	}
	idx, xs, ts := fields(s.L[1:len(s.L)-1], t, s.Pos, false)
	n := &Node{Op: OUpdate, Idx: idx, Kids: []*Node{r}}
	for i, x := range xs {
		k, _ := c.check(sc, x, ts[i])
		n.Kids = append(n.Kids, k)
	}
	return n, t
}

// ---- quotations ----

type QKind int

const (
	QAtom QKind = iota
	QList
	QHole
	QSplice
)

type Quote struct {
	K    QKind
	Atom *S
	Kids []*Quote
	Node *Node  // hole in an expression
	Lift string // conversion applied to the hole
	Var  *Var   // hole in a pattern; nil for _
}

func (c *checker) quoteForm(sc *Scope, s *S) (*Node, *T) {
	if c.inQuote {
		fail(s.Pos, "quotations do not nest; give the inner one a name")
	}
	if len(s.L) != 2 {
		fail(s.Pos, "quote takes exactly one node")
	}
	c.inQuote = true
	q := c.template(s.L[1], false, func(x *S, q *Quote) {
		if q.K == QSplice {
			q.Node, _ = c.check(sc, x, con(listDef, tExpr))
			return
		}
		n, t := c.infer(sc, x, nil)
		c.settle()
		q.Node = n
		t = prune(t)
		if t.K == KCon {
			switch t.Def {
			case tExpr.Def:
				return
			case tInt.Def:
				q.Lift = "due_elift_int"
				return
			case tFloat.Def:
				q.Lift = "due_elift_float"
				return
			case tString.Def:
				q.Lift = "due_elift_string"
				return
			case tBool.Def:
				q.Lift = "due_elift_bool"
				return
			case tUnit.Def:
				q.Lift = "due_elift_unit"
				return
			}
		}
		fail(x.Pos, "a value of type %s cannot be inserted in code", t)
	})
	c.inQuote = false
	return &Node{Op: OQuote, Q: q}, tExpr
}

func (c *checker) template(s *S, inList bool, hole func(*S, *Quote)) *Quote {
	if s.K != SList {
		if s.is("quote") || s.is("unquote") || s.is("splice") {
			fail(s.Pos, "%s may not appear as data in a quotation", s.Text)
		}
		return &Quote{K: QAtom, Atom: s}
	}
	if s.L[0].is("quote") {
		fail(s.Pos, "quotations do not nest; give the inner one a name")
	}
	h := s.L[len(s.L)-1]
	if h.is("unquote") || h.is("splice") {
		if len(s.L) != 2 {
			fail(s.Pos, "%s takes exactly one expression", h.Text)
		}
		q := &Quote{K: QHole}
		if h.is("splice") {
			q.K = QSplice
			if !inList {
				fail(s.Pos, "splice must be inside a list")
			}
		}
		hole(s.L[0], q)
		return q
	}
	q := &Quote{K: QList}
	for _, x := range s.L {
		q.Kids = append(q.Kids, c.template(x, true, hole))
	}
	return q
}

func sortedErrs(e []*CompileError) {
	sort.SliceStable(e, func(i, j int) bool { return e[i].Pos.Line < e[j].Pos.Line })
}
