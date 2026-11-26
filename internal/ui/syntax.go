package ui

import (
	"path"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/triplesixblast/revu/internal/diff"
)

// fileTokens[hunk][line] holds the tokens of one diff line; nil when the
// language is unknown or a line could not be tokenised faithfully.
type fileTokens [][][]chroma.Token

type highlightedMsg struct {
	tokens []fileTokens
}

func highlightCmd(files []*diff.File) tea.Cmd {
	return func() tea.Msg {
		return highlightedMsg{highlightAll(files)}
	}
}

// lexers.Match walks every registered glob and costs milliseconds per call,
// so lexers are looked up once per file name.
func highlightAll(files []*diff.File) []fileTokens {
	byName := map[string]chroma.Lexer{}
	out := make([]fileTokens, len(files))
	for i, f := range files {
		name := path.Base(f.Path())
		lexer, ok := byName[name]
		if !ok {
			if lexer = lexers.Match(name); lexer != nil {
				lexer = chroma.Coalesce(lexer)
			}
			byName[name] = lexer
		}
		out[i] = highlightFile(f, lexer)
	}
	return out
}

func highlightFile(f *diff.File, lexer chroma.Lexer) fileTokens {
	if lexer == nil || f.Binary || len(f.Hunks) == 0 {
		return nil
	}
	out := make(fileTokens, len(f.Hunks))
	for i, h := range f.Hunks {
		out[i] = highlightHunk(lexer, h)
	}
	return out
}

// Each side of a hunk is tokenised as one block so that multi-line constructs
// such as comments and strings keep their state from line to line.
func highlightHunk(lexer chroma.Lexer, h *diff.Hunk) [][]chroma.Token {
	var oldText, newText []string
	for _, l := range h.Lines {
		if l.Kind != diff.Addition {
			oldText = append(oldText, lineText(l))
		}
		if l.Kind != diff.Deletion {
			newText = append(newText, lineText(l))
		}
	}
	oldLines, newLines := tokenizeLines(lexer, oldText), tokenizeLines(lexer, newText)

	out := make([][]chroma.Token, len(h.Lines))
	var oi, ni int
	for i, l := range h.Lines {
		switch l.Kind {
		case diff.Deletion:
			out[i] = oldLines[oi]
			oi++
		case diff.Addition:
			out[i] = newLines[ni]
			ni++
		default:
			out[i] = newLines[ni]
			oi++
			ni++
		}
	}
	return out
}

func tokenizeLines(lexer chroma.Lexer, lines []string) [][]chroma.Token {
	out := make([][]chroma.Token, len(lines))
	if len(lines) == 0 {
		return out
	}
	it, err := lexer.Tokenise(nil, strings.Join(lines, "\n")+"\n")
	if err != nil {
		return out
	}
	split := chroma.SplitTokensIntoLines(it.Tokens())
	for i := range min(len(split), len(lines)) {
		toks := trimNewline(split[i])
		if joinTokens(toks) == lines[i] {
			out[i] = toks
		}
	}
	return out
}

func trimNewline(toks []chroma.Token) []chroma.Token {
	var out []chroma.Token
	for _, t := range toks {
		t.Value = strings.TrimSuffix(t.Value, "\n")
		if t.Value != "" {
			out = append(out, t)
		}
	}
	return out
}

func joinTokens(toks []chroma.Token) string {
	var b strings.Builder
	for _, t := range toks {
		b.WriteString(t.Value)
	}
	return b.String()
}
