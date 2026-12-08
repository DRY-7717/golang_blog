package scope

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func newDryRunDB() *gorm.DB {
	db := &gorm.DB{
		Config: &gorm.Config{},
		Statement: &gorm.Statement{
			Clauses: map[string]clause.Clause{},
		},
	}
	db.Statement.DB = db
	return db
}

func TestSelectPostsWithLikeAndCommentCount(t *testing.T) {
	db := newDryRunDB()
	tx := SelectPostsWithLikeAndCommentCount(db)

	require.NotEmpty(t, tx.Statement.Selects)
	assert.Contains(t, tx.Statement.Selects[0], "like_count")
	assert.Contains(t, tx.Statement.Selects[0], "comment_count")
}

func TestSelectPostsWithLikeAndCommentCountUserID(t *testing.T) {
	t.Run("with uuid.Nil does not include is_like", func(t *testing.T) {
		db := newDryRunDB()
		tx := SelectPostsWithLikeAndCommentCountUserID(uuid.Nil)(db)

		require.Len(t, tx.Statement.Selects, 1)
		assert.Contains(t, tx.Statement.Selects[0], "like_count")
		assert.NotContains(t, tx.Statement.Selects[0], "is_like")
	})

	t.Run("with valid userID includes is_like", func(t *testing.T) {
		db := newDryRunDB()
		userID := uuid.New()
		tx := SelectPostsWithLikeAndCommentCountUserID(userID)(db)

		selectClause, ok := tx.Statement.Clauses["SELECT"].Expression.(clause.Expr)
		require.True(t, ok)
		assert.Contains(t, selectClause.SQL, "is_like")
		assert.Contains(t, selectClause.Vars, userID)
	})
}

func TestPreloadPostsRelation(t *testing.T) {
	t.Run("without comments", func(t *testing.T) {
		db := newDryRunDB()
		tx := PreloadPostsRelation(false)(db)

		assert.Contains(t, tx.Statement.Preloads, "User")
		assert.Contains(t, tx.Statement.Preloads, "Category")
		assert.NotContains(t, tx.Statement.Preloads, "Comments")

		userFn := tx.Statement.Preloads["User"][0].(func(*gorm.DB) *gorm.DB)
		userTx := userFn(newDryRunDB())
		assert.Equal(t, []string{"id", "name"}, userTx.Statement.Selects)

		catFn := tx.Statement.Preloads["Category"][0].(func(*gorm.DB) *gorm.DB)
		catTx := catFn(newDryRunDB())
		assert.Equal(t, []string{"id", "name"}, catTx.Statement.Selects)
	})

	t.Run("with comments", func(t *testing.T) {
		db := newDryRunDB()
		tx := PreloadPostsRelation(true)(db)

		assert.Contains(t, tx.Statement.Preloads, "User")
		assert.Contains(t, tx.Statement.Preloads, "Category")
		assert.Contains(t, tx.Statement.Preloads, "Comments")
		assert.Contains(t, tx.Statement.Preloads, "Comments.User")

		commentUserFn := tx.Statement.Preloads["Comments.User"][0].(func(*gorm.DB) *gorm.DB)
		commentUserTx := commentUserFn(newDryRunDB())
		assert.Equal(t, []string{"id", "name"}, commentUserTx.Statement.Selects)
	})
}
