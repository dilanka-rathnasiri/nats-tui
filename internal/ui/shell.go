package ui

import (
	"fmt"

	"github.com/dilanka-rathnasiri/nats-tui/internal/session"
	"github.com/rivo/tview"
)

type PageShell struct {
	Root        *tview.Flex
	statusBadge *tview.TextView
	state       *session.Session
}

func NewPageShell(state *session.Session, title, footerHints string, body tview.Primitive) *PageShell {
	titleView := tview.NewTextView().
		SetDynamicColors(true).
		SetText(fmt.Sprintf(" [::b]NATS TUI[-] — %s", title))
	titleView.SetBackgroundColor(ColorBgHeader)
	titleView.SetTextColor(ColorText)

	statusBadge := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignRight)
	statusBadge.SetBackgroundColor(ColorBgHeader)

	header := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(titleView, 0, 1, false).
		AddItem(statusBadge, 0, 1, false)
	header.SetBackgroundColor(ColorBgHeader)

	if footerHints == "" {
		footerHints = DefaultFooterHints
	}
	footer := tview.NewTextView().
		SetDynamicColors(true).
		SetText(" " + footerHints)
	footer.SetBackgroundColor(ColorBgHeader)
	footer.SetTextColor(ColorMuted)

	root := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, HeaderHeight, 0, false).
		AddItem(body, 0, 1, true).
		AddItem(footer, FooterHeight, 0, false)

	shell := &PageShell{
		Root:        root,
		statusBadge: statusBadge,
		state:       state,
	}
	shell.RefreshStatus()

	if state.AddStatusListener != nil {
		state.AddStatusListener(shell.RefreshStatus)
	}

	return shell
}

func (s *PageShell) RefreshStatus() {
	if s.state.NatsConn != nil && s.state.NatsConn.IsConnected() {
		s.statusBadge.SetText(fmt.Sprintf("[lightgreen]● Connected[-] (%s) ", s.state.NatsUrl))
	} else {
		s.statusBadge.SetText("[yellow]○ Disconnected[-] ")
	}
}

func CenterHorizontal(item tview.Primitive, width int) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(nil, 0, 1, false).
		AddItem(item, width, 0, true).
		AddItem(nil, 0, 1, false)
}

func Center(item tview.Primitive, width, height int) *tview.Flex {
	centeredRow := CenterHorizontal(item, width)
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(centeredRow, height, 0, true).
		AddItem(nil, 0, 1, false)
}
