package app

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/constant"
	"github.com/dilanka-rathnasiri/nats-tui/internal/page"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func Run() {
	pages := tview.NewPages()
	app := tview.NewApplication().SetRoot(pages, true)

	state := store.State{
		SetCurrentPage: func(pageName constant.PageName) {
			pages.SwitchToPage(string(pageName))
		},
		QueueUpdateDraw: app.QueueUpdateDraw,
	}

	pages.AddPage(string(constant.PageNameInit), page.GetInitPage(&state), true, true)

	otherPageMappings := map[constant.PageName]func(*store.State) *tview.Flex{
		constant.PageNameConfig:    page.GetConfigPage,
		constant.PageNamePublish:   page.GetPublishPage,
		constant.PageNameSubscribe: page.GetSubscribePage,
		constant.PageNameRequest:   page.GetRequestPage,
		constant.PageNameReply:     page.GetReplyPage,
	}

	for p, f := range otherPageMappings {
		pages.AddPage(string(p), f(&state), true, false)
	}

	// global routing
	pages.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			state.SetCurrentPage(constant.PageNameInit)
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
