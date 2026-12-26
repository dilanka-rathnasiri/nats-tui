package home

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/session"
	"github.com/dilanka-rathnasiri/nats-tui/internal/ui"
	"github.com/rivo/tview"
)

const PageName session.PageName = "page-init"

type Item struct {
	Label       string
	Description string
	PageName    session.PageName
}

func Page(state *session.Session, items []Item) *tview.Flex {
	list := tview.NewList().
		ShowSecondaryText(true).
		SetMainTextColor(ui.ColorText).
		SetSecondaryTextColor(ui.ColorMuted).
		SetSelectedBackgroundColor(ui.ColorButtonBg).
		SetSelectedTextColor(ui.ColorText)

	list.SetBorder(true).
		SetTitle(" Actions").
		SetTitleColor(ui.ColorPrimary).
		SetBorderColor(ui.ColorBorder).
		SetBorderPadding(1, 1, 2, 2)

	for _, item := range items {
		list.AddItem(item.Label, item.Description, 0, nil)
	}

	list.SetSelectedFunc(func(i int, s1, s2 string, r rune) {
		if i < 0 || i >= len(items) {
			slog.Error("Invalid menu index", "i", i)
			return
		}
		state.SetCurrentPage(items[i].PageName)
	})

	body := ui.Center(list, 48, 14)
	shell := ui.NewPageShell(
		state,
		"Home",
		"↑/↓: Navigate  •  Enter: Select  •  Ctrl+C: Quit",
		body,
	)

	return shell.Root
}
