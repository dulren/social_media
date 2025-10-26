package di

import (
	"go/socialMedia/internal/comment"
	"go/socialMedia/internal/post"
	"go/socialMedia/internal/user"
)

type IUserRepository interface {
	Create(user *user.User) (*user.User, error)
	FindByEmail(email string) (*user.User, error)
	FindByID(id uint) (*user.User, error)
	FindByUsername(username string) (*user.User, error)
	UpdateProfile(user *user.User) (*user.User, error)
	Search(query string, limit int) ([]user.User, error)
}

type IPostRepository interface {
	Create(post *post.Post) (*post.Post, error)
	FindByID(id uint) (*post.Post, error)
	ListByUserIDs(userIDs []uint, limit, offset int) ([]post.Post, error)
}

type ILikeRepository interface {
	CreateByPostID(userID, postID uint) error
	DeleteByPostID(userID, postID uint) error
	CountByPostID(postID uint) (uint, error)
	IsLiked(userID, postID uint) (bool, error)
}

type ICommentRepository interface {
	CreateByPostID(comment *comment.Comment) (*comment.Comment, error)
	ListByPostID(postID uint, limit, offset int) ([]comment.Comment, error)
	CountByPostID(postID uint) (uint, error)
}

type IFollowRepository interface {
	CreateFollow(followerID, followeeID uint) error
	DeleteFollow(followerID, followeeID uint) error
	IsFollowing(followerID, followeeID uint) (bool, error)
	ListFollowees(followerID uint) ([]uint, error)
}
