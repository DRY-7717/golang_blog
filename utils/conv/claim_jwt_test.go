package conv

import (
	"go_blog/core/domain/entity"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/valyala/fasthttp"
)

func newTestFiberCtx() (*fiber.App, *fiber.Ctx) {
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})
	return app, c
}

func TestGetUserIDByContext(t *testing.T) {
	app, c := newTestFiberCtx()
	defer app.ReleaseCtx(c)

	expectedID := uuid.New()
	c.Locals("user", &entity.JwtEntity{
		UserID: expectedID,
		Role:   "user",
	})

	got := GetUserIDByContext(c)
	assert.Equal(t, expectedID, got)
}

func TestGetUserRoleByContext(t *testing.T) {
	app, c := newTestFiberCtx()
	defer app.ReleaseCtx(c)

	c.Locals("user", &entity.JwtEntity{
		UserID: uuid.New(),
		Role:   "admin",
	})

	got := GetUserRoleByContext(c)
	assert.Equal(t, "admin", got)
}

func TestGetGuestAuthByContext(t *testing.T) {
	t.Run("user local is nil", func(t *testing.T) {
		app, c := newTestFiberCtx()
		defer app.ReleaseCtx(c)

		got := GetGuestAuthByContext(c)
		assert.Equal(t, uuid.Nil, got)
	})

	t.Run("user local is wrong type", func(t *testing.T) {
		app, c := newTestFiberCtx()
		defer app.ReleaseCtx(c)

		c.Locals("user", "invalid-type")
		got := GetGuestAuthByContext(c)
		assert.Equal(t, uuid.Nil, got)
	})

	t.Run("user local is typed nil pointer", func(t *testing.T) {
		app, c := newTestFiberCtx()
		defer app.ReleaseCtx(c)

		var nilClaims *entity.JwtEntity
		c.Locals("user", nilClaims)
		got := GetGuestAuthByContext(c)
		assert.Equal(t, uuid.Nil, got)
	})

	t.Run("user local is valid JwtEntity", func(t *testing.T) {
		app, c := newTestFiberCtx()
		defer app.ReleaseCtx(c)

		expectedID := uuid.New()
		c.Locals("user", &entity.JwtEntity{
			UserID: expectedID,
			Role:   "user",
		})
		got := GetGuestAuthByContext(c)
		assert.Equal(t, expectedID, got)
	})
}

