package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/rabbitmq/amqp091-go"
)

type PaymentEvent struct {
	OrderID       string `json:"order_id"`
	Amount        int64  `json:"amount"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
}

var processedMessages = make(map[string]bool)

func main() {

	conn, err := amqp091.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	defer ch.Close()

	q, err := ch.QueueDeclare(
		"payment.completed",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		log.Fatal(err)
	}

	msgs, err := ch.Consume(
		q.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Notification Service started")

	stop := make(chan os.Signal, 1)

	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		for d := range msgs {

			var event PaymentEvent

			err := json.Unmarshal(d.Body, &event)
			if err != nil {
				log.Println(err)

				d.Nack(false, true)

				continue
			}

			if processedMessages[event.OrderID] {

				log.Println("Duplicate message ignored")

				d.Ack(false)

				continue
			}

			log.Printf(
				"[Notification] Sent email to %s for Order #%s. Amount: %d",
				event.CustomerEmail,
				event.OrderID,
				event.Amount,
			)

			processedMessages[event.OrderID] = true

			d.Ack(false)
		}
	}()

	<-stop

	log.Println("Shutting down Notification Service...")
}
