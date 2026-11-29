# revu

Review git diffs in your terminal the way you review pull requests on GitHub.

> Work in progress.

## Install

```sh
go install github.com/triplesixblast/revu@latest
```

## Usage

```sh
revu                 # working tree changes
revu HEAD~3          # a single commit
revu main..feature   # a range
```

### Search

- `/` searches added and deleted lines. Press Enter to jump to the first match,
  then use `f` for the next match and `Shift+F` for the previous match.
  `Esc` clears the search.
- `Ctrl+P` filters changed files by any part of the path. Use the arrow keys
  to select a file and press Enter to jump to it.
