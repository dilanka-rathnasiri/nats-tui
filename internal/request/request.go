package request

import (
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

func Request(conn *nats.Conn, subject, msg string) (string, error) {
	reply, err := conn.Request(subject, []byte(msg), 5*time.Second)
	if err != nil {
		slog.Error("Error in requesting a message", "subject", subject, "message", msg, "err", err)
		return "", err
	}
	return string(reply.Data), nil
}
