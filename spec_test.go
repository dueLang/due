package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runDue(t *testing.T, src, in string) (string, string, error) {
	t.Helper()
	f := write(t, src)
	exe := filepath.Join(filepath.Dir(f), "prog.exe")
	if realMain([]string{"build", "-cflags", "-DDUE_CHECK_LEAKS", "-o", exe, f}) != 0 {
		t.Fatal("build failed")
	}
	var out, errs strings.Builder
	c := exec.Command(exe)
	c.Stdin, c.Stdout, c.Stderr = strings.NewReader(in), &out, &errs
	err := c.Run()
	return out.String(), errs.String(), err
}

func TestSpecOutput(t *testing.T) {
	for _, c := range [][2]string{
		{`[def line! [fn [s: String => Unit] [s print!] ["\n" print!]]]
[def main! [fn [=> Unit]
 [-7 2 / int->string line!]
 [-7 2 % int->string line!]
 [-9223372036854775808 -1 % int->string line!]
 [0.00001 float->string line!]
 [0.000001 float->string line!]
 [5.0e-324 float->string line!]
 [-0.0 float->string line!]
 [[quote 001] expr->string line!]
 [[quote [f  1.00]] expr->string line!]]]`,
			"-3\n-1\n0\n0.00001\n1.0e-6\n5.0e-324\n-0.0\n1\n[f 1.0]\n"},
		{`[def run! [fn [=> Unit] ["ok" print!]]] [def main! [fn run!]]`, "ok"},
		{`[def identity [fn [x: A -> A] x]]
[def double [fn [n: Int -> Int] [n 2 *]]]
[def output! [[fn print!] identity]]
[def same [[fn double] identity]]
[def main! [fn [=> Unit] [21 same int->string output!]]]`, "42"},
	} {
		out, errs, err := runDue(t, c[0], "")
		if err != nil || out != c[1] {
			t.Errorf("got %q, %q, %v; want %q", out, errs, err, c[1])
		}
	}
}

func TestTraps(t *testing.T) {
	const m = ` [def main! [fn [=> Unit] ["hi" print!]]]`
	for _, c := range []struct{ src, in, out, cause string }{
		{`[def a [1 0 /]]` + m, "", "", "division-by-zero"},
		{`[def a [c 1 +]] [def b [1 0 /]] [def c [9223372036854775807 1 +]]` + m,
			"", "", "division-by-zero"},
		{`[def a [9223372036854775807 int->float float->int]]` + m, "", "", "float-conversion"},
		{`[def a [quote [[1.0 0.0 /.] unquote]]]` + m, "", "", "non-finite-literal"},
		{`[def a [quote [[nil splice]]]]` + m, "", "", "empty-splice"},
		{`[def main! [fn [=> Unit] ["hi" print!] [1 0 / int->string print!]]]`,
			"", "hi", "division-by-zero"},
		{`[def main! [fn [=> Unit] [[read-line!] [_ ~> unit] match]]]`,
			"\xff\n", "", "io-failure"},
		{`[def f [fn [n: Int -> Int] [n [n 1 + f] +]]]
[def main! [fn [=> Unit] [0 f int->string print!]]]`, "", "", "resource-exhaustion"},
	} {
		out, errs, err := runDue(t, c.src, c.in)
		if err == nil || out != c.out || !strings.Contains(errs, c.cause) {
			t.Errorf("%s\ngot %q, %q, %v; want %q, %s", c.src, out, errs, err, c.out, c.cause)
		}
	}
}

func TestSpecAccepted(t *testing.T) {
	for _, src := range []string{
		`[def e nil]`,
		`[def p [quote q]] [def q [quote p]]`,
		`[def a 1] [def b 2] [export [a]] [export [b]]`,
		`[def f [fn [-> Int] [1 2 +] 3]]`,
		`[def ignore [fn [n: Int -> Unit] unit]]
		 [def f! [fn [xs: [Int List] => Unit] [xs [fn ignore] each!]]]`,
		`[def f [fn [e: Expr -> Int]
		  [e [[quote a] ~> 1] [[quote a] ~> 2] [_ ~> 3] match]]]`,
		`[type Point [x: Float y: Float]]
		 [def xs [fn [ps: [Point List] -> [Float List]] [ps [fn :x] map]]]`,
	} {
		if p := loadProgram(write(t, src), false); len(p.Errs) > 0 {
			t.Errorf("rejected: %s\n%v", src, p.Errs[0])
		}
	}
}

func TestSpecRejected(t *testing.T) {
	for _, src := range []string{
		``, `[def x --5]`, `[def x 1abc]`, `[def x "a\r"]`, "[def x \"a\nb\"]",
		`[def match! 1]`, `[def x　1]`,
		`[type Color [red blue]] [export [red]]`,
		`[def a [quote [b unquote]]] [def b [quote [a unquote]]]`,
		`[def f [fn g]] [def g [fn f]]`,
		`[def a [quote [x unquote y]]]`,
		`[def g [fn [s: String -> Unit] unit]] [def xs [[fn print!] [fn g] list]]`,
		`[import opt "std/option"] [def ignore [fn [n: Int -> Unit] unit]]
		 [def f [fn [o: [[Int => Unit] Option] -> Int]
		  [[o [fn ignore] opt:with-default] [_ ~> 1] match]]]`,
		`[def f [fn [e: Expr -> Int] [e [[quote [a unquote]] ~> 1] match]]]`,
		`[def f [fn [o: [Int Option] -> Int] [o [_ ~> 1] [none ~> 2] match]]]`,
	} {
		if p := loadProgram(write(t, src), false); len(p.Errs) == 0 {
			t.Errorf("accepted: %s", src)
		}
	}
}
