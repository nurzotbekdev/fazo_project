package rabbitmq

import (
	"encoding/json"
	"fazo_api/config"
	"fazo_api/schemas"

	"github.com/streadway/amqp"
)

func PublishEmail(msg schemas.EmailMessage) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return config.RabbitChannel.Publish(
		"",
		"send_email_queue",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
