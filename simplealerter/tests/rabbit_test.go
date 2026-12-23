package tests

import (
	"context"
	"fmt"
	"simplealerter/backend"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCreateRabbitMqClient(t *testing.T) {
	config := &backend.ServiceConfig{
		Broker: backend.Broker{
			User:     "guest",
			Password: "guest",
			Host:     "localhost",
			Port:     "5672",
		},
	}

	t.Run("should connect to rabbit mq", func(t *testing.T) {
		client, ch, err := backend.CreateRabbitMqClient(config)

		defer func() {
			err := client.Close()
			if err != nil {
				t.Log(err)
			}
		}()

		defer func() {
			err := ch.Close()
			if err != nil {
				t.Log(err)
			}
		}()

		assert.NoError(t, err)
		assert.NotNil(t, client)
		assert.False(t, client.IsClosed())
		assert.NotNil(t, ch)

		t.Run("should create queue from connection", func(t *testing.T) {
			q, err := backend.CreateQueue(context.Background(), "hello", ch, client)
			assert.NoError(t, err)
			assert.NotNil(t, q)

			t.Run("should send message in queue", func(t *testing.T) {
				err := backend.PublishMessage(context.Background(), "", ch, &q, backend.Message[string]{Content: "test"})
				assert.NoError(t, err)
			})
		})
	})
}

func TestCharge(t *testing.T) {
	ctx := context.Background()

	config := &backend.ServiceConfig{
		Broker: backend.Broker{
			User:     "guest",
			Password: "guest",
			Host:     "localhost",
			Port:     "5672",
		},
	}

	client, ch, err := backend.CreateRabbitMqClient(config)
	q, _ := backend.CreateQueue(ctx, "hello", ch, client)

	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		err := client.Close()
		if err != nil {
			t.Log(err)
		}
	}()

	defer func() {
		err := ch.Close()
		if err != nil {
			t.Log(err)
		}
	}()

	for i := range 5 {
		message := backend.Message[string]{
			Content: fmt.Sprintf("msg %d", i),
		}

		err := backend.PublishMessage(ctx, "", ch, &q, message)
		assert.NoError(t, err)

		time.Sleep(3 * time.Second)
	}
}
