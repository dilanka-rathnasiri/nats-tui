package app

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/connection"
	"github.com/dilanka-rathnasiri/nats-tui/internal/home"
	"github.com/dilanka-rathnasiri/nats-tui/internal/publish"
	"github.com/dilanka-rathnasiri/nats-tui/internal/reply"
	"github.com/dilanka-rathnasiri/nats-tui/internal/request"
	"github.com/dilanka-rathnasiri/nats-tui/internal/session"
	"github.com/dilanka-rathnasiri/nats-tui/internal/subscribe"
	"github.com/dilanka-rathnasiri/nats-tui/internal/ui"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func Run() {
	ui.ApplyTheme()

	pages := tview.NewPages()
	application := tview.NewApplication().
		SetRoot(pages, true)

	var statusListeners []func()
	notifyStatus := func() {
		for _, fn := range statusListeners {
			fn()
		}
	}

	state := &session.Session{
		QueueUpdateDraw: func(fn func()) {
			application.QueueUpdateDraw(fn)
		},
		AddStatusListener: func(fn func()) {
			statusListeners = append(statusListeners, fn)
		},
		NotifyStatusChanged: notifyStatus,
	}
	state.SetCurrentPage = func(pageName session.PageName) {
		notifyStatus()
		pages.SwitchToPage(string(pageName))
	}

	pages.AddPage(string(home.PageName), home.Page(state, homeMenu()), true, true)
	pages.AddPage(string(connection.PageName), connection.Page(state), true, false)
	pages.AddPage(string(publish.PageName), publish.Page(state), true, false)
	pages.AddPage(string(subscribe.PageName), subscribe.Page(state), true, false)
	pages.AddPage(string(request.PageName), request.Page(state), true, false)
	pages.AddPage(string(reply.PageName), reply.Page(state), true, false)

	pages.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			state.SetCurrentPage(home.PageName)
			return nil
		case tcell.KeyCtrlC:
			application.Stop()
			return nil
		}
		return event
	})

	if err := application.Run(); err != nil {
		slog.Error("Error in start app", "error", err)
	}
}

func homeMenu() []home.Item {
	return []home.Item{
		{Label: "Config", Description: "Configure & connect to NATS server", PageName: connection.PageName},
		{Label: "Publish", Description: "Send a message to a subject", PageName: publish.PageName},
		{Label: "Subscribe", Description: "Listen for messages on a subject", PageName: subscribe.PageName},
		{Label: "Request", Description: "Send a request and wait for reply", PageName: request.PageName},
		{Label: "Reply", Description: "Auto-reply to incoming requests", PageName: reply.PageName},
	}
}
