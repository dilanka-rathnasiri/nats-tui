package page

import (
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetReplyPage(state *store.State) *tview.Flex {
	header := tview.NewTextView().
		SetText("Reply page").
		SetTextAlign(tview.AlignCenter)

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false)
}
