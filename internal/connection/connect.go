package connection

import "github.com/nats-io/nats.go"

func Connect(natsUrl string) (*nats.Conn, error) {
	return nats.Connect(natsUrl)
}
