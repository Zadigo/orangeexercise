package tests

import (
	"context"
	"simplealerter/backend"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "baseDir", "..")

	t.Run("should load config file", func(t *testing.T) {
		f, err := backend.LoadConfig(ctx)
		assert.NoError(t, err)
		assert.NotNil(t, f)
		assert.NotEmpty(t, f.Broker.User)
		assert.NotEmpty(t, f.Broker.Password)
		assert.Equal(t, f.Broker.Host, "localhost")
		assert.Equal(t, f.Broker.Port, strconv.Itoa(5672))
	})
}
