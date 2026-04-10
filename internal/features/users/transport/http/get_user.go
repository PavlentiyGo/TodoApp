package users_transport_http

import (
	"net/http"

	core_logger "github.com/PavlentiyGo/TodoApp/internal/core/logger"
	core_http_response "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/response"
	core_http_utils "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/utils"
)

type GetUserResponse UserDTOResponse

func (h *UsersHTTPHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userId, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get PathId in url")
		return
	}
	user, err := h.usersService.GetUser(ctx, userId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user")
		return
	}
	userDTO := userDtoFromDomain(user)

	response := GetUserResponse(userDTO)

	responseHandler.JSONResponse(response, http.StatusOK)
}
