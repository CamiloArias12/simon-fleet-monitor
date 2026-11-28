// RabbitMQ queues (quorum, durable). Telemetry has a max length (API answers 503 when full) and a single
// active consumer that keeps readings in order; notifications dead-letter after a delivery limit.

package queue

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	Telemetry        = "telemetry"
	Notifications    = "notifications"
	NotificationsDLQ = "notifications.dlq"
)

const (
	telemetryMaxLength        = 100_000
	notificationDeliveryLimit = 5
)

type queueSpec struct {
	name string
	args amqp.Table
}

var topology = []queueSpec{
	{
		name: Telemetry,
		args: amqp.Table{
			amqp.QueueTypeArg:            amqp.QueueTypeQuorum,
			amqp.SingleActiveConsumerArg: true,
			amqp.QueueMaxLenArg:          int64(telemetryMaxLength),
			amqp.QueueOverflowArg:        amqp.QueueOverflowRejectPublish,
		},
	},
	{
		name: Notifications,
		args: amqp.Table{
			amqp.QueueTypeArg:           amqp.QueueTypeQuorum,
			"x-delivery-limit":          int64(notificationDeliveryLimit),
			"x-dead-letter-exchange":    "",
			"x-dead-letter-routing-key": NotificationsDLQ,
		},
	},
	{
		name: NotificationsDLQ,
		args: amqp.Table{amqp.QueueTypeArg: amqp.QueueTypeQuorum},
	},
}

func DeclareTopology(ch *amqp.Channel) error {
	for _, q := range topology {
		if _, err := ch.QueueDeclare(q.name, true, false, false, false, q.args); err != nil {
			return err
		}
	}
	return nil
}
