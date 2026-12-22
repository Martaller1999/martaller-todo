package users_transport_http

import (
	"net/http"

	"github.com/Martaller1999/martaller-todo/internal/core/domain"
	core_logger "github.com/Martaller1999/martaller-todo/internal/core/logger"
	core_http_request "github.com/Martaller1999/martaller-todo/internal/core/transport/http/request"
	core_http_response "github.com/Martaller1999/martaller-todo/internal/core/transport/http/response"
)

//7:43:21
type CreateUserRequest struct {
	FullName    string  `json:"full_name" validate:"required,min=3,max=100" example:"Вадим Марталлер"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startswith=+" example:"+78005553535"`
}

type CreateUserResponse UserDTOResponse

// CreateUser     godoc
// @Summary       Создание юзера
// @Description   Создание нового юзера в системе задач
// @Tags          users
// @Accept        json
// @Produce       json
// @Param request body CreateUserRequest true "CreateUser тело запроса"
// @Success      201 {object} CreateUserResponse "Успешно созданный пользователь"
// @Failure       400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure       500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router        /users [post]
func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	//log.Debug("invoce CreateUser handler")

	var request CreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}
	userDomain := domainFromDTO(request)

	userDomain, err := h.usersService.CreateUser(ctx, userDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")
		return
	}

	response := CreateUserResponse(userDTOFromDomain(userDomain))
	responseHandler.JSONResponse(response, http.StatusCreated)
}

func domainFromDTO(dto CreateUserRequest) domain.User {
	return domain.NewUserUnitialized(dto.FullName, dto.PhoneNumber)
}
