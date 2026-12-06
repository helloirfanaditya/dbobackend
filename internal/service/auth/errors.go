package auth

import "github.com/helloirfanaditya/go-response"

var (
	ErrAccountAlreadyRegistered = response.NewError(400, "ACCOUNT_ALREADY_REGISTERED", "account_already_registered")
	ErrInvalidCredentials       = response.NewError(400, "INVALID_ACCOUNT", "invalid account")
	ErrUnauthorized             = response.NewError(401, "UNAUTHORIZED", "unauthorized")
)
