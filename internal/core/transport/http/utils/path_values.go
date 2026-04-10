package core_http_utils

import (
	"fmt"
	"net/http"
	"strconv"

	core_errors "github.com/PavlentiyGo/TodoApp/internal/core/errors"
)

func GetIntPathValue(r *http.Request, key string) (int, error) {
	pathVal := r.PathValue(key)
	if pathVal == "" {
		return 0, fmt.Errorf("not valid key=%s in path: %w", pathVal, core_errors.ErrInvalidArgument)
	}
	val, err := strconv.Atoi(pathVal)
	if err != nil {
		return 0, fmt.Errorf("not valid int key=%s in path: %v: %w", pathVal, err, core_errors.ErrInvalidArgument)
	}
	return val, nil
}
