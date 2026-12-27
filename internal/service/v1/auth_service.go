package v1service

import (
	"example.com/shopping-cart/internal/repository"
	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/pkg/auth"
	"example.com/shopping-cart/pkg/cache"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	userRepo     repository.UserRepository
	tokenService auth.TokenService
	cache        *cache.RedisCacheService
}

func NewAuthService(repo repository.UserRepository, tokenService auth.TokenService, redisClient *redis.Client) AuthService {
	return &authService{
		userRepo:     repo,
		tokenService: tokenService,
		cache:        cache.NewRedisCacheService(redisClient),
	}
}

func (as *authService) Login(ctx *gin.Context, email, password string) (string, string, int, error) {
	context := ctx.Request.Context()

	user, err := as.userRepo.GetByEmail(context, email)
	if err != nil {
		return "", "", 0, utils.NewError("Invalid email or password", utils.ErrCodeUnauthorized)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.UserPassword), []byte(password)); err != nil {
		return "", "", 0, utils.NewError("Invalid email or password", utils.ErrCodeUnauthorized)
	}

	accessToken, err := as.tokenService.GenerateAccessToken(user)
	if err != nil {
		return "", "", 0, utils.WrapError("Unable to create access token", utils.ErrCodeInternal, err)
	}

	refreshToken, err := as.tokenService.GenerateRefreshToken(user)
	if err != nil {
		return "", "", 0, utils.WrapError("Unable to create refresh token", utils.ErrCodeInternal, err)
	}

	if err := as.tokenService.StoreRefreshToken(refreshToken); err != nil {
		return "", "", 0, utils.WrapError("Cannot store refresh token", utils.ErrCodeInternal, err)
	}

	return accessToken, refreshToken.Token, int(auth.AccessTokenTTL.Seconds()), nil
}

func (as *authService) Logout(ctx *gin.Context) error {
	return nil
}

func (as *authService) RefreshToken(ctx *gin.Context, token string) (string, string, int, error) {
	context := ctx.Request.Context()

	refreshTokenCache, err := as.tokenService.ValidateRefreshToken(token)
	if err != nil {
		return "", "", 0, utils.NewError("Refresh token is invalid or revoked", utils.ErrCodeInternal)
	}

	userUuid, err := uuid.Parse(refreshTokenCache.UserUUID)
	if err != nil {
		return "", "", 0, utils.WrapError("Unable to parse UUID", utils.ErrCodeInternal, err)
	}

	user, err := as.userRepo.GetByUUID(context, userUuid)
	if err != nil {
		return "", "", 0, utils.NewError("User not found", utils.ErrCodeBadRequest)
	}

	accessToken, err := as.tokenService.GenerateAccessToken(user)
	if err != nil {
		return "", "", 0, utils.WrapError("Unable to create access token", utils.ErrCodeInternal, err)
	}

	refreshToken, err := as.tokenService.GenerateRefreshToken(user)
	if err != nil {
		return "", "", 0, utils.WrapError("Unable to create refresh token", utils.ErrCodeInternal, err)
	}

	if err := as.tokenService.RevokeRefreshToken(token); err != nil {
		return "", "", 0, utils.WrapError("Cannot save refresh token", utils.ErrCodeInternal, err)
	}

	if err := as.tokenService.StoreRefreshToken(refreshToken); err != nil {
		return "", "", 0, utils.WrapError("Cannot store refresh token", utils.ErrCodeInternal, err)
	}

	return accessToken, refreshToken.Token, int(auth.AccessTokenTTL.Seconds()), nil
}
