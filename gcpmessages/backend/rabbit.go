package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"gcpmessages/models"
	"log/slog"
	"time"
	"uuid"

	"github.com/rabbitmq/amqp091-go"
	amqp "github.com/rabbitmq/amqp091-go"
)

func buildRabbitMqAddress(config *ServiceConfig) string {
	return fmt.Sprintf("amqp://%s:%s@%s:%s/", config.Broker.User, config.Broker.Password, config.Broker.Host, config.Broker.Port)
}

func CreateRabbitMqClient(config *ServiceConfig) (client *amqp.Connection, amqpChannel *amqp.Channel, err error) {
	conn, err := amqp091.Dial(buildRabbitMqAddress(config))
	if err != nil {
		return nil, nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, ch, err
	}

	slog.Info("Created RabbitMQ client...")
	return conn, ch, nil
}

func CreateQueue(ctx context.Context, name string, amqpChannel *amqp.Channel, client *amqp.Connection) (q amqp.Queue, err error) {
	q, err = amqpChannel.QueueDeclare(
		name,  // name
		true,  // durability
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		amqp.Table{
			amqp.QueueTypeArg: amqp.QueueTypeQuorum,
		},
	)
	if err != nil {
		return q, fmt.Errorf("Failed to declare a queue: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	slog.Info("Declared queue...", "name", q.Name)
	return q, nil
}

type Message[T any] struct {
	ID      string
	Sender  string
	Content T
}

func NewMessage[T any](content T) *Message[T] {
	return &Message[T]{ID: uuid.New().String(), Content: content, Sender: models.GCP}
}

func PublishMessage[T any](ctx context.Context, sender string, amqpChannel *amqp.Channel, queue *amqp.Queue, message Message[T]) error {
	if message.ID == "" {
		message.ID = uuid.New().String()
	}

	var body []byte
	var contentType string
	var err error

	// Use a type switch on `any(message.Content)` instead of reflection
	switch v := any(message.Content).(type) {
	case string:
		body = []byte(v)
		contentType = "text/plain"
	case []byte:
		body = v
		contentType = "application/octet-stream"
	default:
		// Handles structs, slices, maps, pointers, etc.
		body, err = json.Marshal(v)
		if err != nil {
			return fmt.Errorf("failed to marshal message content: %w", err)
		}
		contentType = "application/json"
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = amqpChannel.PublishWithContext(timeoutCtx,
		"",         // exchange
		queue.Name, // routing key
		false,      // mandatory
		false,      // immediate
		amqp.Publishing{
			MessageId:   message.ID, // Good practice to include the ID in AMQP metadata
			ContentType: contentType,
			Body:        body,
		},
	)
	if err != nil {
		// Failed to send message. What happens to the message? We need
		// to save it and try again later if needed
		return fmt.Errorf("failed to publish message: %w", err)
	}

	// slog uses structured key-value pairs, not fmt verbs like %s
	// slog.Info("Sent message", "id", message.ID)
	return nil
}
