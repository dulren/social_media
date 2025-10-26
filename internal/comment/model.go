package comment

import (
	"go/socialMedia/internal/post"
	"go/socialMedia/internal/user"

	"gorm.io/gorm"
)

// Comment represents a message left by a user under a post.
// swagger:model Comment
type Comment struct {
	gorm.Model
	PostID uint   `gorm:"index"`
	UserID uint   `gorm:"index"`
	Text   string `gorm:"type:text"`

	Post post.Post `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	User user.User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
