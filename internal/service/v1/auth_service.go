package v1service

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"example.com/shopping-cart/internal/db/sqlc"
	"example.com/shopping-cart/internal/repository"
	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/pkg/auth"
	"example.com/shopping-cart/pkg/cache"
	"example.com/shopping-cart/pkg/logger"
	"example.com/shopping-cart/pkg/mail"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/time/rate"
)

type authService struct {
	userRepo     repository.UserRepository
	tokenService auth.TokenService
	cacheService cache.RedisCacheService
	mailService  mail.EmailProviderService
}

type LoginAttempt struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	mu              sync.Mutex
	clients         = make(map[string]*LoginAttempt)
	LoginAttemptTTL = 5 * time.Minute
	MaxLoginAttempt = 5
)

func NewAuthService(repo repository.UserRepository, tokenService auth.TokenService, cacheService cache.RedisCacheService, mailService mail.EmailProviderService) AuthService {
	return &authService{
		userRepo:     repo,
		tokenService: tokenService,
		cacheService: cacheService,
		mailService:  mailService,
	}
}

func (as *authService) getClientIP(ctx *gin.Context) string {
	ip := ctx.ClientIP()

	if ip == "" {
		ip = ctx.Request.RemoteAddr
	}

	return ip
}

func (as *authService) getLoginAttempt(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	client, exits := clients[ip]
	if !exits {
		limiter := rate.NewLimiter(rate.Limit(float32(MaxLoginAttempt)/float32(LoginAttemptTTL.Seconds())), MaxLoginAttempt)
		newClient := &LoginAttempt{
			limiter:  limiter,
			lastSeen: time.Now(),
		}

		clients[ip] = newClient

		return limiter
	}

	client.lastSeen = time.Now()
	return client.limiter
}

func (as *authService) checkLoginAttempt(ip string) error {
	limiter := as.getLoginAttempt(ip)
	if !limiter.Allow() {
		return utils.NewError("Too many login attempt. Please retry later", utils.ErrCodeTooManyRequests)
	}

	return nil
}

func (as *authService) cleanupClient(ip string) {
	mu.Lock()
	defer mu.Unlock()
	delete(clients, ip)
}

func (as *authService) Login(ctx *gin.Context, email, password string) (string, string, int, error) {
	context := ctx.Request.Context()
	ip := as.getClientIP(ctx)

	err := as.checkLoginAttempt(ip)
	if err != nil {
		return "", "", 0, err
	}

	email = utils.NormalizeString(email)
	user, err := as.userRepo.GetByEmail(context, email)
	if err != nil {
		as.getLoginAttempt(ip)
		return "", "", 0, utils.NewError("Invalid email or password", utils.ErrCodeUnauthorized)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.UserPassword), []byte(password)); err != nil {
		as.getLoginAttempt(ip)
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

	as.cleanupClient(ip)

	return accessToken, refreshToken.Token, int(auth.AccessTokenTTL.Seconds()), nil
}

func (as *authService) Logout(ctx *gin.Context, refreshToken string) error {
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return utils.NewError("Authorization header missing or invalid", utils.ErrCodeUnauthorized)
	}

	accessToken := strings.TrimPrefix(authHeader, "Bearer ")
	_, claims, err := as.tokenService.ParseToken(accessToken)
	if err != nil {
		return utils.NewError("Authorization header missing or invalid", utils.ErrCodeUnauthorized)
	}

	if jti, ok := claims["jti"].(string); ok {
		expUnix, _ := claims["exp"].(float64)
		exp := time.Unix(int64(expUnix), 0)
		key := "blacklist:" + jti
		ttl := time.Until(exp)
		as.cacheService.Set(key, "revoked", ttl)
	}

	_, err = as.tokenService.ValidateRefreshToken(refreshToken)
	if err != nil {
		return utils.NewError("Refresh token is invalid or revoked", utils.ErrCodeInternal)
	}

	if err := as.tokenService.RevokeRefreshToken(refreshToken); err != nil {
		return utils.WrapError("Cannot save refresh token", utils.ErrCodeInternal, err)
	}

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

func (as *authService) RequestForgotPassword(ctx *gin.Context, email string) error {
	context := ctx.Request.Context()

	rateLimitKey := fmt.Sprintf("reset:ratelimit:%s", email)
	if exists, err := as.cacheService.Exists(rateLimitKey); err == nil && exists {
		return utils.NewError("Please wait before requesting another password reset", utils.ErrCodeTooManyRequests)
	}

	email = utils.NormalizeString(email)
	user, err := as.userRepo.GetByEmail(context, email)
	if err != nil {
		return utils.NewError("Email not found", utils.ErrCodeNotFound)
	}

	token, err := utils.GenerateRandomString(16)
	if err != nil {
		return utils.NewError("Failed to generate reset token", utils.ErrCodeInternal)
	}

	err = as.cacheService.Set("reset:"+token, user.UserUuid, 1*time.Hour)
	if err != nil {
		return utils.NewError("Failed to store reset token", utils.ErrCodeInternal)
	}

	err = as.cacheService.Set(rateLimitKey, "1", 5*time.Minute)
	if err != nil {
		return utils.NewError("Failed to store rate limit reset password", utils.ErrCodeInternal)
	}

	resetLink := fmt.Sprintf("http://abc.com/view-to-reset-password?token=%s", token)

	logger.Log.Info().Msg(resetLink)

	mailContent := &mail.Email{
		To: []mail.Address{
			{Email: email},
		},
		Subject: "Password Reset Request",
		Text: fmt.Sprintf(
			"Hi %s, \n\nYou requested to reset your password. Please click the link below to reset it:\n%s\n\nThe link will be expired in 1 hour.\n\nBest Regard\n",
			user.UserEmail,
			resetLink,
		),
	}

	err = as.mailService.SendMail(context, mailContent)
	if err != nil {
		return utils.NewError("Failed to send password reset email", utils.ErrCodeInternal)
	}

	return nil
}

func (as *authService) ResetPassword(ctx *gin.Context, token, password string) error {
	context := ctx.Request.Context()

	var userUUIDStr string
	err := as.cacheService.Get("reset:"+token, &userUUIDStr)
	if err == redis.Nil || userUUIDStr == "" {
		return utils.NewError("Invalid or expired token", utils.ErrCodeNotFound)
	}

	if err != nil {
		return utils.NewError("Failed to get reset token", utils.ErrCodeInternal)
	}

	userUuid, err := uuid.Parse(userUUIDStr)
	if err != nil {
		return utils.WrapError("Invalid UUID", utils.ErrCodeBadRequest, err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return utils.WrapError("Failed to hash password", utils.ErrCodeInternal, err)
	}

	input := sqlc.UpdatePasswordParams{
		UserPassword: string(hashedPassword),
		UserUuid:     userUuid,
	}

	_, err = as.userRepo.UpdatePassword(context, input)
	if err != nil {
		return utils.NewError("Failed to update new password", utils.ErrCodeInternal)
	}

	err = as.cacheService.Clear("reset:" + token)
	if err != nil {
		return utils.NewError("Failed to clear cache", utils.ErrCodeInternal)
	}

	return nil
}
