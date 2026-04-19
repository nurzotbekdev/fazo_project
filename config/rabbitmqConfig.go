package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/streadway/amqp"
)

var RabbitConn *amqp.Connection
var RabbitChannel *amqp.Channel

func ConnectingRabbitMQ() {
	user := os.Getenv("RABBITMQ_USER")
	password := os.Getenv("RABBITMQ_PASSWORD")
	host := os.Getenv("RABBITMQ_HOST")
	port := os.Getenv("RABBITMQ_PORT")

	dsn := fmt.Sprintf("amqp://%s:%s@%s:%s/", user, password, host, port)

	var err error
	for i := 1; i <= 5; i++ {
		RabbitConn, err = amqp.Dial(dsn)
		if err == nil {
			break
		}
		log.Printf("RabbitMQ retry %d/5\n", i)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatal("Failed to connect RabbitMQ:", err)
	}

	RabbitChannel, err = RabbitConn.Channel()
	if err != nil {
		log.Fatal("Failed to open a channel:", err)
	}
}

func DeclareEmailQueue() error {
	_, err := RabbitChannel.QueueDeclare(
		"send_email_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	return err
}

func CloseRabbitMQ() {
	if RabbitChannel != nil {
		_ = RabbitChannel.Close()
	}
	if RabbitConn != nil {
		_ = RabbitConn.Close()
	}
}
