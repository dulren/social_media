package post

import (
	"go/socialMedia/pkg/db"
)

type PostRepository struct {
	database *db.Db
}

func NewPostRepository(database *db.Db) *PostRepository {
	return &PostRepository{database: database}
}

func (repo *PostRepository) FindByID(id uint) (*Post, error) {
	var post Post
	if err := repo.database.Preload("User").First(&post, id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (repo *PostRepository) Create(post *Post) (*Post, error) {
	if err := repo.database.Create(post).Error; err != nil {
		return nil, err
	}
	return post, nil
}

func (repo *PostRepository) ListByUserIDs(userIDs []uint, limit, offset int) ([]Post, error) {
	var posts []Post
	dbQuery := repo.database.Preload("User").Order("created_at DESC")
	if len(userIDs) > 0 {
		dbQuery = dbQuery.Where("user_id IN ?", userIDs)
	}
	if limit > 0 {
		dbQuery = dbQuery.Limit(limit)
	}
	if offset > 0 {
		dbQuery = dbQuery.Offset(offset)
	}
	if err := dbQuery.Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func (repo *PostRepository) DeleteByUserID(postID, userID uint) error {
	result := repo.database.
		Where("id = ? AND user_id = ?", postID, userID).
		Delete(&Post{})
	return result.Error
}

// func (repo *PostRepository) ListByUserID(userID uint) ([]Post, error) {
// 	var posts []Post
// 	result := repo.database.
// 		Where("user_id = ?", userID).
// 		Order("created_at DESC").
// 		Find(&posts)
// 	return posts, result.Error
// }

// func (repo *PostRepository) FeedByUserIDs(userIDs []uint, limit, offset int) ([]Post, error) {
// 	var posts []Post
// 	if limit <= 0 {
// 		limit = 20
// 	}
// 	result := repo.database.
// 		Where("user_id IN ?", userIDs).
// 		Order("created_at DESC").
// 		Limit(limit).
// 		Offset(offset).
// 		Find(&posts)
// 	return posts, result.Error
// }
