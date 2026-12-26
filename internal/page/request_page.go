package page

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/service"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetRequestPage(state *store.Session) *tview.Flex {
	header := tview.NewTextView().
		SetText("Request page").
		SetTextAlign(tview.AlignCenter)

	subject := ""
	msg := ""

	replyText := tview.NewTextView().
		SetText("Replied with: ")

	form := tview.NewForm().
		AddInputField("Subject", "", 0, nil, func(text string) {
			subject = text
		}).
		AddInputField("Message", "", 0, nil, func(text string) {
			msg = text
		}).
		AddButton("Request", func() {
			if state.NatsConn == nil {
				slog.Error("Nats connection is nil")
				return
			}
			reply, err := service.RequestMsgToSubject(state.NatsConn, subject, msg)
			if err != nil {
				slog.Error("Error in sending a message", "subject", subject, "message", msg, "err", err)
			}
			replyText.SetText("Replied with: " + reply)
		})

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(form, 0, 1, true).
		AddItem(replyText, 1, 0, false)
}
