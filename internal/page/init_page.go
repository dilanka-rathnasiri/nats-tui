package page

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/common"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetInitPage(state *store.Session) *tview.Flex {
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
		var pageName common.PageName
		switch i {
		case 0:
			pageName = common.PageNameConfig
		case 1:
			pageName = common.PageNamePublish
		case 2:
			pageName = common.PageNameSubscribe
		case 3:
			pageName = common.PageNameRequest
		case 4:
			pageName = common.PageNameReply
		default:
			slog.Error("Invalid index", "i", i)
			return
		}

		state.SetCurrentPage(pageName)
		state.ChangeFooterFn(pageName)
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
