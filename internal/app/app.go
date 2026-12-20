package app

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/page"
	"github.com/rivo/tview"
)

func Run() {
	pages := tview.NewPages().
		AddPage("page-init", page.GetInitPage(), true, true)

	app := tview.NewApplication().SetRoot(pages, true)
	if err := app.Run(); err != nil {
		slog.Error("Error in start app", "error", err)
	}
}
