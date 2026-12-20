package page

import "github.com/rivo/tview"

func GetInitPage() *tview.Flex {
	header := tview.NewTextView().
		SetText("Nats TUI").
		SetTextAlign(tview.AlignCenter)

	list := tview.NewList().
		AddItem("Publish", "", 0, nil).
		AddItem("Subscribe", "", 0, nil).
		AddItem("Request", "", 0, nil).
		AddItem("Reply", "", 0, nil)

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
