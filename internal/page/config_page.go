package page

import (
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetConfigPage(state *store.State) *tview.Flex {
	header := tview.NewTextView().
		SetText("Config page").
		SetTextAlign(tview.AlignCenter)

	urlText := tview.NewTextView().
		SetText("Url: ")

	urlInp := tview.NewInputField()

	urlFlex := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(urlText, 0, 1, false).
		AddItem(urlInp, 0, 1, true)

	portText := tview.NewTextView().
		SetText("Port: ")

	portInp := tview.NewInputField()

	portFlex := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(portText, 0, 1, false).
		AddItem(portInp, 0, 1, false)

	btn := tview.NewButton("Save")

	btnFlex := tview.NewFlex().
		AddItem(nil, 0, 2, false).
		AddItem(btn, 0, 1, false).
		AddItem(nil, 0, 2, false)

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(urlFlex, 0, 1, true).
		AddItem(portFlex, 0, 1, false).
		AddItem(btnFlex, 1, 0, false)
}
