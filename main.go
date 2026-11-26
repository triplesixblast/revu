package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/triplesixblast/revu/internal/diff"
	"github.com/triplesixblast/revu/internal/git"
	"github.com/triplesixblast/revu/internal/ui"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	var paths []string
	if i := slices.Index(args, "--"); i >= 0 {
		args, paths = args[:i], args[i+1:]
	}

	fs := flag.NewFlagSet("revu", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, "Usage: revu [flags] [<commit> | <from>..<to> | <from> <to>] [-- <path>...]\n")
		fmt.Fprint(stderr, "       git diff | revu\n\nFlags:\n")
		fs.PrintDefaults()
	}

	showVersion := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintf(stdout, "revu %s\n", version)
		return 0
	}

	files, title, err := load(context.Background(), fs.Args(), paths, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "revu: %v\n", err)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(stdout, "No changes.")
		return 0
	}
	if err := ui.Run(files, title); err != nil {
		fmt.Fprintf(stderr, "revu: %v\n", err)
		return 1
	}
	return 0
}

func load(ctx context.Context, revs, paths []string, stdin *os.File) ([]*diff.File, string, error) {
	if len(revs) == 0 && len(paths) == 0 && isRedirected(stdin) {
		files, err := diff.Parse(stdin)
		return files, "stdin", err
	}
	repo, err := git.Open(ctx, ".")
	if err != nil {
		return nil, "", err
	}
	files, err := repo.Diff(ctx, revs, paths)
	title := "working tree"
	if len(revs) > 0 {
		title = strings.Join(revs, " ")
	}
	return files, title, err
}

func isRedirected(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice == 0
}
