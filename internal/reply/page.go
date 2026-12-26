package reply

import (
	"fmt"
	"strings"

	"github.com/dilanka-rathnasiri/nats-tui/internal/session"
	"github.com/dilanka-rathnasiri/nats-tui/internal/ui"
	"github.com/nats-io/nats.go"
	"github.com/rivo/tview"
)

const PageName session.PageName = "page-reply"

func Page(state *session.Session) *tview.Flex {
	subject := ""
	replyMsg := ""
	var activeSub *nats.Subscription

	status := ui.NewStatusBanner()
	requestLog := ui.NewMessageLog("Incoming Requests")

	msgHandler := func(msg string) {
		state.QueueUpdateDraw(func() {
			requestLog.Append("", msg)
		})
	}

	form := ui.NewStyledForm("Responder")
	form.AddInputField("Subject", "", 0, nil, func(text string) {
		subject = text
	}).AddInputField("Reply Message", "", 0, nil, func(text string) {
		replyMsg = text
	}).AddButton("Start Reply", func() {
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
		sub, err := Reply(state.NatsConn, trimmedSubject, replyMsg, msgHandler)
		if err != nil {
			status.SetError("Reply setup failed: " + err.Error())
			return
		}
		activeSub = sub
		status.SetSuccess(fmt.Sprintf("Listening & replying on %q", trimmedSubject))
	}).AddButton("Stop", func() {
		if activeSub == nil {
			status.SetInfo("No active responder.")
			return
		}
		subName := activeSub.Subject
		if err := activeSub.Unsubscribe(); err != nil {
			status.SetError("Stop failed: " + err.Error())
			return
		}
		activeSub = nil
		status.SetWarning(fmt.Sprintf("Stopped replying on %q", subName))
	}).AddButton("Clear Log", func() {
		requestLog.Clear()
	})

	body := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(form, 11, 0, true).
		AddItem(status.View, ui.StatusHeight, 0, false).
		AddItem(requestLog.View, 0, 1, false)
	body.SetBorderPadding(0, 0, 1, 1)

	shell := ui.NewPageShell(state, "Reply", "", body)
	return shell.Root
}
