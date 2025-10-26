package follow

import (
	"go/socialMedia/pkg/db"
)

type FollowRepository struct {
	database *db.Db
}

func NewFollowRepository(database *db.Db) *FollowRepository {
	return &FollowRepository{database: database}
}

func (repo *FollowRepository) CreateFollow(followerID, followeeID uint) error {
	follow := Follow{
		FollowerID: followerID,
		FolloweeID: followeeID,
	}
	return repo.database.FirstOrCreate(&follow, Follow{FollowerID: followerID, FolloweeID: followeeID}).Error
}

func (repo *FollowRepository) DeleteFollow(followerID, followeeID uint) error {
	return repo.database.Where("follower_id = ? AND followee_id = ?", followerID, followeeID).Delete(&Follow{}).Error
}

func (repo *FollowRepository) IsFollowing(followerID, followeeID uint) (bool, error) {
	var count int64
	err := repo.database.Model(&Follow{}).
		Where("follower_id = ? AND followee_id = ?", followerID, followeeID).
		Count(&count).Error
	return count > 0, err
}

func (repo *FollowRepository) ListFollowees(followerID uint) ([]uint, error) {
	var ids []uint
	err := repo.database.Model(&Follow{}).
		Where("follower_id = ?", followerID).
		Pluck("followee_id", &ids).Error
	return ids, err
}

// func (repo *FollowRepository) ListFollowers(userId uint) ([]uint, error) {
// 	var ids []uint
// 	err := repo.database.Model(&Follow{}).
// 		Where("follower_id = ?", userId).
// 		Pluck("followee_id", &ids).Error
// 	return ids, err

// }
