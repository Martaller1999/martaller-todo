package users_transport_http

import (
	"net/http"

	core_logger "github.com/Martaller1999/martaller-todo/internal/core/logger"
	core_http_request "github.com/Martaller1999/martaller-todo/internal/core/transport/http/request"
	core_http_response "github.com/Martaller1999/martaller-todo/internal/core/transport/http/response"
)

type GetUserResponse UserDTOResponse

// GetUser      godoc
// @Summary     Получение юзера
// @Description Получение даного юзера по ID
// @Tags        users
// @Produce     json
// @Param       id path int true "ID получаемого юзера"
// @Success     200 {object} GetUserResponse "Юзер успешно найден"
// @Failure     400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure     404 {object} core_http_response.ErrorResponse "User not found"
// @Failure     500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router      /users/{id} [get]
func (h *UsersHTTPHandler) GetUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get userID path value",
		)
		return
	}
	user, err := h.usersService.GetUser(ctx, userID)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"ошибка при получении пользователя",
		)
		return
	}
	response := GetUserResponse(userDTOFromDomain(user))
	responseHandler.JSONResponse(response, http.StatusOK)
}
