package subscribe

import "github.com/nats-io/nats.go"

func Subscribe(conn *nats.Conn, subject string, msgHandler func(string)) (*nats.Subscription, error) {
	natsMsgHandler := nats.MsgHandler(func(msg *nats.Msg) {
		data := string(msg.Data)
		msgHandler(data)
	})
	return conn.Subscribe(subject, natsMsgHandler)
}
