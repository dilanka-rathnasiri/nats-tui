package subscribe

import (
	"fmt"
	"strings"

	"github.com/dilanka-rathnasiri/nats-tui/internal/session"
	"github.com/dilanka-rathnasiri/nats-tui/internal/ui"
	"github.com/nats-io/nats.go"
	"github.com/rivo/tview"
)

const PageName session.PageName = "page-subscribe"

func Page(state *session.Session) *tview.Flex {
	subject := ""
	var activeSub *nats.Subscription

	status := ui.NewStatusBanner()
	msgLog := ui.NewMessageLog("Received Messages")

	msgHandler := func(msg string) {
		state.QueueUpdateDraw(func() {
			msgLog.Append("", msg)
		})
	}

	form := ui.NewStyledForm("Subscription")
	form.AddInputField("Subject", "", 0, nil, func(text string) {
		subject = text
	}).AddButton("Subscribe", func() {
		if state.NatsConn == nil || !state.NatsConn.IsConnected() {
			status.SetError("Not connected to NATS. Configure connection first.")
			return
		}
		trimmedSubject := strings.TrimSpace(subject)
		if trimmedSubject == "" {
			status.SetWarning("Subject cannot be empty.")
			return
		}
		if activeSub != nil {
			_ = activeSub.Unsubscribe()
			activeSub = nil
		}
		sub, err := Subscribe(state.NatsConn, trimmedSubject, msgHandler)
		if err != nil {
			status.SetError("Subscribe failed: " + err.Error())
			return
		}
		activeSub = sub
		status.SetSuccess(fmt.Sprintf("Subscribed to %q", trimmedSubject))
	}).AddButton("Unsubscribe", func() {
		if activeSub == nil {
			status.SetInfo("No active subscription.")
			return
		}
		subName := activeSub.Subject
		if err := activeSub.Unsubscribe(); err != nil {
			status.SetError("Unsubscribe failed: " + err.Error())
			return
		}
		activeSub = nil
		status.SetWarning(fmt.Sprintf("Unsubscribed from %q", subName))
	}).AddButton("Clear Log", func() {
		msgLog.Clear()
	})

	body := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(form, 9, 0, true).
		AddItem(status.View, ui.StatusHeight, 0, false).
		AddItem(msgLog.View, 0, 1, false)
	body.SetBorderPadding(0, 0, 1, 1)

	shell := ui.NewPageShell(state, "Subscribe", "", body)
	return shell.Root
}
