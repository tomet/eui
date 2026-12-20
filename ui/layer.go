package ui

import (
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
)

// Ein layer besteht aus ein oder mehreren Pages.
//
// Die layer werden immer übereinander gezeichnet, jedoch nur
// die Top-Page ([layer.TopPage]) des Top-Layers ([Application.TopLayer])
// bekommt Events.
type layer struct {
	area  geo.Area
	pages []*Page
}

func (l *layer) draw(c *Canvas, area geo.Area) {
	l.area = area

	rightPage := l.topPage()
	leftPage := l.prevPage()

	if App.pageAnim.IsRunning() && leftPage != nil {
		leftArea := area.MoveLeft(geo.Round(float64(area.W) * App.pageAnim.Progress()))
		leftPage.draw(c, leftArea)
		rightPage.draw(c, area.MoveRightOf(leftArea))
	} else {
		rightPage.draw(c, area)
	}

}

func (l *layer) handleEvent(event evt.Event) {
	l.topPage().handleEvent(event)
}

func (l *layer) topPage() *Page {
	return l.pages[len(l.pages)-1]
}

func (l *layer) prevPage() *Page {
	if len(l.pages) > 1 {
		return l.pages[len(l.pages)-2]
	}
	return nil
}
