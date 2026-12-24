package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Pos struct {
	File      string
	Line, Col int
}

type CompileError struct {
	Pos Pos
	Msg string
}

func (e *CompileError) Error() string {
	if e.Pos.Line == 0 {
		return fmt.Sprintf("%s: %s", e.Pos.File, e.Msg)
	}
	return fmt.Sprintf("%s:%d:%d: %s", e.Pos.File, e.Pos.Line, e.Pos.Col, e.Msg)
}

func fail(p Pos, format string, a ...any) {
	panic(&CompileError{p, fmt.Sprintf(format, a...)})
}

type SKind int

const (
	SList SKind = iota
	SInt
	SFloat
	SStr
	SSym
)

// S is a source tree node.
type S struct {
	K    SKind
	Pos  Pos
	L    []*S
	Text string
	I    int64
	F    float64
}

func (s *S) is(name string) bool { return s.K == SSym && s.Text == name }

func (s *S) String() string {
	switch s.K {
	case SList:
		parts := make([]string, len(s.L))
		for i, x := range s.L {
			parts[i] = x.String()
		}
		return "[" + strings.Join(parts, " ") + "]"
	case SInt:
		return strconv.FormatInt(s.I, 10)
	case SFloat:
		return strconv.FormatFloat(s.F, 'e', -1, 64)
	case SStr:
		return strconv.Quote(s.Text)
	}
	return s.Text
}

type reader struct {
	src       string
	i         int
	file      string
	line, col int
}

func (r *reader) pos() Pos { return Pos{r.file, r.line, r.col} }

func (r *reader) next() byte {
	b := r.src[r.i]
	r.i++
	if b == '\n' {
		r.line++
		r.col = 1
	} else if b < 0x80 || b >= 0xC0 {
		r.col++
	}
	return b
}

func (r *reader) skip() {
	for r.i < len(r.src) {
		switch r.src[r.i] {
		case ' ', '\t', '\r', '\n':
			r.next()
		case ';':
			for r.i < len(r.src) && r.src[r.i] != '\n' {
				r.next()
			}
		default:
			return
		}
	}
}

func parseSource(file, src string) []*S {
	if !utf8.ValidString(src) {
		fail(Pos{File: file}, "source is not valid UTF-8")
	}
	src = strings.TrimPrefix(src, "\ufeff")
	r := &reader{src: src, file: file, line: 1, col: 1}
	var out []*S
	for {
		r.skip()
		if r.i >= len(r.src) {
			return out
		}
		out = append(out, r.read())
	}
}

var (
	intRE   = regexp.MustCompile(`^-?[0-9]+$`)
	floatRE = regexp.MustCompile(`^-?[0-9]+\.[0-9]+([eE][+-]?[0-9]+)?$`)
	numRE   = regexp.MustCompile(`^-?[0-9]`)
)

func (r *reader) read() *S {
	p := r.pos()
	switch r.src[r.i] {
	case '[':
		r.next()
		s := &S{K: SList, Pos: p}
		for {
			r.skip()
			if r.i >= len(r.src) {
				fail(p, "this [ is never closed")
			}
			if r.src[r.i] == ']' {
				r.next()
				if len(s.L) == 0 {
					fail(p, "[] is not permitted; use nil or dict-empty")
				}
				return s
			}
			s.L = append(s.L, r.read())
		}
	case ']':
		fail(p, "unexpected ]")
	case '"':
		return r.str(p)
	}
	start := r.i
	for r.i < len(r.src) && !strings.ContainsRune(" \t\r\n[]\";", rune(r.src[r.i])) {
		if b := r.src[r.i]; b < 0x20 || b >= 0x7F {
			r.badChar()
		}
		r.next()
	}
	t := r.src[start:r.i]
	switch {
	case intRE.MatchString(t):
		n, err := strconv.ParseInt(t, 10, 64)
		if err != nil {
			fail(p, "integer literal %s does not fit in 64 bits", t)
		}
		return &S{K: SInt, Pos: p, I: n}
	case floatRE.MatchString(t):
		f, _ := strconv.ParseFloat(t, 64)
		if math.IsInf(f, 0) {
			fail(p, "floating-point literal %s is out of range", t)
		}
		return &S{K: SFloat, Pos: p, F: f}
	case numRE.MatchString(t):
		fail(p, "malformed number %s", t)
	}
	if !wordOK(t) {
		fail(p, "%s is not a valid word; is a space missing?", t)
	}
	return &S{K: SSym, Pos: p, Text: t}
}

func (r *reader) str(p Pos) *S {
	r.next()
	var b strings.Builder
	for {
		if r.i >= len(r.src) {
			fail(p, "this string is never closed")
		}
		c := r.next()
		if c == '"' {
			return &S{K: SStr, Pos: p, Text: b.String()}
		}
	    if c == '\n' { // 与spec不同，这里擅自防开了
	    	fail(p, "a string may not contain a newline; write \\n")
	    }
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		if r.i >= len(r.src) {
			fail(p, "this string is never closed")
		}
		switch e := r.next(); e {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		// case 'r': // spec中没有，这里暂且擅自加上了
		//	b.WriteByte('\r')
		case '"', '\\':
			b.WriteByte(e)
		default:
			fail(p, "unknown escape \\%c in string", e)
		}
	}
}

const (
	nameP = `[a-z][A-Za-z0-9\->=?]*`
	opP   = `[-+*/%=<>!.]*[-+*/%=<>.]`
)

var (
	nameRE = regexp.MustCompile(`^` + nameP + `$`)
	wordRE = regexp.MustCompile(`^(?:_|~>|` + nameP + `!?|` + opP + `|[A-Z][A-Za-z0-9]*|` +
		nameP + `:(?:` + nameP + `!?|` + opP + `|[A-Z][A-Za-z0-9]+)|` +
		nameP + `!?:|:` + nameP + `)$`)
)

var asciiFor = map[rune]string{
	'［': "[", '］': "]", '【': "[", '】': "]", '；': ";", '：': ":",
	'＂': `"`, '“': `"`, '”': `"`, '\u3000': " ", '\u00a0': " ",
}

func notName(n string) bool {
	return reserved[n] || n == "true" || n == "false" || n == "unit"
}

// isName reports whether n is an ordinary name, not an operator.
func isName(n string) bool { return nameRE.MatchString(n) && !notName(n) }

func wordOK(t string) bool {
	if !wordRE.MatchString(t) {
		return false
	}
	if strings.ContainsAny(t, ":!") {
		for _, part := range strings.Split(t, ":") {
			if notName(strings.TrimSuffix(part, "!")) {
				return false
			}
		}
	}
	return true
}

func (r *reader) badChar() {
	c, _ := utf8.DecodeRuneInString(r.src[r.i:])
	if a := asciiFor[c]; a != "" {
		fail(r.pos(), "character %q is not permitted here; use the ASCII %q", c, a)
	}
	fail(r.pos(), "character %U is not permitted outside strings and comments", c)
}

