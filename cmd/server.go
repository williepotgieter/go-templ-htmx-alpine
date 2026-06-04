package cmd

import (
	"context"

	"github.com/rs/zerolog"
	httpadapter "github.com/williepotgieter/go-templ-htmx-alpine/internal/adapters/primary/http"
	"github.com/williepotgieter/go-templ-htmx-alpine/internal/domain/ports"
)

type server struct {
	p ports.Primary
}

func NewServer(ctx context.Context, l zerolog.Logger) *server {
	httpAdapter := httpadapter.New(ctx, l)

	return &server{
		p: httpAdapter,
	}
}

func (s *server) Start() error {
	return s.p.Run()
}
