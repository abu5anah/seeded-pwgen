package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "pwgen:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	length := fs.Int("length", 20, "password length (1-256)")
	seed := fs.Int64("seed", 0, "deterministic seed")
	charset := fs.String("charset", DefaultCharset, "characters to draw from")
	count := fs.Int("count", 1, "number of passwords (1-1000)")
	serve := fs.String("serve", "", "HTTP listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *serve != "" {
		return serveHTTP(*serve)
	}
	passwords, err := GenerateMany(*count, *length, *charset, *seed)
	if err != nil {
		return err
	}
	for _, p := range passwords {
		fmt.Fprintln(out, p)
	}
	return nil
}
