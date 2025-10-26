package post

import (
	"go/socialMedia/internal/user"

	"gorm.io/gorm"
)

// Post represents a publication created by a user.
// swagger:model Post
type Post struct {
	gorm.Model
	UserID  uint   `gorm:"index"`
	Content string `gorm:"type:text"`

	User user.User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
