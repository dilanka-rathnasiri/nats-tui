package reply

import (
	"log/slog"

	"github.com/nats-io/nats.go"
)

func Reply(conn *nats.Conn, subject, replyMsg string, msgHandler func(string)) (*nats.Subscription, error) {
	natsMsgHandler := nats.MsgHandler(func(requestMsg *nats.Msg) {
		err := conn.Publish(requestMsg.Reply, []byte(replyMsg))
		if err != nil {
			slog.Error("Error in Replying a message", "subject", subject, "requestMessage", requestMsg, "err", err)
			return
		}
		msgHandler(string(requestMsg.Data))
	})
	return conn.Subscribe(subject, natsMsgHandler)
}
