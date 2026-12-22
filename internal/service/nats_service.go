package service

import (
	"github.com/nats-io/nats.go"
)

func PublishMsgToSubject(conn *nats.Conn, subject, msg string) error {
	return conn.Publish(subject, []byte(msg))
}
