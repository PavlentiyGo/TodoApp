package core_http_response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	core_errors "github.com/PavlentiyGo/TodoApp/internal/core/errors"
	core_logger "github.com/PavlentiyGo/TodoApp/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	rw  http.ResponseWriter
	log *core_logger.Logger
}

func NewHTTPResponseHandler(log *core_logger.Logger, rw http.ResponseWriter) *HTTPResponseHandler {
	return &HTTPResponseHandler{log: log, rw: rw}
}

func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("got unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))

	h.errorResponse(statusCode, err, msg)

}

func (h *HTTPResponseHandler) ErrorResponse(err error, msg string) {
	var statusCode int
	var logFunc func(string, ...zap.Field)
	if errors.Is(err, core_errors.ErrInvalidArgument) {
		statusCode = http.StatusBadRequest
		logFunc = h.log.Warn
	} else if errors.Is(err, core_errors.ErrUserNotFound) {
		statusCode = http.StatusNotFound
		logFunc = h.log.Debug
	} else if errors.Is(err, core_errors.ErrConflict) {
		statusCode = http.StatusConflict
		logFunc = h.log.Warn
	} else {
		statusCode = http.StatusInternalServerError
		logFunc = h.log.Error
	}
	logFunc(msg, zap.Error(err))
	h.errorResponse(statusCode, err, msg)
}

func (h *HTTPResponseHandler) errorResponse(
	statusCode int,
	err error,
	msg string,
) {

	response := map[string]string{
		"message": msg,
		"error":   err.Error(),
	}
	h.JSONResponse(response, statusCode)
}

func (h *HTTPResponseHandler) JSONResponse(
	responseBody any,
	statusCode int,
) {
	h.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(h.rw).Encode(responseBody); err != nil {
		h.log.Error("write HTTP response: ", zap.Error(err))
	}
}
