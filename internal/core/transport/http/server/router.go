package core_http_server

import (
	"fmt"
	"net/http"

	core_http_middleware "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/middleware"
)

type ApiVersion string

var (
	ApiVersion1 = ApiVersion("v1")
	ApiVersion2 = ApiVersion("v2")
	ApiVersion3 = ApiVersion("v3")
)

type APIVersionRouter struct {
	*http.ServeMux
	apiVersion ApiVersion

	middlewares []core_http_middleware.Middleware
}

func NewAPIVersionRouter(
	apiVersionRouter ApiVersion,
) *APIVersionRouter {
	return &APIVersionRouter{
		ServeMux:   http.NewServeMux(),
		apiVersion: apiVersionRouter,
	}
}

func (r *APIVersionRouter) RegisterRoutes(routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
		handler := route.WithMiddleware()
		r.Handle(pattern, handler)
	}
}
func (r *APIVersionRouter) WithMiddlewares() http.Handler {
	return core_http_middleware.ChainMiddleware(r, r.middlewares...)
}
