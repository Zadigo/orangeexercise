package backend

import (
	"context"
	"errors"
)

var ErrNoBaseDir = errors.New("no base dir found")

const baseDirKey = "baseDir"

func BuildBaseDir(ctx context.Context, path string) context.Context {
	return context.WithValue(ctx, baseDirKey, path)
}

func GetBaseDir(ctx context.Context) (string, error) {
	value, ok := ctx.Value(baseDirKey).(string)
	if !ok {
		return "", ErrNoBaseDir
	}
	return value, nil
}
