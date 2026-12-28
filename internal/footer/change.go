package footer

import (
	"github.com/dilanka-rathnasiri/nats-tui/internal/common"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func createFlexWithText(textSlice []string) []*tview.TextView {
	var textViewSlice []*tview.TextView
	for _, t := range textSlice {
		textView := tview.NewTextView().
			SetText(t).
			SetTextAlign(tview.AlignCenter).
			SetTextColor(tcell.ColorWhite)
		textView.SetBackgroundColor(tcell.ColorDarkBlue)
		textViewSlice = append(textViewSlice, textView)
	}
	return textViewSlice
}

func changeFooter(flex *tview.Flex, footerTextViews map[footerType][]*tview.TextView, pageName common.PageName) {
	flex.Clear()
	var textViewSlice []*tview.TextView
	switch pageName {
	case common.PageNameHome:
		textViewSlice = footerTextViews[footerTypeHome]
	default:
		textViewSlice = footerTextViews[footerTypeNoneHome]
	}

	for _, t := range textViewSlice {
		flex.AddItem(t, 0, 1, false)
	}
}
