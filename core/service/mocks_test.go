package service

import (
	"context"
	"go_blog/core/domain/entity"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type mockCategoryRepo struct {
	mock.Mock
}

func (m *mockCategoryRepo) CreateCategory(ctx context.Context, req entity.CategoryEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockCategoryRepo) FindAllCategory(ctx context.Context, search string, page, pageSize int) ([]entity.CategoryEntity, int64, error) {
	args := m.Called(ctx, search, page, pageSize)
	var list []entity.CategoryEntity
	if v := args.Get(0); v != nil {
		list = v.([]entity.CategoryEntity)
	}
	return list, args.Get(1).(int64), args.Error(2)
}

func (m *mockCategoryRepo) FindByIDCategory(ctx context.Context, id int64) (*entity.CategoryEntity, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.CategoryEntity), args.Error(1)
}

func (m *mockCategoryRepo) UpdateCategory(ctx context.Context, req entity.CategoryEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockCategoryRepo) DeleteCategory(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

type mockCommentRepo struct {
	mock.Mock
}

func (m *mockCommentRepo) CreateComment(ctx context.Context, req entity.CommentEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockCommentRepo) UpdateComment(ctx context.Context, req entity.CommentEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockCommentRepo) DeleteComment(ctx context.Context, idComment int64) error {
	return m.Called(ctx, idComment).Error(0)
}

type mockLikeRepo struct {
	mock.Mock
}

func (m *mockLikeRepo) CreateLikePostUser(ctx context.Context, req entity.LikeEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockLikeRepo) DeleteLikePostUser(ctx context.Context, req entity.LikeEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockLikeRepo) ToggleLikePostUser(ctx context.Context, req entity.LikeEntity) (string, error) {
	args := m.Called(ctx, req)
	return args.String(0), args.Error(1)
}

type mockPostRepo struct {
	mock.Mock
}

func (m *mockPostRepo) CreatePost(ctx context.Context, req entity.PostEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockPostRepo) FindAllPost(ctx context.Context, userID uuid.UUID, search string, page, pageSize int) ([]entity.PostEntity, int64, error) {
	args := m.Called(ctx, userID, search, page, pageSize)
	var list []entity.PostEntity
	if v := args.Get(0); v != nil {
		list = v.([]entity.PostEntity)
	}
	return list, args.Get(1).(int64), args.Error(2)
}

func (m *mockPostRepo) FindBySlugPost(ctx context.Context, slug string, userID uuid.UUID) (*entity.PostEntity, error) {
	args := m.Called(ctx, slug, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PostEntity), args.Error(1)
}

func (m *mockPostRepo) FindByIDPost(ctx context.Context, id int64) (*entity.PostEntity, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PostEntity), args.Error(1)
}

func (m *mockPostRepo) UpdatePost(ctx context.Context, req entity.PostEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockPostRepo) DeletePost(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) RegisterUser(ctx context.Context, request entity.UserEntity) error {
	return m.Called(ctx, request).Error(0)
}

func (m *mockUserRepo) GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.UserEntity), args.Error(1)
}

func (m *mockUserRepo) GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.UserEntity), args.Error(1)
}

func (m *mockUserRepo) UpdatePassword(ctx context.Context, userID uuid.UUID, hash string) error {
	return m.Called(ctx, userID, hash).Error(0)
}

func (m *mockUserRepo) SaveRefreshToken(ctx context.Context, req entity.RefreshTokenEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockUserRepo) DeleteRefreshToken(ctx context.Context, token string) error {
	return m.Called(ctx, token).Error(0)
}

func (m *mockUserRepo) DeleteAllRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	return m.Called(ctx, userID).Error(0)
}

func (m *mockUserRepo) FindRefreshToken(ctx context.Context, token string) (*entity.RefreshTokenEntity, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.RefreshTokenEntity), args.Error(1)
}

type mockJwtAuth struct {
	mock.Mock
}

func (m *mockJwtAuth) GenerateToken(data *entity.JwtEntity) (string, int64, error) {
	args := m.Called(data)
	return args.String(0), args.Get(1).(int64), args.Error(2)
}

func (m *mockJwtAuth) VerifyAccessToken(token string) (*entity.JwtEntity, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.JwtEntity), args.Error(1)
}

