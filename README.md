# revu

Review local Git diffs in your terminal.

> Work in progress.

## Install

From a checkout of this repository, run the installer.

```sh
./install.sh
```

The script uses a Go installation that meets `go.mod`. If needed, it downloads
and verifies Go on Linux and macOS (x86-64 and ARM64) with `curl`, `tar`, and
`sha256sum` or `shasum`. The downloaded toolchain is cached under
`${XDG_CACHE_HOME:-$HOME/.cache}/revu/toolchains`. Installation runs as the
current user.

The script builds the current checkout into `~/.local/bin/revu`. Run it again
after updating the checkout to reinstall. Set `REVU_INSTALL_DIR` to choose a
different destination. If needed, add the default directory to your `PATH`.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

## Usage

```sh
revu                 # working tree changes
revu HEAD~3          # a single commit
revu main..feature   # a range
```

Press `?` to open keyboard shortcuts. Scroll with the arrow keys or `Page Up`
and `Page Down`, then press `?` or `Esc` to return to the diff.

Press `s` to switch between unified and split view. Split view shows shared
context once across the full width and puts deleted and added lines side by side.

### Search

- `/` searches added and deleted lines. Press Enter to jump to the first match,
  then use `f` for the next match and `Shift+F` for the previous match.
  `Esc` clears the search.
- `Ctrl+P` filters changed files by any part of the path. Use the arrow keys
  to select a file and press Enter to jump to it.

### Copy a hunk

Use `n` and `N` to move between hunks, then press `y` to copy the current hunk
with its file paths and line ranges. Paste it into your agent's chat or any text
field. Clipboard access requires a terminal with OSC 52 enabled.

### Line notes

Press `c` in the current hunk, select a line with the arrow keys, and press
`Enter` to write a note. Press `Enter` again to save, or `Esc` to cancel.
Lines with notes have a `*` in the picker. To edit a note, select its line again.
Clear its text and save to remove it. Notes last until you exit `revu`.

Press `Shift+C` to list notes. Select one with the arrow keys and press `Enter`
to jump to its line, marked with `>`. Press `c` to edit the selected note or
`Esc` to clear the marker.

Press `Shift+Y` to copy all notes as Markdown. Notes are grouped by hunk with
their old and new line numbers and the relevant diff, ready to paste into an
agent's chat.
