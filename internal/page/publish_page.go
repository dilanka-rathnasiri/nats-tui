package page

import "github.com/rivo/tview"

func GetPublishPage() *tview.Flex {
	header := tview.NewTextView().
		SetText("Publish page").
		SetTextAlign(tview.AlignCenter)

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false)
}
