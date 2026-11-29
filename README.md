# revu

[Русский](README.ru.md)

Review local Git diffs in your terminal. Browse changed files, expand context
around a hunk, and leave line notes you can copy into an agent's chat.

## Installation

Clone the repository and run the installer.

```sh
git clone https://github.com/triplesixblast/revu.git
cd revu
./install.sh
```

The installer builds the current checkout using a Go version that meets
`go.mod`. On Linux and macOS (x86-64 and ARM64), it can download and verify an
official Go archive with `curl`, `tar`, and either `sha256sum` or `shasum`.
The toolchain is cached under `${XDG_CACHE_HOME:-$HOME/.cache}/revu/toolchains`.
The first installation may need internet access to fetch Go and dependencies.
The script runs as the current user and installs to `~/.local/bin/revu` by default.

If the default installation directory is missing from `PATH`, add it to your
shell configuration or run this in the current shell.

```sh
export PATH="$HOME/.local/bin:$PATH"
revu --version
```

Run `./install.sh` again after updating the checkout. Use `REVU_INSTALL_DIR`
to choose a different destination.

```sh
REVU_INSTALL_DIR="$HOME/bin" ./install.sh
```

## Opening a diff

Run `revu` from the Git repository you want to review. A run with no revisions
shows both staged and unstaged changes to tracked files against `HEAD`. Use
`--` before one or more paths to narrow the review.

```sh
revu                     # working tree changes
revu HEAD                # changes introduced by the latest commit
revu HEAD~3              # changes introduced by a specific earlier commit
revu main..feature       # compare the trees at the two branch tips
revu main...feature      # compare the merge base with feature
revu HEAD -- README.md   # limit a commit diff to one file
revu -- internal/        # limit working tree changes to a directory
```

You can also pipe a Git patch into `revu`. This example opens only the staged
changes.

```sh
git diff --cached --no-color --no-ext-diff | revu
```

## Reviewing changes

Press `s` to switch between unified and split views. Split view puts deletions
on the left and additions on the right. Shared context spans both columns, with
line numbers for both versions. A diff pane at least 160 columns wide starts in
split view. The interface adapts to light and dark terminal backgrounds.

When reviewing multiple files on a wide terminal, the file tree shows changed
paths and line counts. Click a file to jump to it, or use `Tab` to move focus
between the tree and the diff.

| Key | Action |
| --- | --- |
| `j` / `k` or `↓` / `↑` | Scroll the diff or move through the file tree |
| `PgDn` / `PgUp` | Scroll one page down or up |
| `h` / `l` or `←` / `→` | Scroll horizontally in unified view |
| `]` / `[` | Next file / start of the current file, then the previous file |
| `n` / `Shift+N` | Go to the next or previous hunk |
| `e` / `Shift+E` | Expand up to 20 context lines above or below the hunk |
| `v` | Toggle the current file's Viewed mark |
| `?` | Open keyboard help. Press `?` or `Esc` to return |
| `q` | Quit from the diff |

Context expansion is available when `revu` reads a diff from the repository.
Marking a file as Viewed collapses it and moves to the next unreviewed file
when one follows it. Marks are saved in the repository's Git directory,
usually at `.git/revu/viewed`, and apply to that particular version of the diff.

### Finding text and files

- Press `/`, type a query, then press `Enter`. The search looks through added
  and deleted lines. Use `f` for the next match and `Shift+F` for the previous
  one. `Esc` clears the search.
- Press `Ctrl+P` to filter changed files by any part of their path. Pick a file
  with the arrow keys and press `Enter` to jump to it.

### Copying a hunk

Press `y` to copy the current hunk as a unified diff, including both file paths
and the line ranges. Clipboard copying uses OSC 52, which must be enabled in
your terminal.

### Line notes

1. Press `c` in the current hunk. Pick a line with the arrow keys and press
   `Enter` to write a note. Press `Enter` again to save or `Esc` to cancel.
2. Press `Shift+C` to list your notes. Select one and press `Enter` to jump to
   its line, marked with `>`. Press `Esc` to clear the marker, or press `c` and
   then `Enter` to edit the note. Clear the text and save to remove it.
3. Press `Shift+Y` to copy all notes as Markdown. The export groups notes by
   hunk and includes file paths, old and new line numbers, and the relevant
   diff. Paste it into an agent's chat or a document.

In the line picker, `*` marks lines that have notes. Notes last until you exit
`revu`. Copy them before quitting if you want to keep them.

## Development

With the Go toolchain on `PATH`, build and test from the checkout.

```sh
go build .
go test ./...
```
