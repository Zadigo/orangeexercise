package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"simplealerter/backend"
	"sync"
)

func main() {
	slog.Info("Starting alerter...")

	baseDir, err := filepath.Abs(".")
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, os.Kill)
	defer cancel()

	ctx = backend.BuildBaseDir(ctx, baseDir)

	config, err := backend.LoadConfig(ctx)
	if err != nil {
		panic(err)
	}
	client, ch, err := backend.CreateRabbitMqClient(config)
	if err != nil {
		panic(err)
	}

	defer func() {
		err := client.Close()
		if err != nil {
			slog.Error("failed to close client", "error", err)
		}
	}()

	defer func() {
		err := ch.Close()
		if err != nil {
			slog.Error("failed to close channel", "error", err)
		}
	}()

	q, err := backend.CreateQueue(ctx, "orange-mechanic", ch, client)
	if err != nil {
		panic(err)
	}

	wg := sync.WaitGroup{}

	messages, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		false,  // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		panic(err)
	}

	wg.Go(func() {
		for msg := range messages {
			slog.Info("Received message", "msg", string(msg.Body))

			if err := msg.Ack(false); err != nil {
				// What happens to the message? Where does it go?
				slog.Error("failed to ack message", "error", err)
			}
		}
		slog.Warn("RabbitMQ channel closed, stopping consumer...")
	})

	slog.Info("Waiting for messages. Press Ctrl+C to exit.")
	wg.Wait()

	slog.Info("stopping alerter...")
}
