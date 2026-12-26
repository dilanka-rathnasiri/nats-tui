package connection

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dilanka-rathnasiri/nats-tui/internal/session"
	"github.com/dilanka-rathnasiri/nats-tui/internal/ui"
	"github.com/rivo/tview"
)

const PageName session.PageName = "page-config"

func Page(state *session.Session) *tview.Flex {
	host := ui.DefaultHost
	port := ui.DefaultPort
	status := ui.NewStatusBanner()

	form := ui.NewStyledForm("Server Connection")
	form.AddInputField("Host", host, 0, nil, func(text string) {
		host = text
	}).AddInputField("Port", port, 0, nil, func(text string) {
		port = text
	}).AddButton("Connect", func() {
		trimmedHost := strings.TrimSpace(host)
		trimmedPort := strings.TrimSpace(port)
		if trimmedHost == "" {
			status.SetWarning("Host cannot be empty.")
			return
		}
		portNum, err := strconv.Atoi(trimmedPort)
		if err != nil || portNum < 1 || portNum > 65535 {
			status.SetWarning("Port must be a number between 1 and 65535.")
			return
		}

		natsUrl := fmt.Sprintf("nats://%s:%d", trimmedHost, portNum)
		status.SetInfo("Connecting to " + natsUrl + "...")

		go func() {
			conn, err := Connect(natsUrl)
			state.QueueUpdateDraw(func() {
				if err != nil {
					status.SetError("Failed to connect: " + err.Error())
					if state.NotifyStatusChanged != nil {
						state.NotifyStatusChanged()
					}
					return
				}
				if state.NatsConn != nil {
					state.NatsConn.Close()
				}
				state.NatsUrl = natsUrl
				state.NatsConn = conn
				status.SetSuccess("Connected to " + natsUrl)
				if state.NotifyStatusChanged != nil {
					state.NotifyStatusChanged()
				}
			})
		}()
	}).AddButton("Disconnect", func() {
		if state.NatsConn == nil {
			status.SetInfo("Already disconnected.")
			return
		}
		state.NatsConn.Close()
		state.NatsConn = nil
		state.NatsUrl = ""
		status.SetWarning("Disconnected from NATS server.")
		if state.NotifyStatusChanged != nil {
			state.NotifyStatusChanged()
		}
	})

	content := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(form, 11, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(status.View, ui.StatusHeight, 0, false)

	body := ui.Center(content, 58, 13)
	shell := ui.NewPageShell(
		state,
		"Config",
		"Esc: Menu  •  Tab/Shift+Tab: Navigate  •  Enter: Submit  •  Ctrl+C: Quit",
		body,
	)

	return shell.Root
}
