package page

import (
	"log/slog"

	"github.com/dilanka-rathnasiri/nats-tui/internal/service"
	"github.com/dilanka-rathnasiri/nats-tui/internal/store"
	"github.com/rivo/tview"
)

func GetReplyPage(state *store.Session) *tview.Flex {
	header := tview.NewTextView().
		SetText("Reply page").
		SetTextAlign(tview.AlignCenter)

	requestMsgText := tview.NewTextView()

	subject := ""
	replyMsg := ""
	requestMsgs := ""

	msgHandler := func(msg string) {
		state.QueueUpdateDraw(func() {
			requestMsgs += "\n" + msg
			requestMsgText.SetText("Requested messages:" + requestMsgs)
		})
	}

	form := tview.NewForm().
		AddInputField("Subject", "", 0, nil, func(text string) {
			subject = text
		}).
		AddInputField("Reply Message", "", 0, nil, func(text string) {
			replyMsg = text
		}).
		AddButton("Reply", func() {
			if state.NatsConn == nil {
				slog.Error("Nats connection is nil")
				return
			}
			if _, err := service.ReplySubject(state.NatsConn, subject, replyMsg, msgHandler); err != nil {
				slog.Error("Error in replying to subject", "subject", subject, "replyMessage", replyMsg, "err", err)
			}
		})

	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(form, 0, 1, true).
		AddItem(requestMsgText, 0, 1, false)
}
