package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, src string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "main.due")
	if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestRun(t *testing.T) {
	cases := []struct{ name, src, in, want string }{
		{"hello", `[def main! [fn [=> Unit] ["hello\n" print!]]]`, "", "hello\n"},
		{"mutual", `
[def even? [fn [n: Int -> Bool] [n [0 ~> true] [_ ~> [n 1 - odd?]] match]]]
[def odd? [fn [n: Int -> Bool] [n [0 ~> false] [_ ~> [n 1 - even?]] match]]]
[def main! [fn [=> Unit]
 [[1000000 even?] [true ~> ["even" print!]] [false ~> ["odd" print!]] match]]]`, "", "even"},
		{"local loop, long list", `
[def build [fn [n: Int -> [Int List]]
 [def go [fn [i: Int acc: [Int List] -> [Int List]]
  [i [0 ~> acc] [_ ~> [[i 1 -] [i acc cons] go]] match]]]
 [n nil go]]]
[def main! [fn [=> Unit]
 [1000000 build [fn [x: Int -> Int] [x 2 *]] map 0 [fn +] fold int->string print!]]]`, "", "1000001000000"},
		{"count", `
[import opt "std/option"]
[def add-one [fn [counts: [String Int Dict] text: String -> [String Int Dict]]
 [def old [[counts text dict-get] 0 opt:with-default]]
 [counts text [old 1 +] dict-put]]]
[def read-counts! [fn [counts: [String Int Dict] => [String Int Dict]]
 [[read-line!] [none ~> counts]
  [[line some] ~> [[counts line add-one] read-counts!]] match]]]
[def print-entry! [fn [entry: [String Int Pair] => Unit]
 [entry :first ": " str-concat entry :second int->string str-concat "\n" str-concat print!]]]
[def main! [fn [=> Unit]
 [dict-empty read-counts! dict->list [fn print-entry!] each!]]]`,
			"pear\napple\npear\n", "apple: 1\npear: 2\n"},
		{"code", `
[def modernize [fn [code: Expr -> Expr]
 [code [[quote [[args splice] old-name]] ~> [quote [[args splice] new-name]]]
  [_ ~> code] match]]]
[def main! [fn [=> Unit]
 [[quote [1.50 "a" old-name]] modernize expr->string print!]]]`, "", `[1.5 "a" new-name]`},
		{"floats", `
[def main! [fn [=> Unit]
 [[0.1 0.2 +. 100.0 0.000001 1.0e16 list4] [fn show!] each!]]]
[def list4 [fn [a: Float b: Float c: Float d: Float -> [Float List]] [a b c d list]]]
[def show! [fn [x: Float => Unit] [x float->string " " str-concat print!]]]`,
			"", "0.30000000000000004 100.0 1.0e-6 1.0e+16 "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := write(t, c.src)
			exe := filepath.Join(filepath.Dir(f), "prog.exe")
			if realMain([]string{"build", "-cflags", "-DDUE_CHECK_LEAKS", "-o", exe, f}) != 0 {
				t.Fatal("build failed")
			}
			cmd := exec.Command(exe)
			cmd.Stdin = strings.NewReader(c.in)
			cmd.Stderr = os.Stderr
			out, err := cmd.Output()
			if err != nil || string(out) != c.want {
				t.Fatalf("got %q, %v; want %q", out, err, c.want)
			}
		})
	}
}

func TestRejected(t *testing.T) {
	for _, src := range []string{
		`[def a [2 +]]`,
		`[def a [1 2.0 +]]`,
		`[def a [5]]`,
		`[def a [b 1 +]] [def b [a 1 +]]`,
		`[def n 1] [def f [fn [n: Int -> Int] n]]`,
		`[def d dict-empty]`,
		`[def get-x [fn :x]]`,
		`[def f [fn [s: String -> Unit] [s print!]]]`,
		`[def f [fn [b: Bool -> Int] [b [true ~> 1] match]]]`,
		`[def f [fn [b: Bool -> Int] [b [true ~> 1] [false ~> 0] [_ ~> 2] match]]]`,
		`[def double [fn [n: Int -> Int] [n 2 *]]] [def g double]`,
	} {
		if p := loadProgram(write(t, src), false); len(p.Errs) == 0 {
			t.Errorf("accepted: %s", src)
		}
	}
}
