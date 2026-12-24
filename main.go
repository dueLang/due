package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const usage = `Due 1.0 compiler

usage: due <command> [flags] [file.due]

commands:
  check    parse and type-check (several files allowed)
  build    compile to an executable
  run      compile and run
  emit-c   write the generated C11 source
  version  print the version

The default file is main.due. Use "due <command> -h" for flags.
`

type options struct {
	out, cc, cflags, opt string
	show, work, debug    bool
}

func main() { os.Exit(realMain(os.Args[1:])) }

func realMain(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	cmd := args[0]
	switch cmd {
	case "help", "-h", "--help":
		fmt.Print(usage)
		return 0
	case "version":
		fmt.Println("due version 1.0", runtime.GOOS+"/"+runtime.GOARCH)
		return 0
	case "check", "build", "run", "emit-c":
	default:
		fmt.Fprintf(os.Stderr, "due: unknown command %q\n\n%s", cmd, usage)
		return 2
	}

	var o options
	fs := flag.NewFlagSet("due "+cmd, flag.ContinueOnError)
	if cmd == "build" || cmd == "emit-c" {
		fs.StringVar(&o.out, "o", "", "output file")
	}
	if cmd == "build" || cmd == "run" {
		fs.StringVar(&o.cc, "cc", "", "C compiler (default $CC, gcc, clang, cc)")
		fs.StringVar(&o.cflags, "cflags", "", "extra C compiler flags, separated by spaces")
		fs.StringVar(&o.opt, "O", "2", "C optimization level")
		fs.BoolVar(&o.show, "x", false, "print the C compiler command")
		fs.BoolVar(&o.work, "work", false, "keep the work directory and print its name")
		fs.BoolVar(&o.debug, "debug", false, "enable sanitizers and the leak check")
	}
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	files := fs.Args()
	if len(files) == 0 {
		files = []string{"main.due"}
	}
	if cmd == "check" {
		code := 0
		for _, f := range files {
			if _, ok := compile(f, false); !ok {
				code = 1
			}
		}
		return code
	}
	if len(files) != 1 {
		fmt.Fprintf(os.Stderr, "due %s: exactly one file expected\n", cmd)
		return 2
	}
	p, ok := compile(files[0], true)
	if !ok {
		return 1
	}
	src := generate(p)
	base := strings.TrimSuffix(filepath.Base(files[0]), ".due")

	if cmd == "emit-c" {
		if o.out == "" || o.out == "-" {
			fmt.Print(src)
			return 0
		}
		if err := os.WriteFile(o.out, []byte(src), 0o644); err != nil {
			return report(err)
		}
		return 0
	}

	dir, err := os.MkdirTemp("", "due-build-")
	if err != nil {
		return report(err)
	}
	if o.work {
		fmt.Fprintln(os.Stderr, "WORK="+dir)
	} else {
		defer os.RemoveAll(dir)
	}
	cfile := filepath.Join(dir, "main.c")
	if err := os.WriteFile(cfile, []byte(src), 0o644); err != nil {
		return report(err)
	}
	exe := o.out
	if cmd == "run" {
		exe = filepath.Join(dir, "a.exe")
	} else if exe == "" {
		exe = base
		if runtime.GOOS == "windows" {
			exe += ".exe"
		} else if exe == files[0] {
			exe += ".out" // never overwrite the source
		}
	}
	if err := compileC(o, cfile, exe); err != nil {
		return report(err)
	}
	if cmd == "build" {
		return 0
	}
	c := exec.Command(exe)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() > 0 {
			return ee.ExitCode()
		}
		return report(err)
	}
	return 0
}

func report(err error) int {
	fmt.Fprintln(os.Stderr, "due:", err)
	return 1
}

func compile(file string, needMain bool) (*Program, bool) {
	p := loadProgram(file, needMain)
	for _, w := range p.Warns {
		fmt.Fprintln(os.Stderr, (&CompileError{w.Pos, "warning: " + w.Msg}).Error())
	}
	for _, e := range p.Errs {
		fmt.Fprintln(os.Stderr, e.Error())
	}
	return p, len(p.Errs) == 0
}

func compileC(o options, src, out string) error {
	cc := o.cc
	if cc == "" {
		cc = os.Getenv("CC")
	}
	if cc == "" {
		for _, n := range []string{"gcc", "clang", "cc"} {
			if _, err := exec.LookPath(n); err == nil {
				cc = n
				break
			}
		}
	}
	if cc == "" {
		return errors.New("no C compiler found; use -cc or set CC")
	}
	args := []string{"-std=c11", "-O" + o.opt}
	if o.debug {
		args = append(args, "-g", "-fsanitize=address,undefined", "-DDUE_CHECK_LEAKS")
	}
	args = append(args, strings.Fields(o.cflags)...)
	args = append(args, "-ffp-contract=off", "-o", out, src)
	if o.show {
		fmt.Fprintln(os.Stderr, cc, strings.Join(args, " "))
	}
	c := exec.Command(cc, args...)
	c.Stdout, c.Stderr = os.Stderr, os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("C compiler failed: %w", err)
	}
	return nil
}

