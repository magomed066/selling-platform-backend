package usersErrors

import "errors"

var UserNotFound = errors.New("User not found")

var ErrDuplicateEmail = errors.New("Email already exists")
var ErrInvalidCredentials = errors.New("Invalid email or password")

var ErrPasswordTooLong = errors.New("User password is too long. It must be less than 72 symbols")
