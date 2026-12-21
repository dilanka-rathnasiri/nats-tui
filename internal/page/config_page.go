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
		SetText("Nats url: " + state.NatsUrl).
		SetTextAlign(tview.AlignCenter)

	host := ""
	port := ""

	form := tview.NewForm().
		AddInputField("Host", "", 0, nil, func(text string) {
			host = text
		}).
		AddInputField("Port", "", 0, nil, func(text string) {
			port = text
		}).
		AddButton("Save", func() {
			natsUrl := "nats://" + host + ":" + port
			state.NatsUrl = natsUrl
			urlText.SetText("Nats url: " + natsUrl)
		})

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(form, 0, 1, true).
		AddItem(urlText, 1, 0, false)
}
