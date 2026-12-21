package store

import "github.com/dilanka-rathnasiri/nats-tui/internal/constant"

type State struct {
	SetCurrentPage func(constant.PageName)
	NatsUrl        string
}
