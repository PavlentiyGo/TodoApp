package domain

import (
	"fmt"
	"regexp"

	core_errors "github.com/PavlentiyGo/TodoApp/internal/core/errors"
)

type User struct {
	ID      int
	Version int

	FullName string
	Phone    *string
}

func NewUser(
	fullName string,
	phone *string,
	id int,
	version int) User {
	return User{
		FullName: fullName,
		ID:       id,
		Phone:    phone,
		Version:  version,
	}
}

func NewUninitializedUser(fullName string, phoneNumber *string) User {
	return User{
		ID:       UninitializedID,
		Version:  UninitializedVersion,
		FullName: fullName,
		Phone:    phoneNumber,
	}
}

func (u *User) Validate() error {
	fullNameLen := len([]rune(u.FullName))
	if fullNameLen < 3 || fullNameLen > 100 {
		return fmt.Errorf(
			"invalid fullName len: %d: %w",
			fullNameLen,
			core_errors.ErrInvalidArgument,
		)
	}
	if u.Phone != nil {
		phoneLen := len([]rune(*u.Phone))
		if phoneLen < 10 || phoneLen > 15 {
			return fmt.Errorf(
				"invalid phoneNumber: %d: %w",
				phoneLen,
				core_errors.ErrInvalidArgument,
			)
		}
		re := regexp.MustCompile(`\+[0-9]+$`)
		if !re.MatchString(*u.Phone) {
			return fmt.Errorf(
				"invalid phone format: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}
	return nil
}

type UserPatch struct {
	FullName    Nullable[string]
	PhoneNumber Nullable[string]
}

func (p *UserPatch) Validate() error {
	if p.FullName.Set && p.FullName.Value == nil {
		return fmt.Errorf("FullName can't be patchet to NULL: %w", core_errors.ErrInvalidArgument)
	}
	return nil
}
func (u *User) ApplyPatch(patch UserPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate user patch: %w", err)
	}
	tmp := *u
	if patch.FullName.Set {
		tmp.FullName = *patch.FullName.Value
	}
	if patch.PhoneNumber.Set {
		tmp.Phone = patch.PhoneNumber.Value
	}
	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}
	*u = tmp
	return nil
}

func NewUserPatch(
	fullName Nullable[string],
	phone Nullable[string],
) UserPatch {
	return UserPatch{
		FullName:    fullName,
		PhoneNumber: phone,
	}
}
