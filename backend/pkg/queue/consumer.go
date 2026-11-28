// Batch consumer that acks only after the handler succeeds and requeues the whole batch on failure,
// so a crash mid-batch never loses messages.

package queue

import (
	"context"
	"errors"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type Consumer struct {
	url    string
	logger *logrus.Logger
}

func NewConsumer(url string, logger *logrus.Logger) *Consumer {
	return &Consumer{url: url, logger: logger}
}

const (
	reconnectDelay = 2 * time.Second
	failureBackoff = time.Second
)

func (c *Consumer) Run(ctx context.Context, queueName string, opts BatchOptions, handle BatchHandler) error {
	for {
		err := c.consume(ctx, queueName, opts, handle)
		if ctx.Err() != nil {
			return nil
		}
		c.logger.WithError(err).WithField("queue", queueName).Warn("consumer stopped, reconnecting")
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(reconnectDelay):
		}
	}
}

func (c *Consumer) consume(ctx context.Context, queueName string, opts BatchOptions, handle BatchHandler) error {
	conn, err := amqp.DialConfig(c.url, amqp.Config{Heartbeat: 10 * time.Second})
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	if err := DeclareTopology(ch); err != nil {
		return err
	}
	if err := ch.Qos(opts.MaxMessages, 0, false); err != nil {
		return err
	}
	deliveries, err := ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	c.logger.WithField("queue", queueName).Info("consuming")

	for {
		batch, err := collect(ctx, deliveries, opts)
		if len(batch) > 0 {
			c.process(ctx, batch, handle)
		}
		if err != nil {
			return err
		}
	}
}

var errDeliveriesClosed = errors.New("delivery channel closed")

func collect(ctx context.Context, deliveries <-chan amqp.Delivery, opts BatchOptions) ([]amqp.Delivery, error) {
	var batch []amqp.Delivery
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case d, ok := <-deliveries:
		if !ok {
			return nil, errDeliveriesClosed
		}
		batch = append(batch, d)
	}

	timer := time.NewTimer(opts.MaxWait)
	defer timer.Stop()
	for len(batch) < opts.MaxMessages {
		select {
		case <-ctx.Done():
			return batch, ctx.Err()
		case <-timer.C:
			return batch, nil
		case d, ok := <-deliveries:
			if !ok {
				return batch, errDeliveriesClosed
			}
			batch = append(batch, d)
		}
	}
	return batch, nil
}

func (c *Consumer) process(ctx context.Context, batch []amqp.Delivery, handle BatchHandler) {
	bodies := make([][]byte, len(batch))
	for i, d := range batch {
		bodies[i] = d.Body
	}
	last := batch[len(batch)-1]

	if err := handle(ctx, bodies); err != nil {
		c.logger.WithError(err).WithField("messages", len(batch)).Error("batch failed, requeuing")
		_ = last.Nack(true, true)
		time.Sleep(failureBackoff)
		return
	}
	if err := last.Ack(true); err != nil {
		c.logger.WithError(err).Warn("ack failed; the batch will be redelivered and deduplicated")
	}
}
