package core_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	core_logger "github.com/PavlentiyGo/TodoApp/internal/core/logger"
	core_http_middleware "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/middleware"
	"go.uber.org/zap"
)

type HTTPServer struct {
	mux    *http.ServeMux
	config Config
	log    *core_logger.Logger

	middlewares []core_http_middleware.Middleware
}

func NewHTTPServer(config Config, logger *core_logger.Logger, middlewares ...core_http_middleware.Middleware) *HTTPServer {
	return &HTTPServer{
		mux:         http.NewServeMux(),
		config:      config,
		log:         logger,
		middlewares: middlewares,
	}
}
func (h *HTTPServer) RegisterAPIRouters(routers ...*APIVersionRouter) {
	for _, router := range routers {
		prefix := "/api/" + string(router.apiVersion)

		h.mux.Handle(
			prefix+"/",
			http.StripPrefix(prefix, router.WithMiddlewares()),
		)
	}
}

func (h *HTTPServer) Run(ctx context.Context) error {
	mux := core_http_middleware.ChainMiddleware(h.mux, h.middlewares...)

	serv := http.Server{
		Addr:    h.config.Addr,
		Handler: mux,
	}

	ch := make(chan error, 1)
	go func() {
		defer close(ch)
		h.log.Warn("start http server", zap.String("addr", h.config.Addr))
		err := serv.ListenAndServe()
		if !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		return fmt.Errorf("listen and serve http: %w", err)
	case <-ctx.Done():
		h.log.Warn("shutdown http server...")
	}
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		h.config.ShoutdownTimeout,
	)
	defer cancel()

	if err := serv.Shutdown(shutdownCtx); err != nil {
		_ = serv.Close()
		return fmt.Errorf("shutdown http server: %w", err)
	}
	return nil
}
