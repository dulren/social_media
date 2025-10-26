package feed

import "time"

// CreatePostRequest contains data used to publish a new post.
// swagger:model FeedCreatePostRequest
type CreatePostRequest struct {
	Content string `json:"content" validate:"required,min=1,max=500"`
}

// AuthorDTO describes basic information about a post author.
// swagger:model FeedAuthor
type AuthorDTO struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

// CreatePostResponse represents a post returned after it is created or read.
// swagger:model FeedPost
type CreatePostResponse struct {
	ID             uint      `json:"id"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
	Author         AuthorDTO `json:"author"`
	CommentsAmount uint      `json:"comments_amount"`
	LikesAmount    uint      `json:"likes_amount"`
	HasLiked       bool      `json:"has_liked"`
}

// CreateCommentRequest contains a comment to be added to a post.
// swagger:model FeedCreateCommentRequest
type CreateCommentRequest struct {
	Content string `json:"content" validate:"required,min=1,max=500"`
}

// CreateCommentResponse represents a comment returned to clients.
// swagger:model FeedComment
type CreateCommentResponse struct {
	ID        uint      `json:"id"`
	PostID    uint      `json:"post_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	Author    AuthorDTO `json:"author"`
}
