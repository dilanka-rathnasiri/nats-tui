package store

import (
	"github.com/dilanka-rathnasiri/nats-tui/internal/common"
	"github.com/nats-io/nats.go"
	"github.com/rivo/tview"
)

type Session struct {
	CurrentPage     common.PageName
	SetCurrentPage  func(common.PageName)
	NatsUrl         string
	NatsConn        *nats.Conn
	QueueUpdateDraw func(func()) *tview.Application
	ChangeFooterFn  common.ChangeFooterFn
}
