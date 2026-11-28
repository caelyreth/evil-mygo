package ui

import "slices"

// TextAction is a standard keyboard action in a text editor or selectable text.
// Both MyGo's built-in text controls and custom editors built on HandleTextInput
// resolve platform-native bindings through KeyStyle.TextAction and
// KeyStyle.TextBindings.
type TextAction uint8

const (
	TextActionNone TextAction = iota

	// Caret motion. Each action accepts Shift to extend the selection.
	TextMoveLeft
	TextMoveRight
	TextMoveUp
	TextMoveDown
	TextMoveWordLeft
	TextMoveWordRight
	TextMoveLineStart
	TextMoveLineEnd
	TextMoveParagraphStart
	TextMoveParagraphEnd
	TextMoveParagraphUp
	TextMoveParagraphDown
	TextMovePageUp
	TextMovePageDown
	TextMoveDocStart
	TextMoveDocEnd

	// Deletion.
	TextDeleteBackward
	TextDeleteForward
	TextDeleteWordBackward
	TextDeleteWordForward
	TextDeleteLineStart
	TextDeleteLineEnd
	TextDeleteParagraphEnd

	// Line breaks.
	TextInsertNewline
	TextInsertSoftBreak

	// Standard editing commands (also delivered as InputCommand).
	TextSelectAll
	TextCopy
	TextCut
	TextPaste
	TextUndo
	TextRedo

	textActionCount
)

// IsMotion reports whether a moves the caret and extends the selection when
// pressed with Shift.
func (a TextAction) IsMotion() bool {
	return a >= TextMoveLeft && a <= TextMoveDocEnd
}

// Command returns the InputCommand name for standard editing commands
// ("selectAll", "copy", "cut", "paste", "undo", "redo"), or "" for others.
func (a TextAction) Command() string {
	switch a {
	case TextSelectAll:
		return "selectAll"
	case TextCopy:
		return "copy"
	case TextCut:
		return "cut"
	case TextPaste:
		return "paste"
	case TextUndo:
		return "undo"
	case TextRedo:
		return "redo"
	}
	return ""
}

type textKeymap struct {
	byAction [textActionCount][]KeyChord
	byChord  map[KeyChord]TextAction
}

var textKeymaps = [2]textKeymap{
	KeyStyleStandard: buildTextKeymap(KeyStyleStandard),
	KeyStyleMac:      buildTextKeymap(KeyStyleMac),
}

func buildTextKeymap(style KeyStyle) textKeymap {
	km := textKeymap{byChord: make(map[KeyChord]TextAction, 48)}
	bind := func(action TextAction, chords ...KeyChord) {
		km.byAction[action] = append(km.byAction[action], chords...)
		for _, ch := range chords {
			km.byChord[ch] = action
		}
	}

	primary, word := style.PrimaryModifier(), style.WordModifier()

	// Navigation common to all platforms.
	bind(TextMoveLeft, KeyChord{0, KeyLeft})
	bind(TextMoveRight, KeyChord{0, KeyRight})
	bind(TextMoveUp, KeyChord{0, KeyUp})
	bind(TextMoveDown, KeyChord{0, KeyDown})
	bind(TextMoveWordLeft, KeyChord{word, KeyLeft})
	bind(TextMoveWordRight, KeyChord{word, KeyRight})
	bind(TextMoveParagraphUp, KeyChord{word, KeyUp})
	bind(TextMoveParagraphDown, KeyChord{word, KeyDown})
	bind(TextMovePageUp, KeyChord{0, KeyPageUp})
	bind(TextMovePageDown, KeyChord{0, KeyPageDown})
	if style == KeyStyleMac {
		// Option+PageUp/PageDown page the text on macOS as in NSTextView.
		bind(TextMovePageUp, KeyChord{Alt, KeyPageUp})
		bind(TextMovePageDown, KeyChord{Alt, KeyPageDown})
	}

	// Line and document edges: Mac puts Cmd+arrow primary ahead of Home/End.
	if style == KeyStyleMac {
		bind(TextMoveLineStart, KeyChord{Super, KeyLeft}, KeyChord{0, KeyHome})
		bind(TextMoveLineEnd, KeyChord{Super, KeyRight}, KeyChord{0, KeyEnd})
		bind(TextMoveDocStart, KeyChord{Super, KeyUp}, KeyChord{Ctrl, KeyHome})
		bind(TextMoveDocEnd, KeyChord{Super, KeyDown}, KeyChord{Ctrl, KeyEnd})
	} else {
		bind(TextMoveLineStart, KeyChord{0, KeyHome})
		bind(TextMoveLineEnd, KeyChord{0, KeyEnd})
		bind(TextMoveDocStart, KeyChord{Ctrl, KeyHome})
		bind(TextMoveDocEnd, KeyChord{Ctrl, KeyEnd})
	}

	// Deletion.
	bind(TextDeleteBackward, KeyChord{0, KeyBackspace})
	bind(TextDeleteForward, KeyChord{0, KeyDelete})
	bind(TextDeleteWordBackward, KeyChord{word, KeyBackspace})
	bind(TextDeleteWordForward, KeyChord{word, KeyDelete})
	if style == KeyStyleMac {
		bind(TextDeleteLineStart, KeyChord{Super, KeyBackspace})
		bind(TextDeleteLineEnd, KeyChord{Super, KeyDelete})
		// macOS Emacs text bindings.
		bind(TextMoveLeft, KeyChord{Ctrl, KeyB})
		bind(TextMoveRight, KeyChord{Ctrl, KeyF})
		bind(TextMoveUp, KeyChord{Ctrl, KeyP})
		bind(TextMoveDown, KeyChord{Ctrl, KeyN})
		bind(TextMoveParagraphStart, KeyChord{Ctrl, KeyA})
		bind(TextMoveParagraphEnd, KeyChord{Ctrl, KeyE})
		bind(TextDeleteBackward, KeyChord{Ctrl, KeyH})
		bind(TextDeleteForward, KeyChord{Ctrl, KeyD})
		bind(TextDeleteParagraphEnd, KeyChord{Ctrl, KeyK})
	} else {
		bind(TextDeleteLineStart, KeyChord{Ctrl | Shift, KeyBackspace})
		bind(TextDeleteLineEnd, KeyChord{Ctrl | Shift, KeyDelete})
	}

	// Line breaks and standard Edit commands.
	bind(TextInsertNewline, KeyChord{0, KeyEnter})
	bind(TextInsertSoftBreak, KeyChord{Shift, KeyEnter})
	bind(TextSelectAll, KeyChord{primary, KeyA})
	bind(TextCopy, KeyChord{primary, KeyC})
	bind(TextCut, KeyChord{primary, KeyX})
	bind(TextPaste, KeyChord{primary, KeyV})
	bind(TextUndo, KeyChord{primary, KeyZ})
	bind(TextRedo, KeyChord{primary | Shift, KeyZ}, KeyChord{primary, KeyY})

	return km
}

// TextBindings returns the canonical key chords for action in style s,
// with the primary binding first and alternates following.
func (s KeyStyle) TextBindings(action TextAction) []KeyChord {
	if action <= TextActionNone || action >= textActionCount {
		return nil
	}
	return slices.Clone(textKeymaps[s].byAction[action])
}

// TextAction resolves a key press into the standard text-editing action it
// invokes in style s, and whether Shift extends the selection.
func (s KeyStyle) TextAction(mods Modifiers, key Key) (action TextAction, extend bool) {
	byChord := textKeymaps[s].byChord
	if a, ok := byChord[KeyChord{Mods: mods, Key: key}]; ok {
		return a, false
	}
	if mods&Shift != 0 {
		if a, ok := byChord[KeyChord{Mods: mods &^ Shift, Key: key}]; ok {
			if a.IsMotion() {
				return a, true
			}
			// Shift held while pressing bare Backspace or Delete still deletes.
			if mods == Shift && (a == TextDeleteBackward || a == TextDeleteForward) {
				return a, false
			}
		}
	}
	return TextActionNone, false
}
