package ui

// Tasten-Kommandos, welche einem bestimmten [Edit] zugeordnet sind.
type EditKeyCmds struct {
	edit *Edit
}

func (e *EditKeyCmds) JumpLeft() {
	e.edit.JumpTo(e.edit.Cursor() - 1)
}

func (e *EditKeyCmds) JumpRight() {
	e.edit.JumpTo(e.edit.Cursor() + 1)
}

func (e *EditKeyCmds) JumpUp() {
	e.edit.JumpToLine(e.edit.CurrentLine() - 1)
}

func (e *EditKeyCmds) JumpDown() {
	e.edit.JumpToLine(e.edit.CurrentLine() + 1)
}

func (e *EditKeyCmds) JumpToEOL() {
	e.edit.JumpTo(e.edit.EOL(e.edit.CurrentLine()))
}

func (e *EditKeyCmds) JumpToBOL() {
	e.edit.JumpTo(e.edit.BOL(e.edit.CurrentLine()))
}

func (e *EditKeyCmds) JumpToIOL() {
	e.edit.JumpTo(e.edit.IOL(e.edit.CurrentLine()))
}

func (e *EditKeyCmds) JumpToBOB() {
	e.edit.JumpTo(0)
}

func (e *EditKeyCmds) JumpToEOB() {
	e.edit.JumpTo(e.edit.EOB())
}

func (e *EditKeyCmds) JumpToNextWord() {
	if pos := e.edit.NextWordPosition(e.edit.Cursor()); pos >= 0 {
		e.edit.JumpTo(pos)
	}
}

func (e *EditKeyCmds) JumpToPrevWord() {
	if pos := e.edit.PrevWordPosition(e.edit.Cursor()); pos >= 0 {
		e.edit.JumpTo(pos)
	}
}

func (e *EditKeyCmds) DeleteToNextWord() {
	if e.edit.readonly {
		return
	}
	cursor := e.edit.Cursor()
	if pos := e.edit.NextWordPosition(cursor); pos >= 0 {
		e.edit.DeleteRange(cursor, pos)
		e.edit.ScrollToCursor()
	}
}

func (e *EditKeyCmds) DeleteToPrevWord() {
	if e.edit.readonly {
		return
	}
	cursor := e.edit.Cursor()
	if pos := e.edit.PrevWordPosition(cursor); pos >= 0 {
		e.edit.DeleteRange(pos, cursor)
		e.edit.ScrollToCursor()
	}
}

func (e *EditKeyCmds) Cancel() {
	e.edit.ClearMark()
}

func (e *EditKeyCmds) SetMark() {
	pos := e.edit.Cursor()
	if e.edit.HasMark() {
		mark := e.edit.Mark()
		e.edit.SetCursor(mark)
		e.edit.SetMark(pos)
	} else {
		e.edit.SetMark(pos)
		e.edit.SetCursor(pos + 1)
		e.edit.ScrollToCursor()
	}
}

func (e *EditKeyCmds) MarkAll() {
	e.edit.MarkAll()
}

func (e *EditKeyCmds) MarkWord() {
	from, exclTo := e.edit.WordRangeAt(e.edit.Cursor())
	if from >= 0 {
		e.edit.SetMark(from)
		e.edit.JumpTo(exclTo)
	}
}

func (e *EditKeyCmds) Backspace() {
	if e.edit.readonly {
		return
	}
	if e.edit.HasMark() {
		e.edit.DeleteRange(e.edit.MarkedRange())
		e.edit.ClearMark()
	} else {
		e.edit.DeleteRange(e.edit.Cursor()-1, e.edit.Cursor())
	}
	e.edit.ScrollToCursor()
}

func (e *EditKeyCmds) Delete() {
	if e.edit.readonly {
		return
	}
	if e.edit.HasMark() {
		e.edit.DeleteRange(e.edit.MarkedRange())
		e.edit.ClearMark()
	} else {
		e.edit.DeleteRange(e.edit.Cursor(), e.edit.Cursor()+1)
	}
	e.edit.ScrollToCursor()
}

func (e *EditKeyCmds) InsertLineBelow() {
	if e.edit.readonly {
		return
	}
	if !e.edit.MaxLinesReached() {
		eol := e.edit.EOL(e.edit.CurrentLine())
		e.edit.InsertAt(eol+1, "\n")
		e.edit.JumpTo(eol + 1)
	}
}

func (e *EditKeyCmds) InsertLineAbove() {
	if e.edit.readonly {
		return
	}
	if !e.edit.MaxLinesReached() {
		bol := e.edit.BOL(e.edit.CurrentLine())
		e.edit.InsertAt(bol, "\n")
		e.edit.JumpTo(bol)
	}
}

func (e *EditKeyCmds) InsertNewLine() {
	if e.edit.readonly {
		return
	}
	if !e.edit.MaxLinesReached() {
		e.edit.Input("\n")
	}
}

func (e *EditKeyCmds) CutToEOL() {
	if e.edit.readonly {
		return
	}
	line := e.edit.CurrentLine()
	eol := e.edit.EOL(line)
	cursor := e.edit.Cursor()
	// Befindet sich der Cursor am Zeilenende?
	if cursor == eol {
		e.edit.DeleteRange(cursor, cursor+1)
	} else {
		e.edit.DeleteRange(cursor, eol)
	}
	e.edit.ScrollToCursor()
}

func (e *EditKeyCmds) CutToBOL() {
	if e.edit.readonly {
		return
	}
	line := e.edit.CurrentLine()
	bol := e.edit.BOL(line)
	cursor := e.edit.Cursor()
	if cursor == bol {
		e.edit.DeleteRange(cursor-1, cursor)
	} else {
		e.edit.DeleteRange(bol, cursor)
	}
	e.edit.ScrollToCursor()
}

func (e *EditKeyCmds) Copy() {
	if e.edit.HasMark() {
		SetClipboardText(e.edit.MarkedText())
		e.edit.ClearMark()
		e.edit.ScrollToCursor()
	}
}

func (e *EditKeyCmds) Paste() {
	if e.edit.readonly {
		return
	}
	if text := GetClipboardText(); text != "" {
		e.edit.Input(text)
	}
}

func (e *EditKeyCmds) Cut() {
	if e.edit.readonly {
		return
	}
	if e.edit.HasMark() {
		SetClipboardText(e.edit.MarkedText())
		e.edit.DeleteRange(e.edit.MarkedRange())
		e.edit.ClearMark()
	}
	e.edit.ScrollToCursor()
}

func (e *EditKeyCmds) CutOrDeleteLine() {
	if e.edit.readonly {
		return
	}
	if e.edit.HasMark() {
		SetClipboardText(e.edit.MarkedText())
		e.edit.DeleteRange(e.edit.MarkedRange())
		e.edit.ClearMark()
	} else {
		line := e.edit.CurrentLine()
		bol, eol := e.edit.LineRange(line)
		SetClipboardText(e.edit.TextRange(bol, eol))
		e.edit.DeleteRange(bol, eol)
	}
	e.edit.ScrollToCursor()
}

func (e *EditKeyCmds) IndentOrFocusNext() {
	if e.edit.TabsEnabled() {
		e.Indent()
	} else {
		App.CurrentPage().FocusNext()
	}
}

func (e *EditKeyCmds) UnIndentOrFocusPrev() {
	if e.edit.TabsEnabled() {
		e.UnIndent()
	} else {
		App.CurrentPage().FocusPrev()
	}
}

func (e *EditKeyCmds) Indent() {
	if e.edit.readonly {
		return
	}
	cursor := e.edit.Cursor()
	iol := e.edit.IOL(e.edit.CurrentLine())
	e.edit.InsertAt(iol, "\t")
	if cursor >= iol {
		e.edit.JumpTo(cursor + 1)
	} else {
		e.edit.JumpTo(iol + 1)
	}
}

func (e *EditKeyCmds) UnIndent() {
	if e.edit.readonly {
		return
	}
	line := e.edit.CurrentLine()
	bol := e.edit.BOL(line)
	iol := e.edit.IOL(line)
	if iol > bol {
		e.edit.DeleteRange(bol, bol+1)
	}
}

func (e *EditKeyCmds) Undo() {
	e.edit.Undo()
}

func (e *EditKeyCmds) Redo() {
	e.edit.Redo()
}
