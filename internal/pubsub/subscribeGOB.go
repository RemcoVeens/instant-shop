package pubsub

import (
	"bytes"
	"encoding/gob"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

func SubscribeGOB[T any](
	conn *amqp.Connection,
	exchange,
	queueName,
	key string,
	queueType SimpleQueueType,
	unmarshaller func([]byte) (T, error),
) (err error) {
	ch, _, err := DeclareAndBind(conn, exchange, "direct", queueName, key, queueType)
	if err != nil {
		return err
	}
	err = ch.Qos(10, 0, false)
	if err != nil {
		return err
	}
	delCH, err := ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	go func(delCH <-chan amqp.Delivery) {
		for mess := range delCH {
			var val string
			dec := gob.NewDecoder(bytes.NewBuffer(mess.Body))
			err := dec.Decode(&val)

			if err != nil {
				fmt.Println("Failed to unmarshal:", err)
				return
			}
			err = mess.Ack(false)
			if err != nil {
				fmt.Println("Failed to ack:", err)
				return
			}
		}
	}(delCH)
	return
}
