package page

import "github.com/rivo/tview"

func GetRequestPage() *tview.Flex {
	header := tview.NewTextView().
		SetText("Request page").
		SetTextAlign(tview.AlignCenter)

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false)
}
