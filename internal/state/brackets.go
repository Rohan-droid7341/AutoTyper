package state

type bracketAction int

const (
	actionType bracketAction = iota
	actionSkipRight
)

type autoClosedEntry struct {
	closeChar      rune
	split          bool
	splitGroup     int
	openLineIndent int
}

// ideBracketTracker models how IDEs (like VS Code, IntelliJ, PyCharm) auto-close
// brackets (), [], {} and split them across lines on Enter, so AutoTyper can
// skip over already-inserted closing brackets instead of duplicating them.
type ideBracketTracker struct {
	stack          []autoClosedEntry
	nextGroup      int
	curLineIndent  int
	inString       rune
	escaped        bool
	inLineComment  bool
	inBlockComment bool
	prevRune       rune
}

func newIDEBracketTracker() *ideBracketTracker {
	return &ideBracketTracker{}
}

func matchingCloseBracket(open rune) (rune, bool) {
	switch open {
	case '(':
		return ')', true
	case '[':
		return ']', true
	case '{':
		return '}', true
	default:
		return 0, false
	}
}

// canJumpToSplitLine checks if strippedLine begins with closing bracket(s) that
// the IDE already placed on the line below when Enter was pressed. If so, it
// pops those entries from the stack and returns how many leading runes of
// strippedLine are already present on that closing line, along with the IDE's
// indentation on that closing line.
func (t *ideBracketTracker) canJumpToSplitLine(strippedLine string) (int, int, bool) {
	if t.inBlockComment || len(t.stack) == 0 || len(strippedLine) == 0 {
		return 0, 0, false
	}

	top := t.stack[len(t.stack)-1]
	if !top.split {
		return 0, 0, false
	}

	runes := []rune(strippedLine)
	if runes[0] != top.closeChar {
		return 0, 0, false
	}

	group := top.splitGroup
	ideIndent := top.openLineIndent
	consumed := 0
	for consumed < len(runes) && len(t.stack) > 0 {
		cur := t.stack[len(t.stack)-1]
		if !cur.split || cur.splitGroup != group || runes[consumed] != cur.closeChar {
			break
		}
		ideIndent = cur.openLineIndent
		t.stack = t.stack[:len(t.stack)-1]
		consumed++
	}

	return consumed, ideIndent, consumed > 0
}

// onEnterPressed updates state when a newline is pressed. Any unsplit
// auto-closed brackets immediately to the right of the cursor are moved by the
// IDE onto a new line below.
func (t *ideBracketTracker) onEnterPressed() {
	t.inLineComment = false
	t.escaped = false
	if t.inString != 0 && t.inString != '`' {
		t.inString = 0
	}

	hasUnsplit := false
	for i := len(t.stack) - 1; i >= 0; i-- {
		if !t.stack[i].split {
			hasUnsplit = true
			break
		}
	}
	if !hasUnsplit {
		return
	}

	t.nextGroup++
	for i := len(t.stack) - 1; i >= 0; i-- {
		if t.stack[i].split {
			break
		}
		t.stack[i].split = true
		t.stack[i].splitGroup = t.nextGroup
	}
}

// handleRune processes a character about to be typed and returns whether it
// should be typed normally or skipped over with Right Arrow.
func (t *ideBracketTracker) handleRune(ch, nextRune rune) bracketAction {
	if t.inLineComment {
		return actionType
	}
	if t.inBlockComment {
		if t.prevRune == '*' && ch == '/' {
			t.inBlockComment = false
			t.prevRune = 0
			return actionType
		}
		t.prevRune = ch
		return actionType
	}
	if t.inString != 0 {
		if t.escaped {
			t.escaped = false
			return actionType
		}
		if ch == '\\' {
			t.escaped = true
			return actionType
		}
		if ch == t.inString {
			t.inString = 0
		}
		return actionType
	}

	if ch == '#' || (ch == '/' && nextRune == '/') {
		t.inLineComment = true
		return actionType
	}
	if ch == '/' && nextRune == '*' {
		t.inBlockComment = true
		t.prevRune = 0
		return actionType
	}
	if ch == '"' || ch == '\'' || ch == '`' {
		t.inString = ch
		t.escaped = false
		return actionType
	}

	if closeCh, isOpen := matchingCloseBracket(ch); isOpen {
		t.stack = append(t.stack, autoClosedEntry{closeChar: closeCh, openLineIndent: t.curLineIndent})
		return actionType
	}

	if len(t.stack) > 0 {
		top := t.stack[len(t.stack)-1]
		if top.closeChar == ch {
			t.stack = t.stack[:len(t.stack)-1]
			if !top.split {
				return actionSkipRight
			}
		}
	}

	return actionType
}
