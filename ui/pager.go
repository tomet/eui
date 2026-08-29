package ui

import (
	"github.com/tomet/eui/evt"
	"github.com/tomet/eui/geo"
)

type Pager struct {
	pages []Widget

	area geo.Area

	goBack          bool
	page            Widget
	target          Widget
	anim            *geo.Anim
	
	// Buttons, die zum Wechseln der Page führen bekommen
	// das Button-Pressed-Event, jedoch KEIN Button-Released-Event mehr,
	// da die Page nicht mehr im Widget-Tree ist. Deshalb wird nach wechseln der
	// Page immer in der neuen Page zuerst ein Left+Right-Button-Released Event gesandt.
	buttonsReleased bool

	onPushed func()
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
		if !p.buttonsReleased {
			p.buttonsReleased = true
			p.page.HandleEvent(&evt.ButtonEvent{
				Button: evt.LeftButton,
				State:  evt.Released,
			})
			p.page.HandleEvent(&evt.ButtonEvent{
				Button: evt.RightButton,
				State:  evt.Released,
			})
		}
		
		if p.onPushed != nil {
			cb := p.onPushed
			p.onPushed = nil
			cb()
		}
		p.page.HandleEvent(event)
	}
}

func (p *Pager) PushPage(page Widget) {
	if p.page == nil {
		p.pages = []Widget{page}
		p.buttonsReleased = false
		p.page = page
	} else {
		p.target = page
		p.buttonsReleased = false
		p.anim = geo.NewAnim()
		p.goBack = false
	}
}

func (p *Pager) PushPageWithCallback(page Widget, cb func()) {
	if p.page == nil {
		p.pages = []Widget{page}
		p.buttonsReleased = false
		p.page = page
		cb()
	} else {
		p.target = page
		p.buttonsReleased = false
		p.anim = geo.NewAnim()
		p.onPushed = cb
		p.goBack = false
	}
}

func (p *Pager) TopPage() Widget {
	return p.page
}

func (p *Pager) PopPage() {
	if len(p.pages) > 1 {
		p.target = p.pages[len(p.pages)-2]
		p.buttonsReleased = false
		p.anim = geo.NewAnim()
		p.goBack = true
	}
}

func (p *Pager) RunPage(page Widget) {
	p.PushPage(page)
	App.RunNewLoop()
	p.PopPage()
}

func (p *Pager) RunPageWithCallback(page Widget, cb func()) {
	p.PushPageWithCallback(page, cb)
	App.RunNewLoop()
	p.PopPage()
}
