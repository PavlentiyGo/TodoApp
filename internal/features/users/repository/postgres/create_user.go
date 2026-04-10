package users_repository

import (
	"context"
	"fmt"

	"github.com/PavlentiyGo/TodoApp/internal/core/domain"
)

func (r *UsersRepository) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetTimeout())
	defer cancel()
	query := `
	INSERT INTO todoapp.users(full_name,phone_number)
	VALUES($1,$2)
	RETURNING id, version,full_name,phone_number;
	`
	row := r.pool.QueryRow(ctx, query, user.FullName, user.Phone)

	var userModel UserModel

	err := row.Scan(&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.Phone)
	if err != nil {
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}
	userDomain := domain.NewUser(userModel.FullName,
		userModel.Phone,
		userModel.ID,
		userModel.Version)
	return userDomain, nil
}
