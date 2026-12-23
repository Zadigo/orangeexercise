package tests

import (
	"context"
	"gcpmessages/backend"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadState(t *testing.T) {
	ctx := context.Background()

	config := &backend.ServiceConfig{
		Redis: backend.Redis{
			User:     "",
			Password: "",
			Host:     "localhost",
			Port:     "6379",
		},
	}
	t.Run("should be able to load state", func(t *testing.T) {
		c, err := backend.NewRedisClient(ctx, config)
		defer func() {
			err = c.Close()
			assert.NoError(t, err)
		}()

		assert.NoError(t, err)
		assert.NotNil(t, c)

		err = c.SaveState(ctx, &backend.ServiceState{ID: "1"})
		assert.NoError(t, err)

		loadedState := &backend.ServiceState{}
		err = c.LoadState(ctx, loadedState)
		assert.NoError(t, err)
		assert.Equal(t, "1", loadedState.ID)
	})
}
