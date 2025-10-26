package follow

import "gorm.io/gorm"

// Follow represents a follow relationship between two users.
// swagger:model Follow
type Follow struct {
	gorm.Model
	FollowerID uint `gorm:"index;uniqueIndex:idx_follow_pair"`
	FolloweeID uint `gorm:"index;uniqueIndex:idx_follow_pair"`
}

func (Follow) TableName() string {
	return "follows"
}
