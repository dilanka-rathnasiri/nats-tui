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

	state := store.State{
		SetCurrentPage: func(pageName constant.PageName) {
			pages.SwitchToPage(string(pageName))
		},
	}

	pages.AddPage(string(constant.PageNameInit), page.GetInitPage(&state), true, true).
		AddPage(string(constant.PageNamePublish), page.GetPublishPage(), true, false).
		AddPage(string(constant.PageNameSubscribe), page.GetSubscribePage(), true, false).
		AddPage(string(constant.PageNameRequest), page.GetRequestPage(), true, false).
		AddPage(string(constant.PageNameReply), page.GetReplyPage(), true, false)

	app := tview.NewApplication().SetRoot(pages, true)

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

	if err := app.Run(); err != nil {
		slog.Error("Error in start app", "error", err)
	}
}
