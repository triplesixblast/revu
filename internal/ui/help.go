package ui

import (
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

const shortcuts = `Keyboard shortcuts

Navigation
  ↑ / k, ↓ / j                 Move up / down
  ← / h, → / l                 Scroll unified diff left / right
  PgUp / b, PgDn / Space       Scroll a page up / down
  u / Ctrl+U, d / Ctrl+D       Scroll half a page up / down
  g / Home, Shift+G / End      Go to the start / end
  [, ]                         Previous / next file
  n, Shift+N                   Next / previous hunk
  Tab                          Switch focus between file tree and diff
  Enter / l / →                Return from the file tree to the diff
  Mouse wheel                  Scroll the diff or help
  Click a file                 Jump to the file

Diff review
  s                            Switch between unified and split views
  v                            Toggle the file's Viewed mark
  e, Shift+E                   Expand context above / below the hunk
  y                            Copy the current hunk

Search
  /                            Search added and deleted lines
  f, Shift+F                   Next / previous match
  Ctrl+P                       Find a changed file by path
  ↑ / ↓                        Select a file search result
  Enter                        Run the search or jump to the selected file

Line notes
  c                            Select a diff line and write or edit a note
  Shift+C                      List all notes
  ↑ / k, ↓ / j                 Select a line or note
  Enter                        Edit, save, or jump to the selected note
  Shift+Y                      Copy all notes as Markdown

Text fields
  ← / Ctrl+B, → / Ctrl+F        Move the cursor left / right
  Alt+← / Ctrl+← / Alt+B        Move back one word
  Alt+→ / Ctrl+→ / Alt+F        Move forward one word
  Home / Ctrl+A, End / Ctrl+E   Move to the start / end of the text
  Backspace / Shift+Backspace   Delete the previous character (also Ctrl+H)
  Delete / Ctrl+D              Delete the next character
  Ctrl+W / Alt+Backspace        Delete the previous word (also Ctrl+Backspace)
  Alt+D / Alt+Delete            Delete the next word (also Ctrl+Delete)
  Ctrl+U, Ctrl+K                Delete before / after the cursor
  Ctrl+V                       Paste from the clipboard

General
  ?                            Open or close help
  Esc                          Close a panel, clear a selection, or quit
  q                            Close help or quit from the diff
  Ctrl+C                       Quit`

func (m *Model) openHelp() {
	help := viewport.New(viewport.WithWidth(m.width), viewport.WithHeight(m.vp.Height()))
	help.SoftWrap = true
	help.FillHeight = true
	help.SetContent(shortcuts)
	m.help = &help
}

func (m *Model) updateHelp(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "?", "esc", "q":
			m.help = nil
			return nil
		case "ctrl+c":
			return tea.Quit
		case "g", "home":
			m.help.GotoTop()
			return nil
		case "G", "end":
			m.help.GotoBottom()
			return nil
		}
	}
	help, cmd := m.help.Update(msg)
	m.help = &help
	return cmd
}
