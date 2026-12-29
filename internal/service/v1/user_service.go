package v1service

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/shopping-cart/internal/db/sqlc"
	"example.com/shopping-cart/internal/repository"
	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/pkg/cache"
	"example.com/shopping-cart/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	repo  repository.UserRepository
	cache cache.RedisCacheService
}

func NewUserService(repo repository.UserRepository, cache cache.RedisCacheService) UserService {
	return &userService{
		repo:  repo,
		cache: cache,
	}
}

func (us *userService) GetAllUsers(ctx *gin.Context, search, order_by, sort string, page, limit int32, deleted bool) ([]sqlc.User, int32, error) {
	context := ctx.Request.Context()

	// Get cache redis
	cacheKey := us.generateCacheKey(search, order_by, sort, page, limit, deleted)

	var cacheData struct {
		Users []sqlc.User `json:"users"`
		Total int32       `json:"total"`
	}

	err := us.cache.Get(cacheKey, &cacheData)
	if err == nil && cacheData.Users != nil {
		return cacheData.Users, cacheData.Total, nil
	}

	if sort == "" {
		sort = "desc"
	}

	if order_by == "" {
		order_by = "user_created_at"
	}

	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limitInt := utils.GetIntEnv("LIMIT_ITEM_PER_PAGE", 10)
		limit = int32(limitInt)
	}

	offset := (page - 1) * limit

	users, err := us.repo.GetAllV2(context, search, order_by, sort, limit, offset, deleted)
	if err != nil {
		return []sqlc.User{}, 0, utils.WrapError("failed to fetch users", utils.ErrCodeInternal, err)
	}

	total, err := us.repo.CountUsers(context, search, deleted)
	if err != nil {
		return []sqlc.User{}, 0, utils.WrapError("failed to count users", utils.ErrCodeInternal, err)
	}

	// Create cache data
	cacheData = struct {
		Users []sqlc.User `json:"users"`
		Total int32       `json:"total"`
	}{
		Users: users,
		Total: int32(total),
	}
	us.cache.Set(cacheKey, cacheData, 10*time.Minute)

	return users, int32(total), nil
}

func (us *userService) CreateUser(ctx *gin.Context, input sqlc.CreateUserParams) (sqlc.User, error) {
	context := ctx.Request.Context()

	input.UserEmail = utils.NormalizeString(input.UserEmail)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.UserPassword), bcrypt.DefaultCost)
	if err != nil {
		return sqlc.User{}, utils.WrapError("failed to hash password", utils.ErrCodeInternal, err)
	}

	input.UserPassword = string(hashedPassword)

	user, err := us.repo.Create(context, input)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return sqlc.User{}, utils.NewError("email already exists", utils.ErrCodeConflict)
		}
		return sqlc.User{}, utils.WrapError("failed to create new user", utils.ErrCodeInternal, err)
	}

	// Clear cache
	if err := us.cache.Clear("users:*"); err != nil {
		logger.Log.Warn().Err(err).Msg("Failed to clear cache")
	}

	return user, nil
}

func (us *userService) GetUserByUUID(ctx *gin.Context, uuid uuid.UUID) (sqlc.User, error) {
	context := ctx.Request.Context()

	user, err := us.repo.GetByUUID(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("user not found", utils.ErrCodeNotFound)
		}
		return sqlc.User{}, utils.WrapError("failed to get user by uuid", utils.ErrCodeInternal, err)
	}

	return user, nil
}

func (us *userService) UpdateUser(ctx *gin.Context, input sqlc.UpdateUserParams) (sqlc.User, error) {
	context := ctx.Request.Context()

	if input.UserPassword != nil && *input.UserPassword != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*input.UserPassword), bcrypt.DefaultCost)
		if err != nil {
			return sqlc.User{}, utils.WrapError("failed to hash password", utils.ErrCodeInternal, err)
		}

		hashed := string(hashedPassword)
		input.UserPassword = &hashed
	}

	updatedUser, err := us.repo.Update(context, input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("user not found", utils.ErrCodeNotFound)
		}
		return sqlc.User{}, utils.WrapError("failed to update user", utils.ErrCodeInternal, err)
	}

	// Clear cache
	if err := us.cache.Clear("users:*"); err != nil {
		logger.Log.Warn().Err(err).Msg("Failed to clear cache")
	}

	return updatedUser, nil

}

func (us *userService) SoftDeleteUser(ctx *gin.Context, uuid uuid.UUID) (sqlc.User, error) {
	context := ctx.Request.Context()

	deletedUser, err := us.repo.SoftDelete(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("user not found", utils.ErrCodeNotFound)
		}
		return sqlc.User{}, utils.WrapError("failed to delete user", utils.ErrCodeInternal, err)
	}

	// Clear cache
	if err := us.cache.Clear("users:*"); err != nil {
		logger.Log.Warn().Err(err).Msg("Failed to clear cache")
	}

	return deletedUser, nil
}

func (us *userService) RestoreUser(ctx *gin.Context, uuid uuid.UUID) (sqlc.User, error) {
	context := ctx.Request.Context()

	restoredUser, err := us.repo.Restore(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sqlc.User{}, utils.NewError("user not found or not marked as delete for permanent removal", utils.ErrCodeNotFound)
		}
		return sqlc.User{}, utils.WrapError("failed to delete user", utils.ErrCodeInternal, err)
	}

	// Clear cache
	if err := us.cache.Clear("users:*"); err != nil {
		logger.Log.Warn().Err(err).Msg("Failed to clear cache")
	}

	return restoredUser, nil
}

func (us *userService) TrashUser(ctx *gin.Context, uuid uuid.UUID) error {
	context := ctx.Request.Context()

	_, err := us.repo.Delete(context, uuid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return utils.NewError("user not found or not marked as delete for permanent removal", utils.ErrCodeNotFound)
		}
		return utils.WrapError("failed to delete user", utils.ErrCodeInternal, err)
	}

	// Clear cache
	if err := us.cache.Clear("users:*"); err != nil {
		logger.Log.Warn().Err(err).Msg("Failed to clear cache")
	}

	return nil
}

func (us *userService) generateCacheKey(search, orderBy, sort string, page, limit int32, deleted bool) string {
	search = strings.TrimSpace(search)

	if search == "" {
		search = "none"
	}

	orderBy = strings.TrimSpace(orderBy)
	if orderBy == "" {
		orderBy = "user_created_at"
	}

	sort = strings.TrimSpace(sort)
	if sort == "" {
		sort = "desc"
	}

	return fmt.Sprintf("users:%s:%s:%s:%d:%d:%t", search, orderBy, sort, page, limit, deleted)
}
