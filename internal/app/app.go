package app

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/common"
	"github.com/dilanka-rathnasiri/nats-tui/internal/footer"
	"github.com/dilanka-rathnasiri/nats-tui/internal/header"
	"github.com/dilanka-rathnasiri/nats-tui/internal/page"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func Run() {
	headerFlex, changeHeaderTextFn, changeStatusFn := header.GetPage()
	footerFlex, changeFooterFn := footer.GetPage()
	pages := tview.NewPages()

	// root flex box for the whole app
	rootFlex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(headerFlex, 1, 0, false).
		AddItem(pages, 0, 1, true).
		AddItem(footerFlex, 1, 0, false)

	app := tview.NewApplication().SetRoot(rootFlex, true)

	state := store.Session{
		CurrentPage:     common.PageNameHome,
		QueueUpdateDraw: app.QueueUpdateDraw,
		ChangeFooterFn:  changeFooterFn,
	}
	state.SetCurrentPage = func(pageName common.PageName) {
		state.CurrentPage = pageName
		pages.SwitchToPage(string(pageName))
	}

	pages.SetChangedFunc(func() {
		changeHeaderTextFn(state.CurrentPage)
	})

	pages.AddPage(string(common.PageNameHome), page.GetInitPage(&state), true, true).
		AddPage(string(common.PageNameConfig), page.GetConfigPage(&state, changeStatusFn), true, false)

	otherPageMappings := map[common.PageName]func(*store.Session) *tview.Flex{
		common.PageNamePublish:   page.GetPublishPage,
		common.PageNameSubscribe: page.GetSubscribePage,
		common.PageNameRequest:   page.GetRequestPage,
		common.PageNameReply:     page.GetReplyPage,
	}

	for p, f := range otherPageMappings {
		pages.AddPage(string(p), f(&state), true, false)
	}

	// global routing
	pages.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			state.SetCurrentPage(common.PageNameHome)
			state.ChangeFooterFn(common.PageNameHome)
			return nil
		case tcell.KeyCtrlC:
			app.Stop()
			return nil
		}
		return event
	})

	// this is blocking one
	if err := app.Run(); err != nil {
		slog.Error("Error in start app", "error", err)
	}
}
