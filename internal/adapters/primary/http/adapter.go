package httpadapter

import (
	"context"
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/williepotgieter/go-templ-htmx-alpine/internal/domain/ports"

	slogzerolog "github.com/samber/slog-zerolog/v2"
)

type adapter struct {
	router *echo.Echo
	logger zerolog.Logger
}

func New(ctx context.Context, l zerolog.Logger) ports.Primary {
	e := echo.NewWithConfig(echo.Config{})

	e.Logger = slog.New(slogzerolog.Option{
		Logger: &l,
	}.NewZerologHandler())

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	a := &adapter{
		router: e,
		logger: l,
	}

	a.setupRoutes()

	return a
}

func (a *adapter) Run() error {
	return a.router.Start(":1323")
}
