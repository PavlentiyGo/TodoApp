package users_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/PavlentiyGo/TodoApp/internal/core/logger"
	core_http_response "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/response"
	core_http_utils "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/utils"
)

type GetUsersResponse []UserDTOResponse

func (h *UsersHTTPHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)
	limit, offset, err := getLimitOffsetQuery(r)

	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get limit/offset params")
		return
	}
	userDomains, err := h.usersService.GetUsers(ctx, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get users")
		return
	}
	response := GetUsersResponse(usersDtoFromDomains(userDomains))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func getLimitOffsetQuery(r *http.Request) (*int, *int, error) {
	limit, err := core_http_utils.GetQueryParam(r, "limit")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get limit: %w", err)
	}
	offset, err := core_http_utils.GetQueryParam(r, "offset")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get offset: %w", err)
	}
	return limit, offset, nil
}
