package ui

import (
	"github.com/tomet/buttons/evt"
	"github.com/tomet/buttons/geo"
)

type Pager struct {
	pages []Widget

	area geo.Area

	goBack bool
	page   Widget
	target Widget
	anim   *geo.Anim
}

func NewPager() *Pager {
	return &Pager{}
}

func (p *Pager) PreferredSize() (w, h float64) {
	return -1, -1
}

func (p *Pager) Draw(c *Canvas, area geo.Area) {
	p.area = area

	if p.target != nil {
		if !p.anim.IsDone() {
			pageArea := area
			targetArea := area

			offset := p.area.W * p.anim.EasedProgress()

			if p.goBack {
				pageArea.X = offset
				targetArea.X = -(area.W - offset)
			} else {
				pageArea.X = -offset
				targetArea.X = area.W - offset
			}

			p.page.Draw(c, pageArea)
			p.target.Draw(c, targetArea)

			p.anim.Step()

			return
		}

		if p.goBack {
			// PopPage
			p.pages = p.pages[:len(p.pages)-1]
		} else {
			// PushPage
			p.pages = append(p.pages, p.target)
		}

		p.page = p.target
		p.target = nil
		p.anim = nil
		p.goBack = false
	}

	if p.page != nil {
		p.page.Draw(c, area)
	}
}

func (p *Pager) HandleEvent(event evt.Event) {
	if p.target != nil {
		event.Consume()
	} else if p.page != nil {
		p.page.HandleEvent(event)
	}
}

func (p *Pager) PushPage(page Widget) {
	if p.page == nil {
		p.pages = []Widget{page}
		p.page = page
	} else {
		p.target = page
		p.anim = geo.NewAnim()
		p.goBack = false
	}
}

func (p *Pager) TopPage() Widget {
	if len(p.pages) == 0 {
		return nil
	}
	return p.pages[len(p.pages)-1]
}

func (p *Pager) PopPage() {
	if len(p.pages) > 1 {
		p.target = p.pages[len(p.pages)-2]
		p.anim = geo.NewAnim()
		p.goBack = true
	}
}

func (p *Pager) RunPage(page Widget) {
	p.PushPage(page)
	App.RunNewLoop()
	p.PopPage()
}
