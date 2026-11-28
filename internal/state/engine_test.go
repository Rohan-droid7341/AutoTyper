package state

import (
	"context"
	"strings"
	"testing"
)

// ideMockSimulator simulates an IDE editor buffer (like VS Code) with:
// - Auto-closing brackets: (, [, {
// - Smart Enter: splits {|}, (|), [|] onto a new closing line and auto-indents
// - Cursor movement: Right, Down, End, Backspace
type ideMockSimulator struct {
	lines        []string
	row          int
	col          int
	inString     rune
	escaped      bool
	inLineCmt    bool
	inBlockCmt   bool
	lastWritten  rune
}

func newIDEMockSimulator() *ideMockSimulator {
	return &ideMockSimulator{
		lines: []string{""},
	}
}

func (m *ideMockSimulator) text() string {
	return strings.Join(m.lines, "\n")
}

func (m *ideMockSimulator) insertRuneAtCursor(r rune) {
	runes := []rune(m.lines[m.row])
	updated := make([]rune, 0, len(runes)+1)
	updated = append(updated, runes[:m.col]...)
	updated = append(updated, r)
	updated = append(updated, runes[m.col:]...)
	m.lines[m.row] = string(updated)
	m.col++
}

func (m *ideMockSimulator) WriteRune(r rune) error {
	// Track string/comment state to mimic VS Code autoClosingBrackets: languageDefined
	shouldAutoClose := false
	if !m.inLineCmt && !m.inBlockCmt && m.inString == 0 {
		if r == '"' || r == '\'' || r == '`' {
			m.inString = r
			m.escaped = false
		} else if r == '#' || (m.lastWritten == '/' && r == '/') {
			m.inLineCmt = true
		} else if m.lastWritten == '/' && r == '*' {
			m.inBlockCmt = true
		} else if r == '(' || r == '[' || r == '{' {
			shouldAutoClose = true
		}
	} else if m.inBlockCmt {
		if m.lastWritten == '*' && r == '/' {
			m.inBlockCmt = false
		}
	} else if m.inString != 0 {
		if m.escaped {
			m.escaped = false
		} else if r == '\\' {
			m.escaped = true
		} else if r == m.inString {
			m.inString = 0
		}
	}
	m.lastWritten = r

	m.insertRuneAtCursor(r)
	if shouldAutoClose {
		closeCh, _ := matchingCloseBracket(r)
		// Insert closing bracket right after cursor without advancing col
		runes := []rune(m.lines[m.row])
		updated := make([]rune, 0, len(runes)+1)
		updated = append(updated, runes[:m.col]...)
		updated = append(updated, closeCh)
		updated = append(updated, runes[m.col:]...)
		m.lines[m.row] = string(updated)
	}
	return nil
}

func (m *ideMockSimulator) PressEnter() error {
	m.inLineCmt = false
	m.escaped = false
	if m.inString != 0 && m.inString != '`' {
		m.inString = 0
	}
	m.lastWritten = '\n'

	curRunes := []rune(m.lines[m.row])
	before := string(curRunes[:m.col])
	after := string(curRunes[m.col:])

	// Compute current line indent
	trimmed := strings.TrimLeft(before, " ")
	baseIndent := len(before) - len(trimmed)
	cleanBefore := strings.TrimRight(strings.Split(strings.Split(before, "#")[0], "//")[0], " \t")
	newIndent := baseIndent
	if strings.HasSuffix(cleanBefore, ":") || strings.HasSuffix(cleanBefore, "{") {
		newIndent += 4
	}

	m.lines[m.row] = before
	// Insert new line
	newLines := make([]string, 0, len(m.lines)+2)
	newLines = append(newLines, m.lines[:m.row+1]...)

	if len(after) > 0 && (after[0] == '}' || after[0] == ')' || after[0] == ']') {
		// IDE splits {|} into indented middle line + closing line
		newLines = append(newLines, strings.Repeat(" ", newIndent))
		newLines = append(newLines, strings.Repeat(" ", baseIndent)+after)
	} else {
		newLines = append(newLines, strings.Repeat(" ", newIndent)+after)
	}
	newLines = append(newLines, m.lines[m.row+1:]...)
	m.lines = newLines
	m.row++
	m.col = newIndent
	return nil
}

func (m *ideMockSimulator) PressTab() error {
	for i := 0; i < 4; i++ {
		m.insertRuneAtCursor(' ')
	}
	return nil
}

func (m *ideMockSimulator) PressBackspace() error {
	if m.col == 0 {
		return nil
	}
	runes := []rune(m.lines[m.row])
	// If all leading spaces up to col, dedent by up to 4 spaces (like VS Code)
	allSpaces := true
	for i := 0; i < m.col; i++ {
		if runes[i] != ' ' {
			allSpaces = false
			break
		}
	}
	del := 1
	if allSpaces && m.col >= 4 {
		del = 4
	}
	updated := append(runes[:m.col-del], runes[m.col:]...)
	m.lines[m.row] = string(updated)
	m.col -= del
	return nil
}

func (m *ideMockSimulator) PressRight() error {
	runes := []rune(m.lines[m.row])
	if m.col < len(runes) {
		m.col++
	}
	return nil
}

func (m *ideMockSimulator) PressDown() error {
	if m.row+1 < len(m.lines) {
		m.row++
		runes := []rune(m.lines[m.row])
		if m.col > len(runes) {
			m.col = len(runes)
		}
	}
	return nil
}

func (m *ideMockSimulator) PressHome() error {
	runes := []rune(m.lines[m.row])
	firstNonWS := 0
	for firstNonWS < len(runes) && (runes[firstNonWS] == ' ' || runes[firstNonWS] == '\t') {
		firstNonWS++
	}
	m.col = firstNonWS
	return nil
}

func (m *ideMockSimulator) PressEnd() error {
	m.col = len([]rune(m.lines[m.row]))
	return nil
}

func (m *ideMockSimulator) PasteText(text string) error { return nil }
func (m *ideMockSimulator) CheckFailsafe() bool         { return false }

func TestSmartBracketsIDE(t *testing.T) {
	cases := []struct {
		name string
		code string
	}{
		{
			name: "same_line_brackets",
			code: "const res = foo(bar[0], { a: 1 });",
		},
		{
			name: "multiline_block",
			code: "function test() {\n    console.log(\"hi\");\n}",
		},
		{
			name: "nested_blocks_and_else",
			code: "if (a) {\n    if (b) {\n        x();\n    } else {\n        y();\n    }\n}",
		},
		{
			name: "chained_multiline_close",
			code: "func({\n    a: [1, 2]\n});",
		},
		{
			name: "brackets_in_strings_and_comments",
			code: "// comment (not closed)\nconst s = \"hello (world)\";\nfunction ok() {\n    return s;\n}",
		},
		{
			name: "cpp_segment_tree_with_initializer_list",
			code: "#include <bits/stdc++.h>\nusing namespace std;\n\ntemplate <typename T>\nstruct SegmentTree {\n    int n;\n    vector<T> tree;\n    SegmentTree(int size)\n        : n(size) {\n        tree.assign(4 * n, 0);\n    }\n    void build(const vector<T>& arr, int node, int start, int end) {\n        if (start == end) {\n            tree[node] = arr[start];\n            return;\n        }\n    }\n};",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sim := newIDEMockSimulator()
			eng := &Engine{
				simulator:   sim,
				broadcaster: func(msg WSMessage) {},
			}
			cfg := Settings{
				Text:               tc.code,
				WPM:                500,
				PreserveFormatting: true,
				SmartIndent:        true,
				SmartBrackets:      true,
			}
			eng.typeSmartIndent(context.Background(), cfg, 0, len([]rune(tc.code)))
			if got := sim.text(); got != tc.code {
				t.Fatalf("mismatch for %s:\ngot:\n%s\n\nwant:\n%s", tc.name, got, tc.code)
			}
		})
	}
}
