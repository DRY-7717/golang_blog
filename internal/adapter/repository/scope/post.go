package scope

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func SelectPostsWithLikeAndCommentCount(db *gorm.DB) *gorm.DB {
	return db.Select(`posts.id, 
						posts.user_id, 
						posts.category_id, 
						posts.title, 
						posts.slug, 
						posts.body,
						posts.image_url,
						posts.is_active, 
						posts.created_at,
						(select count(*) from likes where likes.post_id = posts.id) as like_count,
						(select count(*) from comments where comments.post_id = posts.id) as comment_count`)
}

func SelectPostsWithLikeAndCommentCountUserID(userID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {

		query := `posts.id, 
						posts.user_id, 
						posts.category_id, 
						posts.title, 
						posts.slug, 
						posts.body,
						posts.image_url,
						posts.is_active, 
						posts.created_at,
						(select count(*) from likes where likes.post_id = posts.id) as like_count,
						(select count(*) from comments where comments.post_id = posts.id) as comment_count`

		db = db.Select(query)

		if userID != uuid.Nil {
			query += `,exists (select 1 from likes l where l.user_id = ? and l.post_id = posts.id) as is_like`
			db = db.Select(query, userID)
		}

		return db
	}
}
func PreloadPostsRelation(withcomment bool) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		db = db.
			Preload("User", func(db *gorm.DB) *gorm.DB {
				return db.Select("id", "name")
			}).
			Preload("Category", func(db *gorm.DB) *gorm.DB {
				return db.Select("id", "name")
			})

		if withcomment {
			db = db.
				Preload("Comments").
				Preload("Comments.User", func(db *gorm.DB) *gorm.DB {
					return db.Select("id", "name")
				})
		}

		return db
	}
}

// exists (select 1 from likes l where l.user_id = ? and l.post_id = posts.id) as is_like
