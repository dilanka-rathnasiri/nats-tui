package header

import (
	"github.com/dilanka-rathnasiri/nats-tui/internal/common"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func GetPage() (*tview.Flex, common.ChangeHeaderTextFn, common.ChangeStatusFn) {
	// header text
	headerText := tview.NewTextView()
	headerText.SetBackgroundColor(tcell.ColorDarkBlue)
	changeHeaderText(headerText, common.PageNameHome)
	changeHeaderTextFn := common.ChangeHeaderTextFn(func(pageName common.PageName) {
		changeHeaderText(headerText, pageName)
	})

	// status indicator
	statusText := tview.NewTextView().
		SetTextAlign(tview.AlignRight)
	statusText.SetBackgroundColor(tcell.ColorDarkBlue)
	changeStatus(statusText, common.ConnectionStatusDisconnected)
	changeStatusFn := common.ChangeStatusFn(func(status common.Status) {
		changeStatus(statusText, status)
	})

	columnFlex := tview.NewFlex().
		AddItem(headerText, 0, 1, false).
		AddItem(statusText, 0, 1, false).
		SetDirection(tview.FlexColumn)

	return columnFlex, changeHeaderTextFn, changeStatusFn
}
