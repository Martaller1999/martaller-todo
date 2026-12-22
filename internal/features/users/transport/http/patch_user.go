package users_transport_http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/Martaller1999/martaller-todo/internal/core/domain"
	core_logger "github.com/Martaller1999/martaller-todo/internal/core/logger"
	core_http_request "github.com/Martaller1999/martaller-todo/internal/core/transport/http/request"
	core_http_response "github.com/Martaller1999/martaller-todo/internal/core/transport/http/response"
	core_http_types "github.com/Martaller1999/martaller-todo/internal/core/transport/http/types"
)

type PatchUserRequest struct {
	FullName    core_http_types.Nullable[string] `json:"full_name" swaggertype:"string" example:"Вадим Марталлер"`
	PhoneNumber core_http_types.Nullable[string] `json:"phone_number" swaggertype:"string" example:"+78005553535"`
}

// PatchUser     godoc
// @Summary      Редактирование юзера
// @Description  Редактирование уже существующего юзера
// @Description  ### Логика обновления полей (Three-state logic):
// @Description  1) **Поле не передано:** `phone_number` игнорируется, данные в БД не меняются
// @Description  2) **Явно передано значение**: `"phone_number": "+78005553535"` - устанавливает новый номер в БД
// @Description  3) **Передан null**: `phone_number": null` - очищает значение в БД (set to NULL)
// @Description  Ограничения: `full_name` не может быть выставлен как null
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id path int true "ID редактируемого юзера"
// @Param        request body PatchUserRequest true "Patch user тело запроса"
// @Success      200 {object} PatchUserRequest "Успешно отредактированный юзер"
// @Failure      400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure      404 {object} core_http_response.ErrorResponse "User not found"
// @Failure      409 {object} core_http_response.ErrorResponse "Conflict"
// @Failure      500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router       /users/{id} [patch]
func (r *PatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value == nil {
			return fmt.Errorf("`FullName` can't be NULL")
		}
		fullNameLen := len([]rune(*r.FullName.Value))
		if fullNameLen < 3 || fullNameLen > 100 {
			return fmt.Errorf("`FullName` должно быть от 3 до 100 символов")
		}
	}

	if r.PhoneNumber.Set {
		if r.PhoneNumber.Value != nil {
			phoneNumberLen := len([]rune(*r.PhoneNumber.Value))
			if phoneNumberLen < 10 || phoneNumberLen > 15 {
				return fmt.Errorf("`PhoneNumber` должно быть от 10 до 15 символов")
			}

			if !strings.HasPrefix(*r.PhoneNumber.Value, "+") {
				return fmt.Errorf("`PhoneNumber` должен начинаться с символа +")
			}
		}
	}
	return nil
}

type PatchUserResponse UserDTOResponse

func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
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

	var request PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to decode and validate HTTP request",
		)
		return
	}

	userPatch := userPatchFromRequest(request)

	userDomain, err := h.usersService.PatchUser(ctx, userID, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"ошибка при обновлении данных о пользователе",
		)
		return
	}

	response := PatchUserResponse(userDTOFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.NewUserPatch(
		request.FullName.ToDomain(),
		request.PhoneNumber.ToDomain(),
	)
}
