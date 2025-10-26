package comment

import "go/socialMedia/pkg/db"

type CommentRepository struct {
	database *db.Db
}

func NewCommentRepository(database *db.Db) *CommentRepository {
	return &CommentRepository{database: database}
}

func (repo *CommentRepository) CreateByPostID(comment *Comment) (*Comment, error) {
	if err := repo.database.Create(comment).Error; err != nil {
		return nil, err
	}
	return comment, nil
}

func (repo *CommentRepository) ListByPostID(postID uint, limit, offset int) ([]Comment, error) {
	var comments []Comment
	query := repo.database.Preload("User").Where("post_id = ?", postID).Order("created_at ASC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	if err := query.Find(&comments).Error; err != nil {
		return nil, err
	}
	return comments, nil
}

func (repo *CommentRepository) CountByPostID(postID uint) (uint, error) {
	var count int64
	err := repo.database.Model(&Comment{}).Where("post_id = ?", postID).Count(&count).Error
	return uint(count), err
}

// func (repo *CommentRepository) DeleteByPostID(postID, userID uint) error {
// 	err := repo.database.
// 		Where("user_id = ? AND post_id = ?", userID, postID).
// 		Delete(&Comment{}).Error
// 	return err
// }
