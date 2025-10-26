package like

import (
	"go/socialMedia/pkg/db"

	"gorm.io/gorm/clause"
)

type LikeRepository struct {
	database *db.Db
}

func NewLikeRepository(database *db.Db) *LikeRepository {
	return &LikeRepository{database: database}
}

func (repo *LikeRepository) CreateByPostID(userID, postID uint) error {
	like := Like{
		UserID: userID,
		PostID: postID,
	}
	return repo.database.
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&like).Error
}

func (repo *LikeRepository) DeleteByPostID(userID, postID uint) error {
	return repo.database.
		Unscoped().
		Where("user_id = ? AND post_id = ?", userID, postID).
		Delete(&Like{}).Error
}

func (repo *LikeRepository) CountByPostID(postID uint) (uint, error) {
	var count int64
	err := repo.database.Model(&Like{}).Where("post_id = ?", postID).Count(&count).Error
	return uint(count), err
}

func (repo *LikeRepository) IsLiked(userID, postID uint) (bool, error) {
	var count int64
	err := repo.database.Model(&Like{}).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Count(&count).Error
	return count > 0, err
}

// func (repo *LikeRepository) ListUsersLikesByPostID(postID uint) ([]user.User, error) {
// 	var likes []Like
// 	if err := repo.database.Where("post_id = ?", postID).Find(&likes).Error; err != nil {
// 		return nil, err
// 	}

// 	userIDs := make([]uint, len(likes))
// 	for i, like := range likes {
// 		userIDs[i] = like.UserID
// 	}

// 	var users []user.User
// 	if err := repo.database.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
// 		return nil, err
// 	}

// 	return users, nil
// }
