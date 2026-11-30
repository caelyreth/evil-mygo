package ui

import "testing"

func TestKeyNamesAreUniqueAndInvertible(t *testing.T) {
	seen := make(map[string]Key, len(keyNameByKey))
	for raw := KeyEnter; raw <= KeyForward; raw++ {
		gotName, ok := raw.Name()
		if !ok || gotName == "" {
			t.Fatalf("Key(%d).Name() = %q, %v", raw, gotName, ok)
		}
		if prev, dup := seen[gotName]; dup {
			t.Fatalf("duplicate key name %q for %v and %v", gotName, prev, raw)
		}
		seen[gotName] = raw
		gotKey, ok := KeyNamed(gotName)
		if !ok || gotKey != raw {
			t.Fatalf("KeyNamed(%q) = %v, %v; want %v, true", gotName, gotKey, ok, raw)
		}
	}
	if name, ok := KeyUnknown.Name(); ok || name != "" {
		t.Fatalf("KeyUnknown.Name() = %q, %v; want empty, false", name, ok)
	}
	if _, ok := KeyNamed("not-a-key"); ok {
		t.Fatal("KeyNamed accepted an unknown key name")
	}
}

func TestTextBindingsRoundTripAndAreDisjoint(t *testing.T) {
	for _, style := range []KeyStyle{KeyStyleMac, KeyStyleStandard} {
		seen := make(map[KeyChord]TextAction)
		for action := TextActionNone + 1; action < textActionCount; action++ {
			for _, chord := range style.TextBindings(action) {
				if prev, dup := seen[chord]; dup {
					t.Fatalf("style %d: chord %+v bound to both %d and %d", style, chord, prev, action)
				}
				seen[chord] = action
				got, extend := style.TextAction(chord.Mods, chord.Key)
				if got != action || extend {
					t.Errorf("style %d: TextAction(%+v) = (%d, %v), want (%d, false)", style, chord, got, extend, action)
				}
				if action.IsMotion() && chord.Mods&Shift == 0 {
					gotExt, ext := style.TextAction(chord.Mods|Shift, chord.Key)
					if gotExt != action || !ext {
						t.Errorf("style %d: Shift+%+v = (%d, %v), want (%d, true)", style, chord, gotExt, ext, action)
					}
				}
			}
		}
	}
}

func TestTextActionPlatformConventions(t *testing.T) {
	cases := []struct {
		style  KeyStyle
		mods   Modifiers
		key    Key
		action TextAction
		extend bool
	}{
		// Home/End move to line start/end on both Mac and Standard.
		{KeyStyleStandard, 0, KeyHome, TextMoveLineStart, false},
		{KeyStyleStandard, 0, KeyEnd, TextMoveLineEnd, false},
		{KeyStyleStandard, Shift, KeyHome, TextMoveLineStart, true},
		{KeyStyleStandard, Shift, KeyEnd, TextMoveLineEnd, true},
		{KeyStyleMac, 0, KeyHome, TextMoveLineStart, false},
		{KeyStyleMac, 0, KeyEnd, TextMoveLineEnd, false},
		{KeyStyleMac, Shift, KeyHome, TextMoveLineStart, true},
		{KeyStyleMac, Shift, KeyEnd, TextMoveLineEnd, true},

		// Ctrl+Home/End move to document start/end on both Mac and Standard.
		{KeyStyleStandard, Ctrl, KeyHome, TextMoveDocStart, false},
		{KeyStyleStandard, Ctrl, KeyEnd, TextMoveDocEnd, false},
		{KeyStyleStandard, Ctrl | Shift, KeyHome, TextMoveDocStart, true},
		{KeyStyleStandard, Ctrl | Shift, KeyEnd, TextMoveDocEnd, true},
		{KeyStyleMac, Ctrl, KeyHome, TextMoveDocStart, false},
		{KeyStyleMac, Ctrl, KeyEnd, TextMoveDocEnd, false},
		{KeyStyleMac, Ctrl | Shift, KeyHome, TextMoveDocStart, true},
		{KeyStyleMac, Ctrl | Shift, KeyEnd, TextMoveDocEnd, true},

		// Mac Command+arrow and Option+arrow vs Standard Ctrl+arrow.
		{KeyStyleMac, Super, KeyLeft, TextMoveLineStart, false},
		{KeyStyleMac, Super, KeyRight, TextMoveLineEnd, false},
		{KeyStyleMac, Super, KeyUp, TextMoveDocStart, false},
		{KeyStyleMac, Super, KeyDown, TextMoveDocEnd, false},
		{KeyStyleMac, Alt, KeyLeft, TextMoveWordLeft, false},
		{KeyStyleMac, Alt, KeyRight, TextMoveWordRight, false},
		{KeyStyleMac, Alt, KeyUp, TextMoveParagraphUp, false},
		{KeyStyleMac, Alt, KeyDown, TextMoveParagraphDown, false},
		{KeyStyleMac, Alt, KeyPageUp, TextMovePageUp, false},
		{KeyStyleMac, Alt, KeyPageDown, TextMovePageDown, false},
		{KeyStyleMac, Alt | Shift, KeyPageUp, TextMovePageUp, true},
		{KeyStyleMac, Alt | Shift, KeyPageDown, TextMovePageDown, true},
		{KeyStyleStandard, Ctrl, KeyLeft, TextMoveWordLeft, false},
		{KeyStyleStandard, Ctrl, KeyRight, TextMoveWordRight, false},
		{KeyStyleStandard, Ctrl, KeyUp, TextMoveParagraphUp, false},
		{KeyStyleStandard, Ctrl, KeyDown, TextMoveParagraphDown, false},

		// Deletion conventions.
		{KeyStyleStandard, Shift, KeyBackspace, TextDeleteBackward, false},
		{KeyStyleStandard, Shift, KeyDelete, TextDeleteForward, false},
		{KeyStyleStandard, Ctrl, KeyBackspace, TextDeleteWordBackward, false},
		{KeyStyleStandard, Ctrl, KeyDelete, TextDeleteWordForward, false},
		{KeyStyleStandard, Ctrl | Shift, KeyBackspace, TextDeleteLineStart, false},
		{KeyStyleStandard, Ctrl | Shift, KeyDelete, TextDeleteLineEnd, false},
		{KeyStyleMac, Alt, KeyBackspace, TextDeleteWordBackward, false},
		{KeyStyleMac, Alt, KeyDelete, TextDeleteWordForward, false},
		{KeyStyleMac, Super, KeyBackspace, TextDeleteLineStart, false},
		{KeyStyleMac, Super, KeyDelete, TextDeleteLineEnd, false},
		{KeyStyleMac, Ctrl, KeyK, TextDeleteParagraphEnd, false},

		// Line breaks & edit commands.
		{KeyStyleStandard, 0, KeyEnter, TextInsertNewline, false},
		{KeyStyleStandard, Shift, KeyEnter, TextInsertSoftBreak, false},
		{KeyStyleStandard, Ctrl, KeyZ, TextUndo, false},
		{KeyStyleStandard, Ctrl | Shift, KeyZ, TextRedo, false},
		{KeyStyleStandard, Ctrl, KeyY, TextRedo, false},
		{KeyStyleMac, Super, KeyZ, TextUndo, false},
		{KeyStyleMac, Super | Shift, KeyZ, TextRedo, false},

		// Non-editor chords must NOT be claimed.
		{KeyStyleStandard, Alt, KeyLeft, TextActionNone, false},
		{KeyStyleStandard, Alt, KeyRight, TextActionNone, false},
		{KeyStyleStandard, Alt, KeyHome, TextActionNone, false},
		{KeyStyleStandard, Alt, KeyPageUp, TextActionNone, false},
		{KeyStyleStandard, Alt, KeyPageDown, TextActionNone, false},
		{KeyStyleStandard, Super, KeyLeft, TextActionNone, false},
		{KeyStyleStandard, Ctrl, KeyPageUp, TextActionNone, false},
		{KeyStyleMac, Ctrl, KeyPageUp, TextActionNone, false},
		{KeyStyleMac, Ctrl | Shift, KeyK, TextActionNone, false},
		{KeyStyleMac, Ctrl, KeyBackspace, TextActionNone, false},
	}
	for _, tc := range cases {
		gotAction, gotExtend := tc.style.TextAction(tc.mods, tc.key)
		if gotAction != tc.action || gotExtend != tc.extend {
			t.Errorf("style=%d TextAction(%v, %v) = (%d, %v), want (%d, %v)",
				tc.style, tc.mods, tc.key, gotAction, gotExtend, tc.action, tc.extend)
		}
	}
}

func TestTextAreaParagraphAndLineDeletionKeys(t *testing.T) {
	s := "first line\nsecond line"
	tt := coreNewTester(func(c *context) { coreTextArea(c, &s).Size(300, 200).Label("Area") }, 320, 240)
	tt.Click("Area")
	ed := textAreaState(tt).editor

	tt.Key(Ctrl, KeyEnd)
	if ed.caret != len(s) {
		t.Fatalf("Ctrl+End put caret at %d, want %d", ed.caret, len(s))
	}
	wordMod := DefaultKeyStyle.WordModifier()
	tt.Key(wordMod, KeyUp)
	if ed.caret != len("first line\n") {
		t.Fatalf("paragraph up #1 put caret at %d, want %d", ed.caret, len("first line\n"))
	}
	tt.Key(wordMod, KeyUp)
	if ed.caret != 0 {
		t.Fatalf("paragraph up #2 put caret at %d, want 0", ed.caret)
	}
	delEnd := DefaultKeyStyle.TextBindings(TextDeleteLineEnd)[0]
	tt.Key(delEnd.Mods, delEnd.Key)
	if s != "\nsecond line" {
		t.Fatalf("delete to line end gave %q, want %q", s, "\nsecond line")
	}
	tt.Key(Ctrl, KeyEnd)
	delStart := DefaultKeyStyle.TextBindings(TextDeleteLineStart)[0]
	tt.Key(delStart.Mods, delStart.Key)
	if s != "\n" {
		t.Fatalf("delete to line start gave %q, want %q", s, "\n")
	}
}

func TestEditorDoesNotStealUnrelatedModifiedNavigationKeys(t *testing.T) {
	s := "hello"
	ctrlPageUp := 0
	altHome := 0
	tt := coreNewTester(func(c *context) {
		if c.Shortcut(Ctrl, KeyPageUp) {
			ctrlPageUp++
		}
		if c.Shortcut(Alt, KeyHome) {
			altHome++
		}
		coreTextArea(c, &s).Size(200, 100).AutoFocus().Label("Area")
	}, 240, 140)
	tt.Key(Ctrl, KeyPageUp)
	tt.Key(Alt, KeyHome)
	if ctrlPageUp != 1 || altHome != 1 {
		t.Fatalf("window shortcuts saw Ctrl+PageUp=%d Alt+Home=%d, want 1, 1", ctrlPageUp, altHome)
	}
}
