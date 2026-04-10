package core_http_middleware

import (
	"context"
	"net/http"
	"time"

	core_logger "github.com/PavlentiyGo/TodoApp/internal/core/logger"
	core_http_response "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/response"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func RequestId() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get("X-Request-ID")
			if requestId == "" {
				requestId = uuid.NewString()
			}
			r.Header.Set("X-Request-ID", requestId)
			w.Header().Set("X-Request-ID", requestId)

			next.ServeHTTP(w, r)

		})
	}
}

func Logger(log *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get("X-Request-ID")

			l := log.With(
				zap.String("requestId", requestId),
				zap.String("url", r.URL.String()),
			)
			ctx := context.WithValue(r.Context(), "log", l)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)
			response := core_http_response.NewHTTPResponseHandler(log, w)

			defer func() {
				p := recover()
				if p != nil {
					response.PanicResponse(p, "during handle HTTP request got panic")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)

			before := time.Now()
			log.Debug("starting httpHandler", zap.Time("time_start", before.UTC()))

			rw := core_http_response.NewResponseWriter(w)

			next.ServeHTTP(rw, r)

			log.Debug(
				"ending httpHandler", zap.Duration("time_diff", time.Since(before)),
				zap.Int("status_code", rw.GetStatusCode()),
			)
		})
	}
}
