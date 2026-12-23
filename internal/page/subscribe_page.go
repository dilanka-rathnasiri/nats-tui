package page

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/service"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetSubscribePage(state *store.State) *tview.Flex {
	header := tview.NewTextView().
		SetText("Subscribe page").
		SetTextAlign(tview.AlignCenter)

	msgText := tview.NewTextView()

	subject := ""
	receivedMsgs := ""

	msgHandler := func(msg string) {
		state.QueueUpdateDraw(func() {
			receivedMsgs += "\n" + msg
			msgText.SetText("Received messages:" + receivedMsgs)
		})
	}

	form := tview.NewForm().
		AddInputField("Subject", "", 0, nil, func(text string) {
			subject = text
		}).
		AddButton("Subscribe", func() {
			if state.NatsConn == nil {
				slog.Error("Nats connection is nil")
				return
			}

			_, err := service.SubscribeSubject(state.NatsConn, subject, msgHandler)
			if err != nil {
				slog.Error("Error in subscribing to subject", "subject", subject, "err", err)
				return
			}
		})

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(form, 0, 1, true).
		AddItem(msgText, 0, 1, false)
}
