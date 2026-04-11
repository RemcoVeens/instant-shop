package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/wagslane/go-rabbitmq"
)

var RabbitMQURL string

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("could not load .env file: %v", err)
	}
	RabbitMQURL = os.Getenv("RMQURL")
	if RabbitMQURL == "" {
		log.Fatalf("RMQURL environment variable not set")
	}
}

func FailOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %s", msg, err)
	}
}

func main() {
	// 1. Create a connection (reconnects automatically!)
	conn, err := rabbitmq.NewConn(
		RabbitMQURL,
		rabbitmq.WithConnectionOptionsLogging,
	)
	FailOnError(err, "could not connect to rabbitmq")
	defer conn.Close()

	// 2. Initialize a consumer
	consumer, err := rabbitmq.NewConsumer(
		conn,
		"instant_shop_queue", // Queue name
		rabbitmq.WithConsumerOptionsRoutingKey("instant_shop"),
		rabbitmq.WithConsumerOptionsExchangeName("events"),
		rabbitmq.WithConsumerOptionsExchangeDeclare,
	)
	FailOnError(err, "could not create consumer")
	defer consumer.Close()

	// 3. Start consuming with a simple handler function
	err = consumer.Run(func(d rabbitmq.Delivery) rabbitmq.Action {
		log.Printf("Consumed message: %s", string(d.Body))

		// Return rabbitmq.Ack to confirm, or rabbitmq.NackRequeue to retry
		return rabbitmq.Ack
	})
	FailOnError(err, "could not start consuming")
	log.Println("lissening")

	publisher, err := rabbitmq.NewPublisher(
		conn,
		rabbitmq.WithPublisherOptionsLogging,
		rabbitmq.WithPublisherOptionsExchangeName("events"),
		rabbitmq.WithPublisherOptionsExchangeDeclare,
	)
	FailOnError(err, "could not create publisher")
	defer publisher.Close()

	err = publisher.Publish(
		[]byte("hello, world"),
		[]string{"instant_shop_queue"},
		rabbitmq.WithPublishOptionsContentType("application/json"),
		rabbitmq.WithPublishOptionsExchange("events"),
	)
	FailOnError(err, "could not publish message")
}
