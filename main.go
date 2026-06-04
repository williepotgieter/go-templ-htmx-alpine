package main

import (
	"context"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/williepotgieter/go-templ-htmx-alpine/cmd"
)

var (
	ctx    context.Context
	logger zerolog.Logger
)

func init() {
	ctx = context.Background()

	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	logger = zerolog.New(output).With().Timestamp().Logger()
}

func main() {
	server := cmd.NewServer(ctx, logger)

	if err := server.Start(); err != nil {
		logger.Fatal().Msg(err.Error())
	}
}
