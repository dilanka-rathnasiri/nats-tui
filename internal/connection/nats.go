package connection

import (
	"github.com/nats-io/nats.go"
)

func ConnectToNats(natsUrl string) (*nats.Conn, error) {
	return nats.Connect(natsUrl)
}
