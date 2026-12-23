package main

import (
	"context"
	"fmt"
	"gcpmessages/backend"
	"gcpmessages/models"
	"log/slog"
	"math/rand/v2"
	"path/filepath"
	"time"

	"github.com/go-co-op/gocron"
)

func main() {
	slog.Info("Starting GPC messager...")

	baseDir, err := filepath.Abs(".")
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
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

	scheduler := gocron.NewScheduler(time.UTC)
	_, err = scheduler.Every(60 * time.Second).Do(func() {
		count := rand.IntN(30-1+1) + 10

		for i := range count {
			message := backend.NewMessage(fmt.Sprintf("Testing %d", i))
			err := backend.PublishMessage(ctx, models.GCP, ch, &q, *message)
			if err != nil {
				slog.Error("Failed to publish message", "iteration", i, "error", err)
			}
			time.Sleep(1 * time.Second)
		}

		slog.Info("sent messages", "count", count)
	})

	if err != nil {
		panic(err)
	}

	scheduler.StartAsync()

	<-ctx.Done()
	slog.Info("stopping GPC messager...")
}
