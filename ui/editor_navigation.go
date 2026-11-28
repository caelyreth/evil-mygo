package ui

import (
	"unicode/utf8"

	"github.com/egoist/mygo/internal/text"
)

func (ed *editor) selection() (int, int) {
	if ed.visualSelection {
		if len(ed.selected) == 0 {
			return ed.caret, ed.caret
		}
		return ed.selected[0].Start, ed.selected[len(ed.selected)-1].End
	}
	if ed.caret < ed.anchor {
		return ed.caret, ed.anchor
	}
	return ed.anchor, ed.caret
}

func (ed *editor) selectAll() { ed.editorSelection = editorSelection{caret: ed.buf.n} }

// takesUnclaimed reports whether the editor handles a key it leaves to
// shortcuts (wants) when no shortcut takes it: PageUp and PageDown with a
// modifier page its text then, as they did before shortcuts came first.
func (ed *editor) takesUnclaimed(k keyEvent) bool {
	return !ed.readOnly && (k.key == KeyPageUp || k.key == KeyPageDown) && k.mods&^Shift != 0
}

// wants reports whether the editor handles a key, rather than letting it
// reach shortcuts.
func (ed *editor) wants(k keyEvent) bool {
	action, extend := DefaultKeyStyle.TextAction(k.mods, k.key)
	if ed.readOnly {
		// Selecting and copying; motions without Shift scroll.
		return action == TextSelectAll || action == TextCopy || (action.IsMotion() && extend)
	}
	if action != TextActionNone {
		switch action {
		case TextDeleteBackward:
			// Empty, a token field's input leaves bare Backspace to take out a token.
			return !ed.leaveEmptyBackspace || ed.buf.n > 0 || k.mods&^Shift != 0
		case TextMoveUp, TextMoveDown:
			// Single-line inputs leave bare Up/Down to autocomplete and comboboxes;
			// modified bindings (such as Ctrl+P/N on Mac) still move to the edges.
			return ed.multiline || k.mods&^Shift != 0
		case TextMovePageUp, TextMovePageDown:
			// Bare PageUp/PageDown page multiline fields; on macOS, Alt+PageUp/Down
			// page the text as in NSTextView. Other modified PageUp/PageDown keys
			// go to shortcuts first, falling back via takesUnclaimed if unclaimed.
			return ed.multiline || k.mods&^Shift != 0
		}
		return true
	}
	// Printable keys type text, which comes as TextInput.
	return typesText(k) && (k.mods&Alt == 0 || DefaultKeyStyle == KeyStyleMac)
}

func (ed *editor) move(to int, extend bool) {
	to = max(0, min(to, ed.buf.n))
	ed.caret = to
	ed.caretAffinity = text.Downstream
	ed.visualSelection, ed.selected = false, nil
	if !extend {
		ed.anchor = to
		ed.anchorAffinity = text.Downstream
	}
	ed.coalesce = false
	if ed.area != nil {
		ed.area.reveal = true
	}
}

// moveToLineEnd moves the caret to e, the end of its visual line, drawn
// there rather than at the start of the next line when the paragraph wraps
// at e.
func (ed *editor) moveToLineEnd(e int, extend bool) {
	ed.move(e, extend)
	ed.caretAffinity = text.Upstream
	if !extend {
		ed.anchorAffinity = text.Upstream
	}
}

// lineEdges returns the edges of the visual line holding rune i, the one
// the caret is drawn on when i is the caret.
func (ed *editor) lineEdges(i int) (int, int) {
	if ed.area != nil {
		return ed.area.lineEdges(ed, i)
	}
	if ed.layout == nil || len(ed.layout.Lines) == 0 {
		return 0, ed.buf.n
	}
	affinity := text.Downstream
	if i == ed.caret {
		affinity = ed.caretAffinity
	}
	li := ed.layout.CaretLine(text.CaretPosition{Index: ed.displayIndex(i), Affinity: affinity})
	line := ed.layout.Lines[li]
	return ed.textIndex(line.Start), ed.textIndex(line.End)
}

// displayIndex maps a rune of the text to the layout, which holds the
// composition at the caret.
func (ed *editor) displayIndex(i int) int {
	if ed.compose != "" && i > ed.caret {
		return i + utf8.RuneCountInString(ed.compose)
	}
	return i
}

func (ed *editor) textIndex(i int) int {
	if ed.compose != "" {
		n := utf8.RuneCountInString(ed.compose)
		switch {
		case i > ed.caret+n:
			return i - n
		case i > ed.caret:
			return ed.caret
		}
	}
	return min(i, ed.buf.n)
}

// vertical moves the caret up or down lines, keeping its x.
func (ed *editor) vertical(lines int, extend bool) {
	if a := ed.area; a != nil {
		x, y, h := a.caretAt(ed, ed.caret, 0)
		if !ed.hasDesired {
			ed.desiredX, ed.hasDesired = x, true
		}
		target := y + float64(h)/2 + float64(lines)*float64(h)
		switch {
		case target < 0:
			ed.move(0, extend)
		case target > a.hs.top(len(ed.buf.paras)):
			ed.move(ed.buf.n, extend)
		default:
			ed.movePosition(a.positionAt(ed, ed.desiredX, target), extend)
		}
		return
	}
	if ed.layout == nil {
		return
	}
	x, y, h := ed.layout.CaretAt(text.CaretPosition{Index: ed.displayIndex(ed.caret), Affinity: ed.caretAffinity})
	if !ed.hasDesired {
		ed.desiredX, ed.hasDesired = x, true
	}
	target := y + h/2 + float32(lines)*h
	if target < 0 {
		ed.move(0, extend)
		return
	}
	if target > ed.layout.Height {
		ed.move(ed.buf.n, extend)
		return
	}
	p := ed.layout.PositionAt(ed.desiredX, target)
	p.Index = ed.textIndex(p.Index)
	ed.movePosition(p, extend)
}

func (ed *editor) key(c *context, st *state, k editEvent) {
	action, extend := DefaultKeyStyle.TextAction(k.mods, k.key)
	if action == TextActionNone && ed.takesUnclaimed(keyEvent{mods: k.mods, key: k.key}) {
		if k.key == KeyPageUp {
			action = TextMovePageUp
		} else {
			action = TextMovePageDown
		}
		extend = k.mods&Shift != 0
	}
	ed.applyAction(c, st, action, extend, k)
}

func (ed *editor) applyAction(c *context, st *state, action TextAction, extend bool, k editEvent) {
	if action == TextActionNone {
		return
	}
	b := &ed.buf
	a, z := ed.selection()
	switch action {
	case TextMoveLeft, TextMoveRight:
		left := action == TextMoveLeft
		switch {
		case a != z && !extend && left:
			ed.movePosition(ed.collapseVisual(-1), false)
		case a != z && !extend:
			ed.movePosition(ed.collapseVisual(1), false)
		case left:
			ed.movePosition(ed.visualNext(-1), extend)
		default:
			ed.movePosition(ed.visualNext(1), extend)
		}
		ed.hasDesired = false
	case TextMoveWordLeft, TextMoveWordRight:
		// Words move in the direction the arrow points, as AppKit's
		// moveWordLeft: does: backward in LTR, forward in RTL.
		forward := action == TextMoveWordRight
		if ed.caretParagraphRTL() {
			forward = !forward
		}
		if forward {
			ed.move(b.nextWord(ed.caret), extend)
		} else {
			ed.move(b.prevWord(ed.caret), extend)
		}
		ed.hasDesired = false
	case TextMoveLineStart, TextMoveLineEnd:
		// Cmd+Left/Right move visually (flipping in RTL); Home/End move to logical line edges.
		forward := action == TextMoveLineEnd
		if (k.key == KeyLeft || k.key == KeyRight) && ed.caretParagraphRTL() {
			forward = !forward
		}
		s, e := ed.lineEdges(ed.caret)
		if !forward {
			ed.move(s, extend)
		} else {
			ed.moveToLineEnd(e, extend)
		}
		ed.hasDesired = false
	case TextMoveParagraphStart, TextMoveParagraphEnd:
		p := b.para(ed.caret)
		if action == TextMoveParagraphStart {
			ed.move(b.start(p), extend)
		} else {
			ed.move(b.end(p), extend)
		}
		ed.hasDesired = false
	case TextMoveParagraphUp, TextMoveParagraphDown:
		if !ed.multiline {
			if action == TextMoveParagraphUp {
				ed.move(0, extend)
			} else {
				ed.move(b.n, extend)
			}
			ed.hasDesired = false
			return
		}
		p := b.para(ed.caret)
		if action == TextMoveParagraphUp {
			start := b.start(p)
			if ed.caret == start && p > 0 {
				start = b.start(p - 1)
			}
			ed.move(start, extend)
		} else {
			end := b.end(p)
			if ed.caret == end && p+1 < len(b.paras) {
				end = b.end(p + 1)
			}
			ed.move(end, extend)
		}
		ed.hasDesired = false
	case TextMoveUp, TextMoveDown:
		if !ed.multiline {
			if action == TextMoveUp {
				ed.move(0, extend)
			} else {
				ed.move(b.n, extend)
			}
			return
		}
		d := 1
		if action == TextMoveUp {
			d = -1
		}
		ed.vertical(d, extend)
	case TextMovePageUp, TextMovePageDown:
		n := max(int(st.h/max(ed.lineHeight(), 1))-1, 1)
		if action == TextMovePageUp {
			n = -n
		}
		ed.vertical(n, extend)
	case TextMoveDocStart:
		ed.move(0, extend)
		ed.hasDesired = false
	case TextMoveDocEnd:
		ed.move(b.n, extend)
		ed.hasDesired = false
	case TextDeleteBackward, TextDeleteForward, TextDeleteWordBackward, TextDeleteWordForward, TextDeleteLineStart, TextDeleteLineEnd:
		ed.hasDesired = false
		if a != z {
			ed.insert("")
			return
		}
		switch action {
		case TextDeleteBackward:
			if ed.caret > 0 {
				ed.record(true)
				from := ed.graphemes.prev(b, ed.caret)
				if text.IsCombiningMark(b.runeAt(ed.caret - 1)) {
					from = ed.caret - 1
				}
				ed.replace(from, ed.caret, "")
			}
		case TextDeleteForward:
			if ed.caret < b.n {
				ed.deleteRange(ed.caret, ed.graphemes.next(b, ed.caret))
			}
		case TextDeleteWordBackward:
			ed.deleteRange(b.prevWord(ed.caret), ed.caret)
		case TextDeleteWordForward:
			ed.deleteRange(ed.caret, b.nextWord(ed.caret))
		case TextDeleteLineStart:
			s, _ := ed.lineEdges(ed.caret)
			ed.deleteRange(s, ed.caret)
		case TextDeleteLineEnd:
			_, e := ed.lineEdges(ed.caret)
			ed.deleteRange(ed.caret, e)
		}
	case TextDeleteParagraphEnd:
		p := b.para(ed.caret)
		end := b.end(p)
		if end == ed.caret && end < b.n {
			end++ // at the end, join the next paragraph
		}
		ed.anchor = ed.caret
		ed.deleteRange(ed.caret, end)
		ed.hasDesired = false
	case TextInsertNewline, TextInsertSoftBreak:
		if ed.multiline {
			ed.insert("\n")
		} else {
			st.markSubmitted()
			st.submitMods = k.mods
			c.rt.consumed = true
			if st.traits.ReturnKey == ReturnNext {
				c.rt.moveFocus(false)
			}
		}
	default:
		if cmd := action.Command(); cmd != "" {
			ed.command(c, cmd)
		}
	}
}

func (ed *editor) command(c *context, name string) {
	a, b := ed.selection()
	h := c.rt.host
	if ed.readOnly && name != "copy" && name != "selectAll" {
		return
	}
	switch name {
	case "copy":
		if a != b && !ed.password {
			h.writeClipboard(ed.selectedText())
		}
	case "cut":
		if a != b && !ed.password {
			h.writeClipboard(ed.selectedText())
			ed.insert("")
		}
	case "paste", "pasteAndMatchStyle":
		s := h.readClipboard()
		if ed.onPaste != nil {
			// The frame builds again, showing what fn changed in the
			// elements built before the input, as an attachment.
			c.rt.consumed = true
			if ed.onPaste(s) {
				// Taken: the text and its selection stay, as when a web
				// page prevents a paste's default.
				break
			}
		}
		if s != "" {
			ed.paste(s)
		}
	case "selectAll":
		ed.selectAll()
	case "delete":
		if a != b {
			ed.insert("")
		}
	case "undo":
		ed.takeBack(false)
	case "redo":
		ed.takeBack(true)
	}
}

// press puts the caret where the pointer went down, at (x, y) relative to
// the element; double and triple clicks select words and paragraphs.
func (ed *editor) press(x, y float32, clicks, button int) {
	if button != 0 || !ed.laidOut() {
		return
	}
	ed.commitCompose()
	p := ed.hitPosition(x, y)
	i := p.Index
	ed.dragging = true
	ed.hasDesired = false
	ed.dragUnit = min(clicks, 3)
	if ed.dragUnit != 1 {
		ed.visualSelection, ed.selected = false, nil
	}
	switch ed.dragUnit {
	case 1:
		ed.movePosition(p, ed.pressMods&Shift != 0)
	case 2:
		s, e := ed.buf.wordAt(i)
		ed.anchor, ed.caret = s, e
	default:
		if ed.multiline {
			s, e := ed.buf.paraEdges(i)
			ed.anchor, ed.caret = s, e
		} else {
			ed.selectAll()
		}
	}
	ed.dragStart = [2]int{ed.anchor, ed.caret}
	if ed.area != nil {
		ed.area.reveal = true
	}
}

func (ed *editor) release() { ed.dragging = false }

// laidOut reports whether a frame laid the editor's text out.
func (ed *editor) laidOut() bool { return ed.layout != nil || ed.area != nil && ed.area.version != 0 }

// firstLine returns the first line of the text, as last laid out, or nil.
func (ed *editor) firstLine() *text.Line {
	switch {
	case ed.area != nil && ed.area.version != 0:
		return ed.area.firstLine(&ed.buf)
	case ed.layout != nil && len(ed.layout.Lines) > 0:
		return &ed.layout.Lines[0]
	}
	return nil
}

func (ed *editor) hit(x, y float32) int {
	return ed.hitPosition(x, y).Index
}

// drag extends the selection to the pointer.
func (ed *editor) drag(x, y float32) {
	p := ed.hitPosition(x, y)
	i := p.Index
	switch ed.dragUnit {
	case 2, 3:
		var s, e int
		if ed.dragUnit == 2 {
			s, e = ed.buf.wordAt(i)
		} else {
			s, e = ed.buf.paraEdges(i)
		}
		if i < ed.dragStart[0] {
			ed.anchor, ed.caret = ed.dragStart[1], s
		} else {
			ed.anchor, ed.caret = ed.dragStart[0], max(e, ed.dragStart[1])
		}
	default:
		ed.movePosition(p, true)
	}
	if ed.area != nil {
		ed.area.reveal = true
	}
}

// textKey asks onTextKey whether it takes k as it comes, with the input
// queued before it applied, so that fn reads the text typed before k.
func (ed *editor) textKey(k keyEvent) bool {
	if w := ed.client; w != nil {
		w.prepare()
	}
	ed.keySeq++
	ed.keying = true
	defer func() { ed.keying = false }()
	return ed.onTextKey(TextKey{Key: k.key, Mods: k.mods, ed: ed, seq: ed.keySeq})
}

// typesText reports whether k may type text rather than act: a character
// key with no modifier but Shift and Alt, which type characters, or a key
// the platform does not name.
func typesText(k keyEvent) bool {
	if k.mods&^(Shift|Alt) != 0 {
		return false
	}
	switch k.key {
	case KeyUnknown, KeySpace, KeyMinus, KeyEqual, KeyComma, KeyPeriod, KeySlash, KeySemicolon, KeyQuote,
		KeyBracketLeft, KeyBracketRight, KeyBackslash, KeyBackquote:
		return true
	}
	return k.key >= Key0 && k.key <= Key9 || k.key >= KeyA && k.key <= KeyZ
}
