package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("jcanon", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "write canonical JSON to a file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: jcanon [--out file] input.json")
		return 2
	}

	inPath := fs.Arg(0)
	var data []byte
	var err error
	if inPath == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(inPath)
	}
	if err != nil {
		fmt.Fprintf(stderr, "read: %v\n", err)
		return 1
	}

	canon, err := Canonicalize(data)
	if err != nil {
		fmt.Fprintf(stderr, "canonicalize: %v\n", err)
		return 1
	}
	canon = append(canon, '\n')

	if *out == "" {
		_, err = stdout.Write(canon)
	} else {
		err = os.WriteFile(*out, canon, 0o644)
	}
	if err != nil {
		fmt.Fprintf(stderr, "write: %v\n", err)
		return 1
	}
	return 0
}
