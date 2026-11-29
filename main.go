package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/triplesixblast/revu/internal/diff"
	"github.com/triplesixblast/revu/internal/git"
	"github.com/triplesixblast/revu/internal/ui"
	"github.com/triplesixblast/revu/internal/viewed"
)

var version = "dev"

type review struct {
	files       []*diff.File
	title       string
	repo        *git.Repo
	loadContext func(*diff.File) (diff.FileContent, error)
}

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
		fmt.Fprint(stderr, "Usage: revu [flags] [<commit> | <from>..<to> | <from>...<to> | <from> <to>] [-- <path>...]\n")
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

	ctx := context.Background()
	input, err := load(ctx, fs.Args(), paths, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "revu: %v\n", err)
		return 1
	}
	if len(input.files) == 0 {
		fmt.Fprintln(stdout, "No changes.")
		return 0
	}
	store, err := openStore(ctx, input.repo)
	if err != nil {
		fmt.Fprintf(stderr, "revu: viewed marks will not be saved: %v\n", err)
	}
	if err := ui.RunWithContext(input.files, input.title, store, input.loadContext); err != nil {
		fmt.Fprintf(stderr, "revu: %v\n", err)
		return 1
	}
	return 0
}

func load(ctx context.Context, revs, paths []string, stdin *os.File) (review, error) {
	if len(revs) == 0 && len(paths) == 0 && isRedirected(stdin) {
		files, err := diff.Parse(stdin)
		repo, _ := git.Open(ctx, ".")
		return review{files: files, title: "stdin", repo: repo}, err
	}
	repo, err := git.Open(ctx, ".")
	if err != nil {
		return review{}, err
	}
	comparison, err := repo.Compare(ctx, revs)
	if err != nil {
		return review{}, err
	}
	files, err := comparison.Diff(ctx, paths)
	if err != nil {
		return review{}, err
	}
	title := "working tree"
	if len(revs) > 0 {
		title = strings.Join(revs, " ")
	}
	return review{
		files: files,
		title: title,
		repo:  repo,
		loadContext: func(f *diff.File) (diff.FileContent, error) {
			return comparison.FileContent(ctx, f)
		},
	}, nil
}

func openStore(ctx context.Context, repo *git.Repo) (*viewed.Store, error) {
	if repo == nil {
		return nil, nil
	}
	dir, err := repo.GitDir(ctx)
	if err != nil {
		return nil, err
	}
	return viewed.Open(filepath.Join(dir, "revu", "viewed"))
}

func isRedirected(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice == 0
}
