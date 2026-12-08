package handler

import (
	"context"
	"go_blog/core/domain/entity"
	"io"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

func newTestAppWithUser(userID uuid.UUID) *fiber.App {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user", &entity.JwtEntity{
			UserID: userID,
			Role:   "user",
		})
		return c.Next()
	})
	return app
}

type mockCategoryService struct {
	mock.Mock
}

func (m *mockCategoryService) CreateCategory(ctx context.Context, req entity.CategoryEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockCategoryService) FindAllCategory(ctx context.Context, search string, page, pageSize int) ([]entity.CategoryEntity, int64, error) {
	args := m.Called(ctx, search, page, pageSize)
	var list []entity.CategoryEntity
	if v := args.Get(0); v != nil {
		list = v.([]entity.CategoryEntity)
	}
	return list, args.Get(1).(int64), args.Error(2)
}

func (m *mockCategoryService) FindByIDCategory(ctx context.Context, id int64) (*entity.CategoryEntity, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.CategoryEntity), args.Error(1)
}

func (m *mockCategoryService) UpdateCategory(ctx context.Context, req entity.CategoryEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockCategoryService) DeleteCategory(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

type mockCommentService struct {
	mock.Mock
}

func (m *mockCommentService) CreateComment(ctx context.Context, req entity.CommentEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockCommentService) UpdateComment(ctx context.Context, req entity.CommentEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockCommentService) DeleteComment(ctx context.Context, idComment int64) error {
	return m.Called(ctx, idComment).Error(0)
}

type mockLikeService struct {
	mock.Mock
}

func (m *mockLikeService) LikePostUser(ctx context.Context, req entity.LikeEntity) (string, error) {
	args := m.Called(ctx, req)
	return args.String(0), args.Error(1)
}

type mockPostService struct {
	mock.Mock
}

func (m *mockPostService) CreatePost(ctx context.Context, req entity.PostEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockPostService) FindAllPost(ctx context.Context, userID uuid.UUID, search string, page, pageSize int) ([]entity.PostEntity, int64, error) {
	args := m.Called(ctx, userID, search, page, pageSize)
	var list []entity.PostEntity
	if v := args.Get(0); v != nil {
		list = v.([]entity.PostEntity)
	}
	return list, args.Get(1).(int64), args.Error(2)
}

func (m *mockPostService) FindBySlugPost(ctx context.Context, slug string, userID uuid.UUID) (*entity.PostEntity, error) {
	args := m.Called(ctx, slug, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.PostEntity), args.Error(1)
}

func (m *mockPostService) UpdatePost(ctx context.Context, req entity.PostEntity) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockPostService) DeletePost(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

type mockUserService struct {
	mock.Mock
}

func (m *mockUserService) RegisterUser(ctx context.Context, request entity.UserEntity) error {
	return m.Called(ctx, request).Error(0)
}

func (m *mockUserService) Login(ctx context.Context, request entity.UserEntity) (string, string, error) {
	args := m.Called(ctx, request)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *mockUserService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPass, newPass string) error {
	return m.Called(ctx, userID, oldPass, newPass).Error(0)
}

func (m *mockUserService) RefreshToken(ctx context.Context, token string) (string, string, error) {
	args := m.Called(ctx, token)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *mockUserService) GetUserLogin(ctx context.Context, userID uuid.UUID) (*entity.UserEntity, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.UserEntity), args.Error(1)
}

func (m *mockUserService) Logout(ctx context.Context, token string) error {
	return m.Called(ctx, token).Error(0)
}

type mockGeminiAI struct {
	mock.Mock
}

func (m *mockGeminiAI) GetGeneratedContentNews(ctx context.Context, title string) string {
	return m.Called(ctx, title).String(0)
}

type mockSupabaseStorage struct {
	mock.Mock
}

func (m *mockSupabaseStorage) UploadImage(path string, file io.Reader) (string, error) {
	args := m.Called(path, file)
	return args.String(0), args.Error(1)
}

