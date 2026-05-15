package workers

import (
	"github.com/anggiatyoga/asset-hub/backend/logger"
	amqp "github.com/streadway/amqp"
)

var (
	RabbitConn    *amqp.Connection
	RabbitChannel *amqp.Channel
)

// InitRabbitMQ initializes the RabbitMQ connection and channel,
// and declares the exchange and queue needed for price fetching.
func InitRabbitMQ(url string) error {
	var err error
	
	RabbitConn, err = amqp.Dial(url)
	if err != nil {
		logger.Error("RabbitMQ: failed to connect", err, map[string]interface{}{"url": url})
		return err
	}

	RabbitChannel, err = RabbitConn.Channel()
	if err != nil {
		logger.Error("RabbitMQ: failed to open channel", err)
		return err
	}

	// Declare Exchange
	err = RabbitChannel.ExchangeDeclare(
		"price_fetch", // name
		"direct",      // type
		true,          // durable
		false,         // auto-deleted
		false,         // internal
		false,         // no-wait
		nil,           // arguments
	)
	if err != nil {
		logger.Error("RabbitMQ: failed to declare exchange", err)
		return err
	}

	// Declare Queue
	q, err := RabbitChannel.QueueDeclare(
		"price_fetch_queue", // name
		true,                // durable
		false,               // delete when unused
		false,               // exclusive
		false,               // no-wait
		nil,                 // arguments
	)
	if err != nil {
		logger.Error("RabbitMQ: failed to declare queue", err)
		return err
	}

	// Bind Queue to Exchange
	err = RabbitChannel.QueueBind(
		q.Name,        // queue name
		"fetch_asset", // routing key
		"price_fetch", // exchange
		false,         // no-wait
		nil,           // args
	)
	if err != nil {
		logger.Error("RabbitMQ: failed to bind queue", err)
		return err
	}

	logger.Info("RabbitMQ: successfully initialized", map[string]interface{}{
		"exchange": "price_fetch",
		"queue":    "price_fetch_queue",
	})
	return nil
}

// CloseRabbitMQ gracefully closes the connection and channel
func CloseRabbitMQ() {
	if RabbitChannel != nil {
		RabbitChannel.Close()
	}
	if RabbitConn != nil {
		RabbitConn.Close()
	}
}
