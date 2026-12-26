package publish

import (
	"fmt"
	"strings"

	"github.com/dilanka-rathnasiri/nats-tui/internal/session"
	"github.com/dilanka-rathnasiri/nats-tui/internal/ui"
	"github.com/rivo/tview"
)

const PageName session.PageName = "page-publish-123"

func Page(state *session.Session) *tview.Flex {
	subject := ""
	msg := ""
	status := ui.NewStatusBanner()

	var form *tview.Form
	form = ui.NewStyledForm("Publish Message")
	form.AddInputField("Subject", "", 0, nil, func(text string) {
		subject = text
	}).AddInputField("Message", "", 0, nil, func(text string) {
		msg = text
	}).AddButton("Publish", func() {
		if state.NatsConn == nil || !state.NatsConn.IsConnected() {
			status.SetError("Not connected to NATS. Configure connection first.")
			return
		}
		trimmedSubject := strings.TrimSpace(subject)
		if trimmedSubject == "" {
			status.SetWarning("Subject cannot be empty.")
			return
		}
		if err := Publish(state.NatsConn, trimmedSubject, msg); err != nil {
			status.SetError("Publish failed: " + err.Error())
			return
		}
		status.SetSuccess(fmt.Sprintf("Published to %q (%d bytes)", trimmedSubject, len(msg)))
	}).AddButton("Clear", func() {
		subject = ""
		msg = ""
		form.GetFormItem(0).(*tview.InputField).SetText("")
		form.GetFormItem(1).(*tview.InputField).SetText("")
		status.Clear()
	})

	content := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(form, 11, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(status.View, ui.StatusHeight, 0, false)

	body := ui.Center(content, 60, 13)
	shell := ui.NewPageShell(
		state,
		"Publish",
		"Esc: Menu  •  Tab/Shift+Tab: Navigate  •  Enter: Submit  •  Ctrl+C: Quit",
		body,
	)

	return shell.Root
}
