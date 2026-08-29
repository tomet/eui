package ui

type editLine struct {
	number int
	bol    int
	chars  []rune
}

func (l *editLine) eol() int {
	return l.bol + len(l.chars)
}
