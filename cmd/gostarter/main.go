package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	gostarter "github.com/de2z/go-starter"
	"github.com/de2z/go-starter/cmd/internal/generator"
)

const usage = "usage: gostarter new -module <path> [-template gin|chi] <name>"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) < 1 || args[0] != "new" {
		_, _ = fmt.Fprintln(stderr, usage)
		return errors.New("expected command: new")
	}

	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	flags.SetOutput(stderr)

	module := flags.String("module", "", "Go module path e.g github.com/you/shop (required)")
	tmpl := flags.String("template", "gin", "template to use: gin or chi")

	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, usage)
		return errors.New("expected exactly one project name")
	}

	target := flags.Arg(0)

	opts := generator.Options{
		Name:     filepath.Base(target),
		Module:   *module,
		Template: *tmpl,
		Dir:      target,
	}

	if err := generator.Generate(gostarter.Files, opts); err != nil {
		return err
	}

	_, err := fmt.Fprintf(stdout, "created %s (%s) in %s\n\nnext steps:\n  cd %s\n  cp .env.example .env\n  make db-up && make migrate-up\n  make run\n", opts.Name, opts.Template, opts.Dir, opts.Dir)

	return err
}
