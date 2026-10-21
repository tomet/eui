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
	area     geo.Area
	pages    []*Page
	pageAnim *Animation
}

func newLayer() *layer {
	return &layer{}
}

func (l *layer) draw(c *Canvas, area geo.Area) {
	l.area = area

	rightPage := l.topPage()
	leftPage := l.prevPage()

	if !l.pageAnim.IsDone() && leftPage != nil {
		leftArea := area.MoveLeft(area.W * l.pageAnim.Progress())
		leftPage.draw(c, leftArea)
		rightPage.draw(c, area.MoveRightOf(leftArea))
	} else {
		rightPage.draw(c, area)
	}

}

func (l *layer) handleEvent(event evt.Event) {
	if l.pageAnim.IsDone() {
		l.pageAnim = nil
		l.topPage().handleEvent(event)
	}
}

func (l *layer) pushPage(page *Page) {
	if len(l.pages) > 0 {
		l.pageAnim = AnimConfig().
			OnDone(func() {
				l.topPage().sendReleaseEvents()
			}).Start()
	}
	l.pages = append(l.pages, page)
}

func (l *layer) topPage() *Page {
	if len(l.pages) == 0 {
		return nil
	}
	return l.pages[len(l.pages)-1]
}

func (l *layer) prevPage() *Page {
	if len(l.pages) > 1 {
		return l.pages[len(l.pages)-2]
	}
	return nil
}

func (l *layer) popPage() {
	page := l.topPage()
	l.pageAnim = AnimConfig().
		SetReverse(true).
		OnDone(func() {
			l.pages = l.pages[:len(l.pages)-1]
			page.quit()
			l.topPage().sendReleaseEvents()
			App().updateTitleBar()
			App().RequestUpdate().RequestRedraw()
		}).
		Start()
}
