package auth

import "example.com/shopping-cart/internal/db/sqlc"

type TokenService interface {
	GenerateAccessToken(user sqlc.User) (string, error)
	GenerateRefreshToken()
}