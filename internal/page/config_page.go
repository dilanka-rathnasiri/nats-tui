package page

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/common"
	"github.com/dilanka-rathnasiri/nats-tui/internal/connection"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetConfigPage(state *store.Session, ChangeStatusFn common.ChangeStatusFn) *tview.Flex {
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
		AddButton("Connect", func() {
			natsUrl := "nats://" + host + ":" + port
			state.NatsUrl = natsUrl
			urlText.SetText("Nats url: " + natsUrl)

			conn, err := connection.ConnectToNats(natsUrl)
			if err != nil {
				slog.Error("Error when connecting to nats", "natsUrl", natsUrl, "error", err)
				return
			}

			state.NatsConn = conn
			ChangeStatusFn(common.ConnectionStatusConnected)
		})

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(form, 0, 1, true).
		AddItem(urlText, 1, 0, false)
}
