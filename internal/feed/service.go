package feed

import (
	"errors"
	"go/socialMedia/internal/comment"
	"go/socialMedia/internal/post"
	"go/socialMedia/internal/user"
	"go/socialMedia/pkg/di"

	"gorm.io/gorm"
)

type FeedService struct {
	users    di.IUserRepository
	posts    di.IPostRepository
	likes    di.ILikeRepository
	comments di.ICommentRepository
	follows  di.IFollowRepository
}

type Pagination struct {
	Limit  int
	Offset int
}

func NewFeedService(users di.IUserRepository, posts di.IPostRepository, likes di.ILikeRepository, comments di.ICommentRepository, follows di.IFollowRepository) *FeedService {
	return &FeedService{
		users:    users,
		posts:    posts,
		likes:    likes,
		comments: comments,
		follows:  follows,
	}
}

func (service *FeedService) CreatePost(email, content string) (*CreatePostResponse, error) {
	author, err := service.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if author == nil {
		return nil, ErrAuthorNotFound
	}

	created, err := service.posts.Create(&post.Post{
		UserID:  author.ID,
		Content: content,
	})
	if err != nil {
		return nil, err
	}
	created.User = *author

	return service.mapPost(created, author.ID)
}

func (service *FeedService) GetFeed(email string, pagination Pagination) ([]CreatePostResponse, error) {
	viewer, err := service.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if viewer == nil {
		return nil, ErrAuthorNotFound
	}

	followIDs, err := service.follows.ListFollowees(viewer.ID)
	if err != nil {
		return nil, err
	}

	userIDs := append(followIDs, viewer.ID)

	posts, err := service.posts.ListByUserIDs(userIDs, pagination.Limit, pagination.Offset)
	if err != nil {
		return nil, err
	}

	result := make([]CreatePostResponse, 0, len(posts))
	for i := range posts {
		dto, err := service.mapPost(&posts[i], viewer.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, *dto)
	}
	return result, nil
}

func (service *FeedService) LikePost(email string, postID uint) error {
	viewer, err := service.users.FindByEmail(email)
	if err != nil {
		return err
	}
	if viewer == nil {
		return ErrAuthorNotFound
	}

	if _, err := service.posts.FindByID(postID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPostNotFound
		}
		return err
	}

	return service.likes.CreateByPostID(viewer.ID, postID)
}

func (service *FeedService) UnlikePost(email string, postID uint) error {
	viewer, err := service.users.FindByEmail(email)
	if err != nil {
		return err
	}
	if viewer == nil {
		return ErrAuthorNotFound
	}

	return service.likes.DeleteByPostID(viewer.ID, postID)
}

func (service *FeedService) AddComment(email string, postID uint, text string) (*CreateCommentResponse, error) {
	author, err := service.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if author == nil {
		return nil, ErrAuthorNotFound
	}

	if _, err := service.posts.FindByID(postID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	created, err := service.comments.CreateByPostID(&comment.Comment{
		PostID: postID,
		UserID: author.ID,
		Text:   text,
	})
	if err != nil {
		return nil, err
	}
	created.User = *author

	return &CreateCommentResponse{
		ID:        created.ID,
		PostID:    created.PostID,
		Content:   created.Text,
		CreatedAt: created.CreatedAt,
		Author:    toAuthor(author),
	}, nil
}

func (service *FeedService) ListComments(postID uint, limit, offset int) ([]CreateCommentResponse, error) {
	comments, err := service.comments.ListByPostID(postID, limit, offset)
	if err != nil {
		return nil, err
	}

	result := make([]CreateCommentResponse, 0, len(comments))
	for i := range comments {
		c := comments[i]
		result = append(result, CreateCommentResponse{
			ID:        c.ID,
			PostID:    c.PostID,
			Content:   c.Text,
			CreatedAt: c.CreatedAt,
			Author:    toAuthor(&c.User),
		})
	}
	return result, nil
}

func (service *FeedService) Follow(email string, targetID uint) error {
	viewer, err := service.users.FindByEmail(email)
	if err != nil {
		return err
	}
	if viewer == nil {
		return ErrAuthorNotFound
	}

	if viewer.ID == targetID {
		return ErrCannotFollowSelf
	}

	target, err := service.users.FindByID(targetID)
	if err != nil {
		return err
	}
	if target == nil {
		return ErrTargetProfileNotFound
	}

	return service.follows.CreateFollow(viewer.ID, targetID)
}

func (service *FeedService) Unfollow(email string, targetID uint) error {
	viewer, err := service.users.FindByEmail(email)
	if err != nil {
		return err
	}
	if viewer == nil {
		return ErrAuthorNotFound
	}

	return service.follows.DeleteFollow(viewer.ID, targetID)
}

func (service *FeedService) ListOwnPosts(email string) ([]CreatePostResponse, error) {
	viewer, err := service.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if viewer == nil {
		return nil, ErrAuthorNotFound
	}
	posts, err := service.posts.ListByUserIDs([]uint{viewer.ID}, 100, 0)
	if err != nil {
		return nil, err
	}
	result := make([]CreatePostResponse, 0, len(posts))
	for i := range posts {
		dto, err := service.mapPost(&posts[i], viewer.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, *dto)
	}
	return result, nil
}

func (service *FeedService) GetPost(email string, postID uint) (*CreatePostResponse, error) {
	viewer, err := service.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if viewer == nil {
		return nil, ErrAuthorNotFound
	}
	postModel, err := service.posts.FindByID(postID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return service.mapPost(postModel, viewer.ID)
}

func (service *FeedService) ListFollowing(email string) ([]AuthorDTO, error) {
	viewer, err := service.users.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if viewer == nil {
		return nil, ErrAuthorNotFound
	}
	followeeIDs, err := service.follows.ListFollowees(viewer.ID)
	if err != nil {
		return nil, err
	}
	result := make([]AuthorDTO, 0, len(followeeIDs))
	for _, id := range followeeIDs {
		u, err := service.users.FindByID(id)
		if err != nil {
			return nil, err
		}
		if u == nil {
			continue
		}
		result = append(result, toAuthor(u))
	}
	return result, nil
}

func (service *FeedService) mapPost(model *post.Post, viewerID uint) (*CreatePostResponse, error) {
	author := model.User
	if author.ID == 0 {
		fetched, err := service.users.FindByID(model.UserID)
		if err != nil {
			return nil, err
		}
		if fetched == nil {
			return nil, ErrAuthorNotFound
		}
		author = *fetched
	}

	likeCount, err := service.likes.CountByPostID(model.ID)
	if err != nil {
		return nil, err
	}
	commentCount, err := service.comments.CountByPostID(model.ID)
	if err != nil {
		return nil, err
	}
	hasLiked, err := service.likes.IsLiked(viewerID, model.ID)
	if err != nil {
		return nil, err
	}

	return &CreatePostResponse{
		ID:             model.ID,
		Content:        model.Content,
		CreatedAt:      model.CreatedAt,
		Author:         toAuthor(&author),
		LikesAmount:    likeCount,
		CommentsAmount: commentCount,
		HasLiked:       hasLiked,
	}, nil
}

func toAuthor(u *user.User) AuthorDTO {
	return AuthorDTO{
		ID:       u.ID,
		Username: u.Username,
		Name:     u.Name,
		Email:    u.Email,
	}
}
