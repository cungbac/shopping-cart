package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"time"

	"example.com/shopping-cart/internal/db/sqlc"
	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/pkg/cache"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	cache *cache.RedisCacheService
}

type Claims struct {
	jwt.RegisteredClaims
}

type EncryptPayload struct {
	UserUUID string `json:"user_uuid"`
	Email    string `json:"email"`
	Role     int32  `json:"role"`
}

type RefreshToken struct {
	Token     string    `json:"token"`
	UserUUID  string    `json:"user_uuid"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
}

var (
	jwtSecret     = []byte(utils.GetEnv("JWT_SECRET", "12345678901234567890123456789012"))
	jwtEncryptKey = []byte(utils.GetEnv("JWT_ENCRYPT_KEY", "12345678901234567890123456789012"))
)

const (
	AccessTokenTTL  = 15 * time.Second
	RefreshTokenTTL = 7 * 24 * time.Hour
)

func NewJWTService(redisCache *cache.RedisCacheService) TokenService {
	return &JWTService{
		cache: redisCache,
	}
}

func (js *JWTService) GenerateAccessToken(user sqlc.User) (string, error) {
	payload := EncryptPayload{
		UserUUID: user.UserUuid.String(),
		Email:    user.UserEmail,
		Role:     user.UserLevel,
	}

	rawData, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	encryptedData, err := utils.EncryptAES([]byte(rawData), jwtEncryptKey)
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"data": encryptedData,
		"jti":  uuid.NewString(),
		"exp":  time.Now().Add(AccessTokenTTL).Unix(),
		"iat":  time.Now().Unix(),
		"iss":  "bactran-golang-learning",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtSecret)
}

func (js *JWTService) ParseToken(tokenString string) (*jwt.Token, jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, nil, utils.NewError("Invalid token", utils.ErrCodeUnauthorized)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, nil, utils.NewError("Invalid claims", utils.ErrCodeUnauthorized)
	}

	return token, claims, nil
}

func (js *JWTService) DecryptAccessTokenPayload(tokenString string) (*EncryptPayload, error) {
	_, claims, err := js.ParseToken(tokenString)
	if err != nil {
		return nil, utils.NewError("Cannot parse token", utils.ErrCodeInternal)
	}

	encryptedData, ok := claims["data"].(string)
	if !ok {
		return nil, utils.NewError("Encoded data not found", utils.ErrCodeUnauthorized)
	}

	decryptedBytes, err := utils.DecryptAES(encryptedData, jwtEncryptKey)
	if err != nil {
		return nil, utils.WrapError("Cannot decode data", utils.ErrCodeInternal, err)
	}

	var payload EncryptPayload
	if err := json.Unmarshal(decryptedBytes, &payload); err != nil {
		return nil, utils.WrapError("Invalid data format", utils.ErrCodeInternal, err)
	}

	return &payload, nil
}

// ----------- Refresh Token ------------------ //
func (js *JWTService) GenerateRefreshToken(user sqlc.User) (RefreshToken, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return RefreshToken{}, err
	}

	tokenString := base64.URLEncoding.EncodeToString(tokenBytes)

	refreshToken := RefreshToken{
		Token:     tokenString,
		UserUUID:  user.UserUuid.String(),
		ExpiresAt: time.Now().Add(RefreshTokenTTL),
		Revoked:   false,
	}

	return refreshToken, nil
}

func (js *JWTService) StoreRefreshToken(token RefreshToken) error {
	cacheKey := "refresh_token:" + token.Token

	return js.cache.Set(cacheKey, token, RefreshTokenTTL)
}

func (js *JWTService) ValidateRefreshToken(token string) (RefreshToken, error) {
	cacheKey := "refresh_token:" + token

	var refreshTokenCache RefreshToken
	err := js.cache.Get(cacheKey, &refreshTokenCache)
	if err != nil || refreshTokenCache.Revoked || refreshTokenCache.ExpiresAt.Before(time.Now()) {
		return RefreshToken{}, utils.WrapError("Cannot get refresh token", utils.ErrCodeInternal, err)
	}

	return refreshTokenCache, nil
}

func (js *JWTService) RevokeRefreshToken(token string) error {
	cacheKey := "refresh_token:" + token

	var refreshTokenCache RefreshToken
	err := js.cache.Get(cacheKey, &refreshTokenCache)
	if err != nil {
		return utils.WrapError("Cannot get refresh token", utils.ErrCodeInternal, err)
	}

	refreshTokenCache.Revoked = true

	return js.cache.Set(cacheKey, refreshTokenCache, time.Until(refreshTokenCache.ExpiresAt))
}