package page

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/constant"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetInitPage(state *store.State) *tview.Flex {
	header := tview.NewTextView().
		SetText("Nats TUI").
		SetTextAlign(tview.AlignCenter)

	pageNamesText := []string{
		"Config",
		"Publish",
		"Subscribe",
		"Request",
		"Reply",
	}

	list := tview.NewList()

	for _, t := range pageNamesText {
		list.AddItem(t, "", 0, nil)
	}

	list.SetSelectedFunc(func(i int, s1, s2 string, r rune) {
		switch i {
		case 0:
			state.SetCurrentPage(constant.PageNameConfig)
		case 1:
			state.SetCurrentPage(constant.PageNamePublish)
		case 2:
			state.SetCurrentPage(constant.PageNameSubscribe)
		case 3:
			state.SetCurrentPage(constant.PageNameRequest)
		case 4:
			state.SetCurrentPage(constant.PageNameReply)
		default:
			slog.Error("Invalid index", "i", i)
		}
	})

	flexList := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(nil, 0, 1, false).
		AddItem(list, 0, 1, true).
		AddItem(nil, 0, 1, false)

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(flexList, 0, 1, true)
}
