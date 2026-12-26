package store

import (
	"github.com/dilanka-rathnasiri/nats-tui/internal/constant"
	"github.com/nats-io/nats.go"
	"github.com/rivo/tview"
)

type State struct {
	SetCurrentPage  func(constant.PageName)
	NatsUrl         string
	NatsConn        *nats.Conn
	QueueUpdateDraw func(func()) *tview.Application
}
