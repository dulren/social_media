package user

import "gorm.io/gorm"

// User stores credentials and profile data.
// swagger:model User
type User struct {
	gorm.Model
	Email    string `gorm:"uniqueIndex"`
	Username string `gorm:"uniqueIndex"`
	Name     string
	Password string
	Bio      string `gorm:"type:text"`
}
