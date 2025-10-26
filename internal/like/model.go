package like

import (
	"go/socialMedia/internal/post"
	"go/socialMedia/internal/user"

	"gorm.io/gorm"
)

// Like represents a user's reaction to a post.
// swagger:model Like
type Like struct {
	gorm.Model
	PostID uint `gorm:"index;uniqueIndex:idx_like_post_user"`
	UserID uint `gorm:"index;uniqueIndex:idx_like_post_user"`

	Post post.Post `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	User user.User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
