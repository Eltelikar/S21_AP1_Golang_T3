package di

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"

	"go.uber.org/fx"
)

func StartHTTPServer(lifecycle fx.Lifecycle, handler http.Handler) {
	server := &http.Server{
		Addr:    ":8090",
		Handler: handler,
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			listener, err := net.Listen("tcp", server.Addr)
			if err != nil {
				return err
			}

			go func() {
				err := server.Serve(listener)
				if err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Printf("HTTP server error: %v", err)
				}
			}()

			log.Printf("HTTP server listening on %s", server.Addr)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return server.Shutdown(ctx)
		},
	})
}
