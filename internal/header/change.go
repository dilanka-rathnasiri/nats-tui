package header

import (
	"fmt"

	"github.com/dilanka-rathnasiri/nats-tui/internal/common"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func changeHeaderText(statusText *tview.TextView, activePage common.PageName) {
	text := " Nats-Tui - " + string(activePage)
	statusText.SetText(text)
}

func changeStatus(statusText *tview.TextView, status common.Status) {
	var icon string
	var textColor tcell.Color

	switch status {
	case common.ConnectionStatusDisconnected:
		icon = "○"
		textColor = tcell.ColorRed
	case common.ConnectionStatusConnected:
		icon = "●"
		textColor = tcell.ColorGreen
	}

	text := fmt.Sprintf("%s %s ", icon, status)
	statusText.SetText(text).SetTextColor(textColor)
}
