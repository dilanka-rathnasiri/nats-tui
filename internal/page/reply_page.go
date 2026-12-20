package page

import "github.com/rivo/tview"

func GetReplyPage() *tview.Flex {
	header := tview.NewTextView().
		SetText("Reply page").
		SetTextAlign(tview.AlignCenter)

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false)
}
