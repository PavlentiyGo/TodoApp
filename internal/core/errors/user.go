package core_errors

import "errors"

var ErrInvalidArgument = errors.New("invalid credetinals")
var ErrUserNotFound = errors.New("user not found")
var ErrConflict = errors.New("version has changed during http response")
