package page

import "github.com/rivo/tview"

func GetSubscribePage() *tview.Flex {
	header := tview.NewTextView().
		SetText("Subscribe page").
		SetTextAlign(tview.AlignCenter)

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false)
}
