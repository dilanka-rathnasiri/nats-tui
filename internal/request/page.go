package request

import (
	"fmt"
	"strings"
	"time"

	"github.com/dilanka-rathnasiri/nats-tui/internal/session"
	"github.com/dilanka-rathnasiri/nats-tui/internal/ui"
	"github.com/rivo/tview"
)

const PageName session.PageName = "page-request"

func Page(state *session.Session) *tview.Flex {
	subject := ""
	msg := ""

	status := ui.NewStatusBanner()
	history := ui.NewMessageLog("Request / Reply History")

	form := ui.NewStyledForm("Send Request")
	form.AddInputField("Subject", "", 0, nil, func(text string) {
		subject = text
	}).AddInputField("Message", "", 0, nil, func(text string) {
		msg = text
	}).AddButton("Request", func() {
		if state.NatsConn == nil || !state.NatsConn.IsConnected() {
			status.SetError("Not connected to NATS. Configure connection first.")
			return
		}
		trimmedSubject := strings.TrimSpace(subject)
		if trimmedSubject == "" {
			status.SetWarning("Subject cannot be empty.")
			return
		}
		payload := msg
		status.SetInfo(fmt.Sprintf("Sending request to %q...", trimmedSubject))

		go func() {
			start := time.Now()
			reply, err := Request(state.NatsConn, trimmedSubject, payload)
			elapsed := time.Since(start).Round(time.Millisecond)

			state.QueueUpdateDraw(func() {
				if err != nil {
					status.SetError(fmt.Sprintf("Request failed (%s): %s", elapsed, err.Error()))
					history.AppendPair(
						fmt.Sprintf("REQ %s ->", trimmedSubject), payload,
						fmt.Sprintf("ERR %s <-", trimmedSubject), err.Error(),
					)
					return
				}
				status.SetSuccess(fmt.Sprintf("Reply received in %s (%d bytes)", elapsed, len(reply)))
				history.AppendPair(
					fmt.Sprintf("REQ %s ->", trimmedSubject), payload,
					fmt.Sprintf("REP %s <-", trimmedSubject), reply,
				)
			})
		}()
	}).AddButton("Clear Log", func() {
		history.Clear()
	})

	body := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(form, 11, 0, true).
		AddItem(status.View, ui.StatusHeight, 0, false).
		AddItem(history.View, 0, 1, false)
	body.SetBorderPadding(0, 0, 1, 1)

	shell := ui.NewPageShell(state, "Request", "", body)
	return shell.Root
}
