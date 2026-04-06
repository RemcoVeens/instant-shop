package main

import (
	"context"
	"encoding/json"
	"fmt"
	"instant-shop/internal/pubsub"
	"instant-shop/internal/routing"
	"log"
	"os"

	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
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

func main() {
	amqpConn, err := amqp.Dial(RabbitMQURL)
	if err != nil {
		log.Fatal("could not connect to rabbit server")
	}
	defer amqpConn.Close()
	ch, _, err := pubsub.DeclareAndBind(
		amqpConn, routing.Topic, "topic", "instant_shop_queue", routing.Test,
		pubsub.SimpleQueueType{Durable: false},
	)
	if err != nil {
		log.Fatalf("could not declare and bind queue: %v", err)
	}
	defer ch.Close()

	marshaled, err := json.Marshal("{test:test}")
	if err != nil {
		log.Fatalf("could not marshal: %v", err)
	}

	err = ch.PublishWithContext(
		context.Background(),
		routing.Topic,
		fmt.Sprintf("%s.%s", routing.Test, "test"),
		false, false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        marshaled,
		},
	)
	if err != nil {
		log.Fatalf("could not publish: %v", err)
	}
	log.Println("published")

}
