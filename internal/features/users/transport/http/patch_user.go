package users_transport_http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/PavlentiyGo/TodoApp/internal/core/domain"
	core_logger "github.com/PavlentiyGo/TodoApp/internal/core/logger"
	core_request "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/request"
	core_http_response "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/response"
	core_http_types "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/types"
	core_http_utils "github.com/PavlentiyGo/TodoApp/internal/core/transport/http/utils"
)

type PatchUserRequest struct {
	FullName core_http_types.Nullable[string] `json:"full_name"`
	Phone    core_http_types.Nullable[string] `json:"phone_number"`
}

func (r *PatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value != nil {
			fullNameLength := len([]rune(*r.FullName.Value))
			if fullNameLength < 3 || fullNameLength > 100 {
				return fmt.Errorf("fullName must be between 3 and 100")
			}
		}
	}
	if r.Phone.Set {
		if r.Phone.Value != nil {
			phoneLength := len([]rune(*r.Phone.Value))
			if phoneLength < 10 || phoneLength > 15 {
				return fmt.Errorf("phone must be between 10 and 15")
			}
			if !strings.HasPrefix(*r.Phone.Value, "+") {
				return fmt.Errorf("phone must start with +")
			}

		}
	}
	return nil
}

type PatchUserResponse UserDTOResponse

func (h *UsersHTTPHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userId, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err,
			"failed to get id in path",
		)
		return
	}

	var request PatchUserRequest

	if err := core_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err,
			"failed to decode and validate request",
		)
		return
	}

	userPatchDomain := userPatchFromRequest(request)
	userResponse, err := h.usersService.PatchUser(ctx, userId, userPatchDomain)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to decode and validate HTTP request",
		)
		return
	}
	response := PatchUserResponse(userDtoFromDomain(userResponse))
	responseHandler.JSONResponse(response, http.StatusOK)
}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.NewUserPatch(
		request.FullName.ToDomain(),
		request.Phone.ToDomain(),
	)
}
