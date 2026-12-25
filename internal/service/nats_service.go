package service

import (
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

func PublishMsgToSubject(conn *nats.Conn, subject, msg string) error {
	return conn.Publish(subject, []byte(msg))
}

func SubscribeSubject(conn *nats.Conn, subject string, msgHandler func(string)) (*nats.Subscription, error) {
	natsMsgHandler := nats.MsgHandler(func(msg *nats.Msg) {
		data := string(msg.Data)
		msgHandler(data)
	})
	return conn.Subscribe(subject, natsMsgHandler)
}

func RequestMsgToSubject(conn *nats.Conn, subject, msg string) (string, error) {
	reply, err := conn.Request(subject, []byte(msg), 5*time.Second)
	if err != nil {
		slog.Error("Error in requesting a message", "subject", subject, "message", msg, "err", err)
		return "", err
	}
	return string(reply.Data), nil
}

func ReplySubject(conn *nats.Conn, subject, replyMsg string, msgHandler func(string)) (*nats.Subscription, error) {
	natsMsgHandler := nats.MsgHandler(func(requestMsg *nats.Msg) {
		err := PublishMsgToSubject(conn, requestMsg.Reply, replyMsg)
		if err != nil {
			slog.Error("Error in Replying a message", "subject", subject, "requestMessage", requestMsg, "err", err)
			return
		}
		msgHandler(string(requestMsg.Data))
	})
	return conn.Subscribe(subject, natsMsgHandler)
}
