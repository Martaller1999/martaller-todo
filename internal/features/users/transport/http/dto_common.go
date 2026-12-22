package users_transport_http

import "github.com/Martaller1999/martaller-todo/internal/core/domain"

type UserDTOResponse struct {
	ID          int     `json:"id" example:"1488"`
	Version     int     `json:"version" example:"67"`
	FullName    string  `json:"full_name" example:"Вадим Марталлер"`
	PhoneNumber *string `json:"phone_number" example:"+78005553535"`
}

func userDTOFromDomain(user domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:          user.ID,
		Version:     user.Version,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}

func usersDTOFromDomains(users []domain.User) []UserDTOResponse {
	usersDTO := make([]UserDTOResponse, len(users))

	for i, user := range users {
		usersDTO[i] = userDTOFromDomain(user)
	}
	return usersDTO
}
