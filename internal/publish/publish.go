package publish

import "github.com/nats-io/nats.go"

func Publish(conn *nats.Conn, subject, msg string) error {
	return conn.Publish(subject, []byte(msg))
}
