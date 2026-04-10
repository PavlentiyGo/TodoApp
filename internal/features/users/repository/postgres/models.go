package users_repository

import "github.com/PavlentiyGo/TodoApp/internal/core/domain"

type UserModel struct {
	ID       int
	Version  int
	FullName string
	Phone    *string
}

func usersDomainsFromModels(users []UserModel) []domain.User {
	userDomains := make([]domain.User, len(users))

	for ind, user := range users {
		userDomains[ind] = domain.NewUser(
			user.FullName,
			user.Phone,
			user.ID,
			user.Version,
		)
	}
	return userDomains

}
