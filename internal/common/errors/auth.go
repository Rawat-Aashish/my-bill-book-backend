package errors

import stderrors "errors"

var (
	ErrInvalidCredentials = stderrors.New("invalid credentials")
	ErrEmailAlreadyExists = stderrors.New("email is already registered")
	ErrInvalidToken       = stderrors.New("invalid token")
	ErrTokenRevoked       = stderrors.New("token has been revoked")
	ErrTokenNotFound      = stderrors.New("token not found")
)
