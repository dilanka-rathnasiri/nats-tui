package session

import "github.com/nats-io/nats.go"

type PageName string

type Session struct {
	SetCurrentPage      func(PageName)
	NatsUrl             string
	NatsConn            *nats.Conn
	QueueUpdateDraw     func(func())
	AddStatusListener   func(func())
	NotifyStatusChanged func()
}
