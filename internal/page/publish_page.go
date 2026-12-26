package page

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/service"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetPublishPage(state *store.Session) *tview.Flex {
	header := tview.NewTextView().
		SetText("Publish page").
		SetTextAlign(tview.AlignCenter)

	subject := ""
	msg := ""

	form := tview.NewForm().
		AddInputField("Subject", "", 0, nil, func(text string) {
			subject = text
		}).
		AddInputField("Message", "", 0, nil, func(text string) {
			msg = text
		}).
		AddButton("Publish", func() {
			if state.NatsConn == nil {
				slog.Error("Nats connection is nil")
				return
			}
			if err := service.PublishMsgToSubject(state.NatsConn, subject, msg); err != nil {
				slog.Error("Error in sending a message", "subject", subject, "message", msg, "err", err)
			}
		})

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(form, 0, 1, true)
}
