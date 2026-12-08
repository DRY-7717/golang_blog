package pagination

import (
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/valyala/fasthttp"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestGetPaginationParams(t *testing.T) {
	tests := []struct {
		name         string
		uri          string
		expectedPage int
		expectedSize int
	}{
		{
			name:         "default params",
			uri:          "/posts",
			expectedPage: 1,
			expectedSize: 10,
		},
		{
			name:         "valid custom params",
			uri:          "/posts?page=3&page_size=25",
			expectedPage: 3,
			expectedSize: 25,
		},
		{
			name:         "page zero or negative falls back to 1",
			uri:          "/posts?page=-2&page_size=15",
			expectedPage: 1,
			expectedSize: 15,
		},
		{
			name:         "page_size over 100 caps at 100",
			uri:          "/posts?page=2&page_size=250",
			expectedPage: 2,
			expectedSize: 100,
		},
		{
			name:         "page_size zero or negative falls back to 10",
			uri:          "/posts?page=2&page_size=0",
			expectedPage: 2,
			expectedSize: 10,
		},
		{
			name:         "non-numeric params fall back to defaults",
			uri:          "/posts?page=abc&page_size=xyz",
			expectedPage: 1,
			expectedSize: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			reqCtx := &fasthttp.RequestCtx{}
			reqCtx.Request.SetRequestURI(tt.uri)
			c := app.AcquireCtx(reqCtx)
			defer app.ReleaseCtx(c)

			page, pageSize := GetPaginationParams(c)
			assert.Equal(t, tt.expectedPage, page)
			assert.Equal(t, tt.expectedSize, pageSize)
		})
	}
}

func TestPaginate(t *testing.T) {
	db := &gorm.DB{
		Config: &gorm.Config{},
		Statement: &gorm.Statement{
			Clauses: map[string]clause.Clause{},
		},
	}
	db.Statement.DB = db

	scope := Paginate(3, 20)
	tx := scope(db)

	limitClause, ok := tx.Statement.Clauses["LIMIT"].Expression.(clause.Limit)
	assert.True(t, ok)
	assert.Equal(t, 40, limitClause.Offset)
	if assert.NotNil(t, limitClause.Limit) {
		assert.Equal(t, 20, *limitClause.Limit)
	}
}

func TestCalculatePaginationMeta(t *testing.T) {
	t.Run("first page with next", func(t *testing.T) {
		meta := CalculatePaginationMeta(1, 10, 25)
		assert.Equal(t, PaginationMeta{
			Page:       1,
			PageSize:   10,
			Total:      25,
			TotalPages: 3,
			HasNext:    true,
			HasPrev:    false,
		}, meta)
	})

	t.Run("middle page with next and prev", func(t *testing.T) {
		meta := CalculatePaginationMeta(2, 10, 25)
		assert.Equal(t, PaginationMeta{
			Page:       2,
			PageSize:   10,
			Total:      25,
			TotalPages: 3,
			HasNext:    true,
			HasPrev:    true,
		}, meta)
	})

	t.Run("last page with prev only", func(t *testing.T) {
		meta := CalculatePaginationMeta(3, 10, 25)
		assert.Equal(t, PaginationMeta{
			Page:       3,
			PageSize:   10,
			Total:      25,
			TotalPages: 3,
			HasNext:    false,
			HasPrev:    true,
		}, meta)
	})

	t.Run("zero total", func(t *testing.T) {
		meta := CalculatePaginationMeta(1, 10, 0)
		assert.Equal(t, PaginationMeta{
			Page:       1,
			PageSize:   10,
			Total:      0,
			TotalPages: 0,
			HasNext:    false,
			HasPrev:    false,
		}, meta)
	})
}

