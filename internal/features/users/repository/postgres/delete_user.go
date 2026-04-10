package users_repository

import (
	"context"
	"fmt"

	core_errors "github.com/PavlentiyGo/TodoApp/internal/core/errors"
)

func (r *UsersRepository) DeleteUser(ctx context.Context, id int) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetTimeout())
	defer cancel()

	sqlQuery := `
	DELETE FROM todoapp.users
	WHERE id = $1;
	`

	cmdTag, err := r.pool.Exec(ctx, sqlQuery, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("wrong user id: %w", core_errors.ErrUserNotFound)
	}
	return nil
}
